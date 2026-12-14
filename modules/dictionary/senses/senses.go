// Package senses puts together the entries that are one word. The first dictionary wrote each sense of a word as an
// entry of its own: بَأْس is six entries (keberanian, kekuatan, siksaan…). Here they become one word with numbered senses:
// the first entry is the main one, and each entry keeps its id, meanings, forms, history and links, so nothing that
// points at an entry (a favourite on a phone, a phrase built on one sense) is lost. An entry written twice with the
// same meanings is a copy: it is hidden, pointing at the entry kept.
package senses

import (
	"regexp"
	"slices"
	"strings"
)

// Entry is what the grouping reads of a dictionary entry.
type Entry struct {
	ID       int64
	Headword string
	// Phrase says the entry is a phrase: a phrase is grouped only with phrases, a word with words.
	Phrase  bool
	Malay   string
	English string
	// Revisions is how many edits the entry has had: of two copies, the edited one is kept.
	Revisions int
	// Referenced says something of a person points at the entry (a favourite, a card, a correction): it is never
	// hidden as a copy.
	Referenced bool
}

// fieldLabel is the field a headword is named in, in square brackets (صَرْف [لغة]). The sense of a field is a sense of
// the word, so it does not keep the entry apart.
var fieldLabel = regexp.MustCompile(`\[[^\]]*\]`)

// Key is what entries that are one word share: the headword as written, with its marks, without a field label.
// عِلْم and عَلَم are two words; so are بند and بَنْد, as a spelling without marks could be either.
func Key(entry Entry) string {
	key := strings.Join(strings.Fields(fieldLabel.ReplaceAllString(entry.Headword, " ")), " ")
	if entry.Phrase {
		return "phrase " + key
	}
	return key
}

// Group is one word written as several entries.
type Group struct {
	// Main is the main entry; Senses are the entries in order, the main first. Copies are hidden entries: each points
	// at the entry kept in its place.
	Main   int64
	Senses []int64
	Copies map[int64]int64
	// Kind says how the meanings of the senses meet: Copied, Overlapping, Distinct or Mixed.
	Kind string
}

// The kinds of group, by how their meanings meet.
const (
	// Copied: every entry has the same meanings as another; all but one are copies.
	Copied = "copied"
	// Overlapping: each sense shares a word of meaning with another; maybe one sense written twice.
	Overlapping = "overlapping"
	// Distinct: no two senses share a word of meaning.
	Distinct = "distinct"
	// Mixed: some senses share, some do not.
	Mixed = "mixed"
)

// Groups finds the words written as more entries than one, in the order of their first entry.
func Groups(entries []Entry) []Group {
	byKey := map[string][]Entry{}
	keys := []string{}
	for _, entry := range entries {
		key := Key(entry)
		if key == "" {
			continue
		}
		if _, seen := byKey[key]; !seen {
			keys = append(keys, key)
		}
		byKey[key] = append(byKey[key], entry)
	}
	groups := []Group{}
	for _, key := range keys {
		members := byKey[key]
		if len(members) < 2 {
			continue
		}
		slices.SortFunc(members, func(a, b Entry) int { return int(a.ID - b.ID) })
		groups = append(groups, groupOf(members))
	}
	slices.SortFunc(groups, func(a, b Group) int { return int(a.Main - b.Main) })
	return groups
}

// groupOf hides the copies among members, then numbers the senses left.
func groupOf(members []Entry) Group {
	group := Group{Copies: map[int64]int64{}}
	kept := []Entry{}
	for _, member := range members {
		index := slices.IndexFunc(kept, func(one Entry) bool {
			return sameMeanings(one, member) && !(one.Referenced && member.Referenced)
		})
		if index < 0 {
			kept = append(kept, member)
			continue
		}
		// Of two copies, the one a person points at is kept, then the edited one, else the first.
		if member.Referenced && !kept[index].Referenced ||
			member.Referenced == kept[index].Referenced && member.Revisions > kept[index].Revisions {
			group.Copies[kept[index].ID] = member.ID
			kept[index] = member
		} else {
			group.Copies[member.ID] = kept[index].ID
		}
	}
	// A copy may point at an entry that was later itself found a copy: follow to the entry kept.
	for copied, keeper := range group.Copies {
		for {
			next, again := group.Copies[keeper]
			if !again {
				break
			}
			keeper = next
		}
		group.Copies[copied] = keeper
	}
	slices.SortFunc(kept, func(a, b Entry) int { return int(a.ID - b.ID) })
	for _, sense := range kept {
		group.Senses = append(group.Senses, sense.ID)
	}
	group.Main = kept[0].ID
	group.Kind = kindOf(kept, len(group.Copies) > 0)
	return group
}

// sameMeanings says whether two entries give the same meanings, in any order and case.
func sameMeanings(first, second Entry) bool {
	return meaningList(first.Malay) == meaningList(second.Malay) &&
		meaningList(first.English) == meaningList(second.English) &&
		(first.Malay != "" || first.English != "")
}

func meaningList(text string) string {
	meanings := []string{}
	for _, meaning := range strings.FieldsFunc(strings.ToLower(text), func(character rune) bool {
		return character == ';' || character == ','
	}) {
		if trimmed := strings.Join(strings.Fields(meaning), " "); trimmed != "" {
			meanings = append(meanings, trimmed)
		}
	}
	slices.Sort(meanings)
	return strings.Join(slices.Compact(meanings), "; ")
}

// notMeaningWords say nothing of a sense.
var notMeaningWords = map[string]bool{}

func init() {
	for _, word := range strings.Fields(`dan atau yang di ke dari daripada untuk utk dlm dalam dengan dgn akan kepada pada
		ini itu oleh sbg sebagai tentang tidak ada yg kpd spt seperti sesuatu seseorang sso sst hal
		to the of a an and or in on for with by from as at be is one something someone sth sb`) {
		notMeaningWords[word] = true
	}
}

// meaningWords are the words of an entry's meanings, with a plural or a suffix taken off.
func meaningWords(entry Entry) map[string]bool {
	words := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.ToLower(entry.Malay+" "+entry.English), func(character rune) bool {
		return character < 'a' || character > 'z'
	}) {
		if len(word) < 3 || notMeaningWords[word] {
			continue
		}
		words[word] = true
		for _, suffix := range []string{"kan", "an", "s", "i", "nya"} {
			if rest, found := strings.CutSuffix(word, suffix); found && len(rest) >= 4 {
				words[rest] = true
			}
		}
	}
	return words
}

// kindOf says how the meanings of the senses meet, by joining the senses that share a word of meaning.
func kindOf(senses []Entry, copied bool) string {
	if len(senses) == 1 {
		return Copied
	}
	words := make([]map[string]bool, len(senses))
	for index, sense := range senses {
		words[index] = meaningWords(sense)
	}
	joined := make([]int, len(senses))
	for index := range joined {
		joined[index] = index
	}
	var top func(int) int
	top = func(index int) int {
		for joined[index] != index {
			index = joined[index]
		}
		return index
	}
	for first := range senses {
		for second := first + 1; second < len(senses); second++ {
			for word := range words[first] {
				if words[second][word] {
					joined[top(first)] = top(second)
					break
				}
			}
		}
	}
	parts := map[int]bool{}
	for index := range senses {
		parts[top(index)] = true
	}
	switch {
	case len(parts) == 1:
		return Overlapping
	case len(parts) == len(senses):
		return Distinct
	}
	return Mixed
}
