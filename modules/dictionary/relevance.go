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

// innerStopWords counts the small words after a meaning's first word that counts: "to" before write says nothing, but
// "write to" is not write.
func innerStopWords(meaning string) int {
	count, started := 0, false
	for _, word := range strings.FieldsFunc(meaning, func(character rune) bool {
		return !(character >= 'a' && character <= 'z' || character >= '0' && character <= '9' || character == '-')
	}) {
		switch {
		case !relevanceStopWords[word]:
			started = true
		case started:
			count++
		}
	}
	return count
}

// wordNearness is how well a word of a meaning stands for a word searched: 1 the word itself, 0.7 the word with more
// after it (deringan for dering: changed from the word searched), 0.65 a word on the same root (menulis for tulis; but
// menyakitkan is not kesakitan), 0.5 the word inside another.
func (d *Dictionary) wordNearness(word, searched string, language Language) float64 {
	switch {
	case word == searched:
		return 1
	case d.isVerbOf(word, searched, language):
		return verbNearness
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
	precision := float64(about) / float64(max(len(words)+innerStopWords(meaning), len(searched)))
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
	// surest answer to bunyi; "Bunyi, Suara, Denting, Dering, Resonansi" may or may not be what was meant. A meaning
	// that says the search too takes nothing off: "To Write, Pen, Inscribe, Write Down" is all about write.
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
	// The meanings that say the search: the others are what the entry says besides it.
	holding := 0
	for index, meaning := range meanings {
		nearness := d.meaningNearness(strings.TrimSpace(meaning), searched, language)
		if nearness > 0 {
			holding++
		}
		best = max(best, nearness*placeWeight(index, laterMeaning, laterMeaningFloor))
	}
	return best * placeWeight(len(meanings)-holding, moreMeanings, moreMeaningsFloor)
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
		if isStateVerb(entry) && !asksState(query) {
			nearness *= stateVerbWeight
		}
	}
	return int(math.Round(nearness * 100))
}

// stateVerbWeight is the weight of a verb of being for a search that does not ask for one: جَمُلَ is "To Be Or Become
// Beautiful", and the dictionary writes it "Cantik" too, but one who searches beautiful or cantik is after جَمِيْل.
const stateVerbWeight = 0.9

// isStateVerb says whether an entry is a verb of being: its English says "to be" or "to become" the meanings it
// gives.
func isStateVerb(entry *Entry) bool {
	english := entry.searchText(English)
	return strings.HasPrefix(english, "to be ") || strings.HasPrefix(english, "to become ")
}

