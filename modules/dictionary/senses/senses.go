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
	"unicode"

	"app/modules/linguistics/arabic"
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

// Key is what entries that are one word share: the headword as written (a verb without its present), with its marks,
// without a field label, the
// punctuation, or the case vowel at the end of a word (طَيَّبَ اللهُ ثَرَاهُ is طَيَّبَ اللهُ ثَرَاه). عِلْم and عَلَم are two
// words; so are بند and بَنْد, as a spelling without marks could be either. A fatha at the end is kept: حَدَّ the verb is
// not حَدّ the noun.
func Key(entry Entry) string {
	headword := entry.Headword
	// A verb written with its present (كَتَبَ - يَكْتُبُ) is the verb written alone (كَتَبَ).
	if past, _, found := strings.Cut(headword, " - "); found && !entry.Phrase {
		headword = past
	}
	words := strings.FieldsFunc(fieldLabel.ReplaceAllString(headword, " "), func(character rune) bool {
		// A question mark stays: أَلَمْ؟ asks, أَلَم is pain.
		return unicode.IsSpace(character) || strings.ContainsRune("!.«»\"", character)
	})
	for index, word := range words {
		words[index] = withoutCaseVowel(word)
	}
	key := strings.Join(words, " ")
	if entry.Phrase {
		return "phrase " + key
	}
	return key
}

// joinLessMarked moves the entries of a spelling that leaves out marks into the one fuller spelling its marks fit, and
// returns the keys left. Spellings are only compared with others of the same letters; one without any mark (بند) is
// left apart, as it could be any of them.
func joinLessMarked(keys []string, byKey map[string][]Entry) []string {
	byLetters := map[string][]string{}
	for _, key := range keys {
		byLetters[lettersKey(key)] = append(byLetters[lettersKey(key)], key)
	}
	joined := map[string]bool{}
	for _, spellings := range byLetters {
		if len(spellings) < 2 {
			continue
		}
		// The fullest spellings first: each is kept, or joined to one fuller already kept.
		slices.SortStableFunc(spellings, func(a, b string) int { return markCount(b) - markCount(a) })
		kept := []string{}
		for _, spelling := range spellings {
			fits := []string{}
			for _, fuller := range kept {
				if marksFit(spelling, fuller) {
					fits = append(fits, fuller)
				}
			}
			if len(fits) == 1 && markCount(spelling) > 0 {
				byKey[fits[0]] = append(byKey[fits[0]], byKey[spelling]...)
				joined[spelling] = true
				continue
			}
			kept = append(kept, spelling)
		}
	}
	return slices.DeleteFunc(keys, func(key string) bool { return joined[key] })
}

// spelledLetter is a letter of a key, its vowel and whether a shadda is on it.
type spelledLetter struct {
	letter, vowel  rune
	shadda, marked bool
}

// spelledLetters reads a key letter by letter. A sukun on a long vowel (طُمَأْنِيْنَة, جُوْن) is a writer's habit, not a
// mark of the word, and is left out; on a waw or ya after a fatha (نَوْم) it is the word's.
func spelledLetters(key string) []spelledLetter {
	letters := []spelledLetter{}
	for _, character := range key {
		if !arabic.IsMark(character) {
			letters = append(letters, spelledLetter{letter: character})
			continue
		}
		if len(letters) == 0 {
			continue
		}
		last := &letters[len(letters)-1]
		switch {
		case character == arabic.Shadda:
			last.shadda, last.marked = true, true
		case character == arabic.Sukun && isLongVowel(letters):
		default:
			last.vowel, last.marked = character, true
		}
	}
	return letters
}

// isLongVowel says whether the last letter read is a long vowel: an alif, a waw after a damma or a ya after a kasra.
func isLongVowel(letters []spelledLetter) bool {
	last := letters[len(letters)-1]
	before := rune(0)
	if len(letters) > 1 {
		before = letters[len(letters)-2].vowel
	}
	return last.letter == arabic.Alif || last.letter == arabic.Waw && before == arabic.Damma ||
		last.letter == arabic.Ya && before == arabic.Kasra
}

// lettersKey is a key without its marks.
func lettersKey(key string) string {
	return strings.Map(func(character rune) rune {
		if arabic.IsMark(character) {
			return -1
		}
		return character
	}, key)
}

// markCount is how many letters of a key carry a mark.
func markCount(key string) int {
	count := 0
	for _, one := range spelledLetters(key) {
		if one.marked {
			count++
		}
	}
	return count
}

// marksFit says whether every mark of a spelling is the fuller spelling's, letter by letter. The vowel at the end of a
// word must be the same on both, as the case vowels are already taken off: a fatha there makes a verb (حَدَّ), which
// حَدّ the noun is not.
func marksFit(spelling, fuller string) bool {
	mine, theirs := spelledLetters(spelling), spelledLetters(fuller)
	if len(mine) != len(theirs) {
		return false
	}
	for index, one := range mine {
		other := theirs[index]
		wordEnd := index == len(mine)-1 || mine[index+1].letter == ' '
		if wordEnd && one.vowel != other.vowel {
			return false
		}
		// A letter written with a mark says whether it has a shadda: نَوْم is not نَوَّم.
		if one.vowel != 0 && one.vowel != other.vowel || one.marked && one.shadda != other.shadda {
			return false
		}
	}
	return true
}

// caseVowels are the vowels a noun's case writes at its end.
const caseVowels = string(arabic.Damma) + string(arabic.Kasra) + string(arabic.Dammatan) + string(arabic.Kasratan) +
	string(arabic.Sukun)

// withoutCaseVowel takes off the case vowel written on a word's last letter, keeping a shadda there.
func withoutCaseVowel(word string) string {
	letters := []rune(word)
	end := len(letters)
	for end > 0 && strings.ContainsRune(caseVowels, letters[end-1]) {
		end--
	}
	return string(letters[:end])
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

// Groups finds the words written as more entries than one, in the order of their first entry. Entries written alike
// are one word; so is a spelling that leaves out some marks of another (أمَان of أَمَان), when no mark disagrees and it
// fits only that one.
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
	keys = joinLessMarked(keys, byKey)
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
		// "May God rest him in peace!" is "May God rest him in peace".
		meaning = strings.Map(func(character rune) rune {
			if unicode.IsLetter(character) || unicode.IsDigit(character) {
				return character
			}
			return ' '
		}, meaning)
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
