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

// wordNearness is how well a word of a meaning stands for a word searched: 1 the word itself, 0.7 the word with more
// after it (deringan for dering: changed from the word searched), 0.65 a word on the same root (menulis for tulis; but
// menyakitkan is not kesakitan), 0.5 the word inside another.
func (d *Dictionary) wordNearness(word, searched string, language Language) float64 {
	switch {
	case word == searched:
		return 1
	case strings.HasPrefix(word, searched):
		return 0.7
	case d.rootOf(word, searched, language):
		return 0.65
	case strings.Contains(word, searched):
		return 0.5
	}
	return 0
}

// meaningNearness is how near one meaning is to the words searched: how much of the search it holds, and how little
// else it says.
func (d *Dictionary) meaningNearness(meaning string, searched []string, language Language) float64 {
	words := meaningWordsOf(meaning)
	if len(words) == 0 || len(searched) == 0 {
		return 0
	}
	// How well the search is held, and how many words of the meaning are the search's rather than something else:
	// "Menulis" is all about tulis, "Papan Tulis" only half.
	held := 0.0
	for _, one := range searched {
		best := 0.0
		for _, word := range words {
			best = max(best, d.wordNearness(word, one, language))
		}
		held += best
	}
	about := 0
	for _, word := range words {
		if slices.ContainsFunc(searched, func(one string) bool { return d.wordNearness(word, one, language) > 0 }) {
			about++
		}
	}
	recall := held / float64(len(searched))
	precision := float64(about) / float64(max(len(words), len(searched)))
	return recall * (0.4 + 0.6*precision)
}

// The weights of a meaning's place and of a phrase: each meaning after the first in an entry weighs a little less,
// down to a floor. A sense's place in its word does not count: the words with most senses are the most used, and the
// card shows the sense that was met first.
const (
	laterMeaning      = 0.05
	laterMeaningFloor = 0.75
	phraseWeight      = 0.9
	// moreMeanings is what each meaning beside the one met takes off, down to moreMeaningsFloor: "Bunyi" alone is the
	// surest answer to bunyi; "Bunyi, Suara, Denting, Dering, Resonansi" may or may not be what was meant.
	moreMeanings      = 0.01
	moreMeaningsFloor = 0.95
)

// placeWeight is the weight of the place-th thing, from 0, losing step each, down to floor.
func placeWeight(place int, step, floor float64) float64 {
	return max(floor, 1-step*float64(place))
}

// bracketedNote is a note in brackets after a meaning: a field (Syar, Bhs) or what it applies to. It says something of
// the meaning, not the meaning, so it does not count.
var bracketedNote = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)

// latinRelevance is how near an entry's meanings in one language are to a Malay or English search. The meanings are
// split at commas and semicolons; a slash joins words of one meaning ("Pemandu Haji / Umrah").
func (d *Dictionary) latinRelevance(text, query string, language Language) float64 {
	searched := meaningWordsOf(query)
	if len(searched) == 0 {
		searched = strings.Fields(query)
	}
	best := 0.0
	meanings := strings.FieldsFunc(bracketedNote.ReplaceAllString(text, " "), func(character rune) bool {
		return character == ',' || character == ';'
	})
	for index, meaning := range meanings {
		nearness := d.meaningNearness(strings.TrimSpace(meaning), searched, language)
		best = max(best, nearness*placeWeight(index, laterMeaning, laterMeaningFloor))
	}
	return best * placeWeight(len(meanings)-1, moreMeanings, moreMeaningsFloor)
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
		nearness = d.latinRelevance(entry.searchText(language), NormalizeLatin(query), language)
		if entry.Phrase {
			nearness *= phraseWeight
		}
	}
	return int(math.Round(nearness * 100))
}

// Match is how near a result is to the search, in percent, and for a word written as several entries, the sense
// that is nearest: the card shows it first.
type Match struct {
	Score int   `json:"score"`
	Sense int64 `json:"sense,omitempty"`
}

// Relevance is how near each entry of a page of results is to the search. A word written as several entries is as
// near as its nearest sense.
func (d *Dictionary) Relevance(entries []*Entry, query string, language Language) map[int64]Match {
	matches := make(map[int64]Match, len(entries))
	// An entry found only by a synonym is as near as the synonym, at most synonymWeight.
	_, bySynonym := d.bySynonyms(d.Synonyms(query, language), map[*Entry]bool{})
	for _, entry := range entries {
		best := Match{Score: d.relevanceOf(entry, query, language)}
		if best.Score == 0 {
			best.Score = int(math.Round(bySynonym[entry] * 100))
		}
		for _, sense := range d.sensesOf[entry.ID] {
			if score := d.relevanceOf(sense, query, language); score > best.Score || best.Sense == 0 && score == best.Score {
				best = Match{score, sense.ID}
			}
		}
		matches[entry.ID] = best
	}
	return matches
}

// commonness is how much a word is used in the dictionary itself: the phrases built on it and the senses it has. Of
// two words that mean what was searched (كِتَاب and سِفْر for "buku"), the one more used is the more likely answer.
func (d *Dictionary) commonness(entry *Entry) int {
	main := d.MainOf(entry)
	return len(d.phrasesOfWord(main)) + len(d.sensesOf[main.ID])
}

// exactness is 1 when an entry's meanings write every word searched as it was typed (Dering for dering), 0 when they
// write only words changed from it (Deringan) or built on its root: a word as typed comes first. An Arabic search is
// already ranked by how its word is met.
func (d *Dictionary) exactness(entry *Entry, searched []string, language Language) int {
	if language == Arabic || len(searched) == 0 {
		return 1
	}
	words := meaningWordsOf(bracketedNote.ReplaceAllString(entry.searchText(language), " "))
	for _, one := range searched {
		if !slices.Contains(words, one) {
			return 0
		}
	}
	return 1
}

// mostUsedBonus is how many points, at most, the use of a word adds when ordering: of a rare word whose one meaning is
// "Book" (100) and كِتَاب, which says "Book" among others (96), كِتَاب is the answer a reader looks for.
const mostUsedBonus = 4

// usedBonus is the points a word's use adds when ordering: one for each doubling of its phrases and senses.
func usedBonus(used int) int {
	return min(mostUsedBonus, int(math.Log2(float64(used)+1)))
}

// byRelevance orders found entries: those that write the word as typed first, then by relevance, so the percent shown
// only ever goes down; of entries as near, a word's first sense before a later one (كَتَبَ is first "write"; وَضَعَ is
// so only in its fourth sense), then the more used word, the shorter text, the id.
func (d *Dictionary) byRelevance(entries []*Entry, query string, language Language) []*Entry {
	type scored struct {
		entry                             *Entry
		exact, score, sense, used, length int
	}
	searched := meaningWordsOf(NormalizeLatin(query))
	all := make([]scored, len(entries))
	for index, entry := range entries {
		all[index] = scored{entry, d.exactness(entry, searched, language), d.relevanceOf(entry, query, language),
			max(entry.SenseNumber, 1), d.commonness(entry), len(entry.searchText(language))}
	}
	slices.SortStableFunc(all, func(a, b scored) int {
		return cmp.Or(cmp.Compare(b.exact, a.exact), cmp.Compare(b.score+usedBonus(b.used), a.score+usedBonus(a.used)),
			cmp.Compare(a.sense, b.sense),
			cmp.Compare(b.used, a.used), cmp.Compare(a.length, b.length),
			cmp.Compare(a.entry.ID, b.entry.ID))
	})
	ordered := make([]*Entry, len(all))
	for index, one := range all {
		ordered[index] = one.entry
	}
	return ordered
}