// asksState says whether a search asks for being something: to be beautiful, menjadi cantik.
func asksState(query string) bool {
	return slices.ContainsFunc(strings.Fields(NormalizeLatin(query)), func(word string) bool {
		return word == "be" || word == "become" || word == "menjadi" || word == "jadi"
	})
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

// exactness is 1 when an entry's meanings write every word searched as it was typed (Dering for dering), 0 when they
// write only words changed from it (Deringan) or built on its root: a word as typed comes first. An Arabic search is
// already ranked by how its word is met.
func (d *Dictionary) exactness(entry *Entry, searched []string, language Language) int {
	if language == Arabic || len(searched) == 0 {
		return 1
	}
	words := meaningWordsOf(bracketedNote.ReplaceAllString(entry.searchText(language), " "))
	for _, one := range searched {
		if !slices.ContainsFunc(words, func(word string) bool { return word == one || d.isVerbOf(word, one, language) }) {
			return 0
		}
	}
	return 1
}

// primary is 1 when what was searched is the word's main meaning: the first meaning of its first sense (كَتَبَ is first
// "Menulis"; وَضَعَ is "Meletak", and "Menulis" only in its fourth sense). Of words as exact, those that mean it first
// come first. An Arabic search is ranked by how its word is met.
func (d *Dictionary) primary(entry *Entry, searched []string, language Language) int {
	if language == Arabic || len(searched) == 0 || d.senseIn(entry, language) > 1 {
		return 0
	}
	meanings := strings.FieldsFunc(bracketedNote.ReplaceAllString(entry.searchText(language), " "),
		func(character rune) bool { return character == ',' || character == ';' })
	if len(meanings) == 0 {
		return 0
	}
	if d.meaningNearness(strings.TrimSpace(meanings[0]), searched, language) >= verbNearness {
		return 1
	}
	return 0
}

// senseIn is an entry's place among the senses of its word, from 1, as a search in a language weighs it. A word whose
// first sense has no meaning in that language may give it again further on: قَدِيْم is first "Yang Tua, Kuno, Antik",
// in Malay only, and its second sense, "Yang Lama, Yang Antik", is the one in English, "Old, Ancient". A later sense
// that shares a meaning in the other language with the first sense is the first sense for that language.
func (d *Dictionary) senseIn(entry *Entry, language Language) int {
	place := max(entry.SenseNumber, 1)
	senses := d.sensesOf[d.MainOf(entry).ID]
	if place == 1 || len(senses) == 0 || language == Arabic || senses[0].searchText(language) != "" {
		return place
	}
	other := English
	if language == English {
		other = Malay
	}
	first := meaningsSaid(senses[0].searchText(other))
	for meaning := range meaningsSaid(entry.searchText(other)) {
		if first[meaning] {
			return 1
		}
	}
	return place
}

// meaningsSaid are the meanings of a text, each as its words that count: "Yang Antik" is antik.
func meaningsSaid(text string) map[string]bool {
	said := map[string]bool{}
	for _, meaning := range meaningsOf(text) {
		if words := meaningWordsOf(meaning); len(words) > 0 {
			said[strings.Join(words, " ")] = true
		}
	}
	return said
}

// verbNearness is how near the verb of a root is to the root searched: Malay dictionaries give a verb's meaning as
// its meN- form (اِشْتَرَى is "Membeli"), while a learner types the root (beli).
const verbNearness = 0.95

// isVerbOf says whether a Malay word is the meN- verb of a root searched as it is: membeli of beli, menulis of tulis,
// memahami of faham. A verb in -kan makes or does for (mencantikkan of cantik, to beautify): it means something else.
func (d *Dictionary) isVerbOf(word, searched string, language Language) bool {
	return language == Malay && strings.HasPrefix(word, "me") && len(word) > len(searched) &&
		!(strings.HasSuffix(word, "kan") && !strings.HasSuffix(searched, "kan")) &&
		d.root(searched, language) == searched && d.root(word, language) == searched
}

// mostUsedBonus is how many points the most used word among the results adds when ordering, the others in proportion:
// of دَقِيق, whose one sense "Kecil" is 100, and صَغِير, which says "Kecil" among others (96), صَغِير is the answer a
// reader looks for. It is enough to settle a few points, never to lift a word whose meaning is far. Measured on the
// chosen searches: 6 points, among results within 5 of the nearest, put the right answer in the first three most often.
const mostUsedBonus = 6.0

// primaryBonus is how many points a word adds when what was searched is its main meaning: كَتَبَ is first "write",
// خَطَّ is "draw" and "write" only in its second sense.
const primaryBonus = 3

// contenders is how many points below the nearest result a word still competes with it for the bonus of use.
const contenders = 5

// byRelevance orders found entries: those that write the word as typed first, then by relevance, so the percent shown
// only ever goes down; of entries as near, a word's first sense before a later one (كَتَبَ is first "write"; وَضَعَ is
// so only in its fourth sense), then the more used word, the shorter text, the id.
func (d *Dictionary) byRelevance(entries []*Entry, query string, language Language) []*Entry {
	type scored struct {
		entry                                      *Entry
		exact, primary, score, sense, used, length int
	}
	searched := meaningWordsOf(NormalizeLatin(query))
	all := make([]scored, len(entries))
	best := 0
	for index, entry := range entries {
		all[index] = scored{entry, d.exactness(entry, searched, language), d.primary(entry, searched, language),
			d.relevanceOf(entry, query, language), d.senseIn(entry, language), d.commonness(entry),
			len(entry.searchText(language))}
		best = max(best, all[index].score)
	}
	// The use of a word is weighed against the others that answer as well: those within contenders of the nearest.
	mostUsed := 1
	for _, one := range all {
		if one.score >= best-contenders {
			mostUsed = max(mostUsed, one.used)
		}
	}
	// Whole points, so results as near and as used are still ordered by their sense.
	ordering := func(one scored) int {
		// A word used much for its other senses is not used much for a minor one: from the third sense on, the bonus
		// shrinks (the fourth gets half).
		share := min(1, 2/float64(one.sense))
		return one.score + primaryBonus*one.primary +
			int(math.Round(share*mostUsedBonus*float64(min(one.used, mostUsed))/float64(mostUsed)))
	}
	slices.SortStableFunc(all, func(a, b scored) int {
		return cmp.Or(cmp.Compare(b.exact, a.exact), cmp.Compare(ordering(b), ordering(a)),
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
