package dictionary

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strings"
)

// Relevance is how near an entry is to what was searched, from 0 to 100: 100 when a meaning is the word searched
// ("Keamanan" for keamanan), less as the meaning says more besides it ("Berkaitan dengan keamanan", then "Semoga Allah
// memberi keamanan"), a later meaning a little less than the first, and a phrase less than a word. The search is ranked
// by it, and each card shows it.

// relevanceStopWords say nothing of a meaning and are not counted in it.
var relevanceStopWords = map[string]bool{}

func init() {
	for _, word := range strings.Fields(`dan atau yang di ke dari daripada untuk utk dlm dalam dengan dgn akan kepada pada
		ini itu oleh sbg sebagai tentang yg kpd spt seperti sesuatu seseorang sso sst
		to the of a an and or in on for with by from as at be is something someone sth sb`) {
		relevanceStopWords[word] = true
	}
}

// meaningWordsOf are the words of a meaning that count.
func meaningWordsOf(meaning string) []string {
	words := []string{}
	for _, word := range strings.FieldsFunc(meaning, func(character rune) bool {
		return !(character >= 'a' && character <= 'z' || character >= '0' && character <= '9' || character == '-')
	}) {
		if !relevanceStopWords[word] {
			words = append(words, word)
		}
	}
	return words
}

// wordNearness is how well a word of a meaning stands for a word searched: 1 the word itself, 0.8 the word with more
// after it (keamanannya), 0.5 the word inside another (aman in keamanan).
func wordNearness(word, searched string) float64 {
	switch {
	case word == searched:
		return 1
	case strings.HasPrefix(word, searched):
		return 0.8
	case strings.Contains(word, searched):
		return 0.5
	}
	return 0
}

// meaningNearness is how near one meaning is to the words searched: how much of the search it holds, and how little
// else it says.
func meaningNearness(meaning string, searched []string) float64 {
	words := meaningWordsOf(meaning)
	if len(words) == 0 || len(searched) == 0 {
		return 0
	}
	held := 0.0
	for _, one := range searched {
		best := 0.0
		for _, word := range words {
			best = max(best, wordNearness(word, one))
		}
		held += best
	}
	recall := held / float64(len(searched))
	precision := held / float64(max(len(words), len(searched)))
	return recall * (0.4 + 0.6*precision)
}

// The weights of a meaning's place and of a phrase.
const (
	laterMeaning = 0.92
	phraseWeight = 0.9
)

// bracketedNote is a note in brackets after a meaning: a field (Syar, Bhs) or what it applies to. It says something of
// the meaning, not the meaning, so it does not count.
var bracketedNote = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)

// latinRelevance is how near an entry's meanings in one language are to a Malay or English search. The meanings are
// split at commas and semicolons; a slash joins words of one meaning ("Pemandu Haji / Umrah").
func latinRelevance(text, query string) float64 {
	searched := meaningWordsOf(query)
	if len(searched) == 0 {
		searched = strings.Fields(query)
	}
	best := 0.0
	for index, meaning := range strings.FieldsFunc(bracketedNote.ReplaceAllString(text, " "), func(character rune) bool {
		return character == ',' || character == ';'
	}) {
		nearness := meaningNearness(strings.TrimSpace(meaning), searched)
		if index > 0 {
			nearness *= laterMeaning
		}
		best = max(best, nearness)
	}
	return best
}

// arabicTierNearness is how near each tier of an Arabic search is.
var arabicTierNearness = map[int]float64{
	0: 1, 1: 0.96, 2: 0.85, 3: 0.8, formsTier: 0.7, formsTier + 1: 0.68, insideWord: 0.4,
}

// arabicRelevance is how near an entry is to an Arabic search: by how its word is met, and less when the headword is
// a phrase of several words (لاَ بَأْسَ for بأس).
func arabicRelevance(entry *Entry, needle arabicNeedle) float64 {
	tier, ok := arabicMatch(entry, needle)
	if !ok {
		return 0
	}
	nearness := arabicTierNearness[tier]
	if words := len(arabicWords(entry.searchHeadword)); words > 1 {
		nearness *= 0.6 + 0.4/float64(words)
	}
	return nearness
}

// relevanceOf is an entry's relevance to a search, in percent.
func (d *Dictionary) relevanceOf(entry *Entry, query string, language Language) int {
	nearness := 0.0
	switch language {
	case Arabic:
		nearness = arabicRelevance(entry, newArabicNeedle(query))
	default:
		nearness = latinRelevance(entry.searchText(language), NormalizeLatin(query))
		if entry.Phrase {
			nearness *= phraseWeight
		}
	}
	return int(math.Round(nearness * 100))
}

// Relevance is how near each entry of a page of results is to the search, in percent. A word written as several
// entries is as near as its nearest sense.
func (d *Dictionary) Relevance(entries []*Entry, query string, language Language) map[int64]int {
	scores := make(map[int64]int, len(entries))
	for _, entry := range entries {
		best := d.relevanceOf(entry, query, language)
		for _, sense := range d.sensesOf[entry.ID] {
			best = max(best, d.relevanceOf(sense, query, language))
		}
		scores[entry.ID] = best
	}
	return scores
}

// commonness is how much a word is used in the dictionary itself: the phrases built on it and the senses it has. Of
// two words that mean what was searched (كِتَاب and سِفْر for "buku"), the one more used is the more likely answer.
func (d *Dictionary) commonness(entry *Entry) int {
	main := d.MainOf(entry)
	return len(d.phrasesOfWord(main)) + len(d.sensesOf[main.ID])
}

// byRelevance orders found entries by their relevance, then the more used word first, then the shorter text, then by
// id.
func (d *Dictionary) byRelevance(entries []*Entry, query string, language Language) []*Entry {
	type scored struct {
		entry               *Entry
		score, used, length int
	}
	all := make([]scored, len(entries))
	for index, entry := range entries {
		all[index] = scored{entry, d.relevanceOf(entry, query, language), d.commonness(entry),
			len(entry.searchText(language))}
	}
	slices.SortStableFunc(all, func(a, b scored) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(b.used, a.used), cmp.Compare(a.length, b.length),
			cmp.Compare(a.entry.ID, b.entry.ID))
	})
	ordered := make([]*Entry, len(all))
	for index, one := range all {
		ordered[index] = one.entry
	}
	return ordered
}
