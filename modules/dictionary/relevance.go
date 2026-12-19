package dictionary

import (
	"cmp"
	"math"
	"slices"
	"strings"
)

// percentScale turns a nearness from 0 to 1 into a relevance in percent.
const percentScale = 100

// relevanceStopWords say nothing of a meaning and are not counted in it.
var relevanceStopWords = wordSet(strings.Fields(`dan atau yang di ke dari daripada untuk utk dlm dalam dengan dgn akan kepada pada
	ini itu oleh sbg sebagai tentang yg kpd spt seperti sesuatu seseorang sso sst
	to the of a an and or in on for with by from as at be is something someone sth sb`))

// wordSet makes a set of words.
func wordSet(words []string) map[string]bool {
	set := make(map[string]bool, len(words))
	for _, word := range words {
		set[word] = true
	}
	return set
}

// meaningWordFields are the words a meaning is written with, stop words included.
func meaningWordFields(meaning string) []string {
	return strings.FieldsFunc(meaning, func(character rune) bool { return !isMeaningWordCharacter(character) })
}

// meaningWordsOf are the words of a meaning that count.
func meaningWordsOf(meaning string) []string {
	words := []string{}
	for _, word := range meaningWordFields(meaning) {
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
	for _, word := range meaningWordFields(meaning) {
		switch {
		case !relevanceStopWords[word]:
			started = true
		case started:
			count++
		}
	}
	return count
}

// How near a word of a meaning is to a word searched, by how it is written; a verb's nearness is verbNearness.
const (
	exactWordNearness = 1.0
	// extendedWordNearness is the word with more after it (deringan for dering: changed from the word searched).
	extendedWordNearness = 0.7
	// sameRootNearness is a word on the same root (menulis for tulis; but menyakitkan is not kesakitan).
	sameRootNearness = 0.65
	// insideWordNearness is the word inside another.
	insideWordNearness = 0.5
)

// wordNearness is how well a word of a meaning stands for a word searched.
func (lexicon *Dictionary) wordNearness(word, searched string, language Language) float64 {
	switch {
	case word == searched:
		return exactWordNearness
	case lexicon.isVerbOf(word, searched, language):
		return verbNearness
	case strings.HasPrefix(word, searched):
		return extendedWordNearness
	case lexicon.rootOf(word, searched, language):
		return sameRootNearness
	case strings.Contains(word, searched):
		return insideWordNearness
	}
	return 0
}

// A meaning is weighed by how much of the search it holds (recall) and how much of it is about the search (precision):
// a meaning with nothing else to say keeps all of its recall, one that says only other things keeps unfocusedWeight of
// it.
const (
	unfocusedWeight = 0.4
	focusedWeight   = 1 - unfocusedWeight
)

// meaningNearness is how near one meaning is to the words searched: how much of the search it holds, and how little
// else it says.
func (lexicon *Dictionary) meaningNearness(meaning string, searched []string, language Language) float64 {
	words := meaningWordsOf(meaning)
	if len(words) == 0 || len(searched) == 0 {
		return 0
	}
	// How well the search is held, and how many words of the meaning are the search's rather than something else:
	// "Menulis" is all about tulis, "Papan Tulis" only half.
	held := 0.0
	for _, searchedWord := range searched {
		best := 0.0
		for _, word := range words {
			best = max(best, lexicon.wordNearness(word, searchedWord, language))
		}
		held += best
	}
	about := 0
	for _, word := range words {
		if slices.ContainsFunc(searched, func(searchedWord string) bool {
			return lexicon.wordNearness(word, searchedWord, language) > 0
		}) {
			about++
		}
	}
	recall := held / float64(len(searched))
	precision := float64(about) / float64(max(len(words)+innerStopWords(meaning), len(searched)))
	return recall * (unfocusedWeight + focusedWeight*precision)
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

// positionWeight is the weight of the thing at a position, from 0, losing step each, down to floor.
func positionWeight(position int, step, floor float64) float64 {
	return max(floor, 1-step*float64(position))
}

// latinRelevance is how near an entry's meanings in one language are to a Malay or English search. The meanings are
// split at commas and semicolons; a slash joins words of one meaning ("Pemandu Haji / Umrah").
func (lexicon *Dictionary) latinRelevance(text, query string, language Language) float64 {
	searched := meaningWordsOf(query)
	if len(searched) == 0 {
		searched = strings.Fields(query)
	}
	best := 0.0
	meanings := meaningsWithoutNotes(text)
	// The meanings that say the search: the others are what the entry says besides it.
	holding := 0
	for index, meaning := range meanings {
		nearness := lexicon.meaningNearness(strings.TrimSpace(meaning), searched, language)
		if nearness > 0 {
			holding++
		}
		best = max(best, nearness*positionWeight(index, laterMeaning, laterMeaningFloor))
	}
	return best * positionWeight(len(meanings)-holding, moreMeanings, moreMeaningsFloor)
}

// arabicTierNearness is how near each tier of an Arabic search is.
var arabicTierNearness = map[arabicTier]float64{
	wordItself: 1, afterArticle: 0.96, withEndings: 0.85, afterJoinedLetter: 0.8,
	formsTier + wordItself: 0.7, formsTier + afterArticle: 0.68, insideWord: 0.4,
}

// A headword of several words is less near than one word: its nearness is multiWordFloor, and the rest shared by its
// words (لاَ بَأْسَ is a phrase, and less near to بأس than بَأْس).
const (
	multiWordFloor = 0.6
	multiWordShare = 1 - multiWordFloor
)

// arabicRelevance is how near an entry is to an Arabic search: by how its word is met, and less when the headword is
// a phrase of several words (لاَ بَأْسَ for بأس).
func arabicRelevance(entry *Entry, needle arabicNeedle) float64 {
	tier, ok := arabicMatch(entry, needle)
	if !ok {
		return 0
	}
	nearness := arabicTierNearness[tier]
	if words := len(arabicWords(entry.searchHeadword)); words > 1 {
		nearness *= multiWordFloor + multiWordShare/float64(words)
	}
	return nearness
}

// relevanceOf is an entry's relevance to a search, in percent, from 0 to 100: 100 when a meaning is the word searched
// ("Keamanan" for keamanan), less as the meaning says more besides it ("Berkaitan dengan keamanan", then "Semoga Allah
// memberi keamanan"), a later meaning a little less than the first, and a phrase less than a word. The search is ranked
// by it, and each card shows it.
func (lexicon *Dictionary) relevanceOf(entry *Entry, query string, language Language) int {
	nearness := 0.0
	if language == Arabic {
		nearness = arabicRelevance(entry, newArabicNeedle(query))
	} else {
		nearness = lexicon.latinRelevance(entry.searchText(language), normalizeLatin(query), language)
		if entry.Phrase {
			nearness *= phraseWeight
		}
		if isStateVerb(entry) && !asksState(query) {
			nearness *= stateVerbWeight
		}
	}
	return int(math.Round(nearness * percentScale))
}

// stateVerbWeight is the weight of a verb of being for a search that does not ask for one: جَمُلَ is "To Be Or Become
// Beautiful", and the dictionary writes it "Cantik" too, but one who searches beautiful or cantik is after جَمِيْل.
const stateVerbWeight = 0.9

// stateVerbOpenings are how the English of a verb of being begins.
var stateVerbOpenings = []string{"to be ", "to become "}

// stateSearchWords are the words of a search that asks for being something: to be beautiful, menjadi cantik.
var stateSearchWords = wordSet([]string{"be", "become", "menjadi", "jadi"})

// isStateVerb says whether an entry is a verb of being: its English says "to be" or "to become" the meanings it
// gives.
func isStateVerb(entry *Entry) bool {
	english := entry.searchText(English)
	return slices.ContainsFunc(stateVerbOpenings, func(opening string) bool { return strings.HasPrefix(english, opening) })
}

// asksState says whether a search asks for being something.
func asksState(query string) bool {
	return slices.ContainsFunc(strings.Fields(normalizeLatin(query)), func(word string) bool { return stateSearchWords[word] })
}

// ResultRelevance is how near a result is to the search, in percent, and for a word written as several entries, the
// sense that is nearest: the card shows it first.
type ResultRelevance struct {
	Score int   `json:"score"`
	Sense int64 `json:"sense,omitempty"`
}

// Relevance is how near each entry of a page of results is to the search. A word written as several entries is as
// near as its nearest sense.
func (lexicon *Dictionary) Relevance(entries []*Entry, query string, language Language) map[int64]ResultRelevance {
	relevance := make(map[int64]ResultRelevance, len(entries))
	// An entry found only by a synonym is as near as the synonym, at most synonymWeight.
	_, bySynonym := lexicon.bySynonyms(lexicon.Synonyms(query, language), map[*Entry]bool{})
	for _, entry := range entries {
		best := ResultRelevance{Score: lexicon.relevanceOf(entry, query, language)}
		if best.Score == 0 {
			best.Score = int(math.Round(bySynonym[entry] * percentScale))
		}
		for _, sense := range lexicon.sensesOf[entry.ID] {
			if score := lexicon.relevanceOf(sense, query, language); score > best.Score || best.Sense == 0 && score == best.Score {
				best = ResultRelevance{score, sense.ID}
			}
		}
		relevance[entry.ID] = best
	}
	return relevance
}

// exactness is 1 when an entry's meanings write every word searched as it was typed (Dering for dering), 0 when they
// write only words changed from it (Deringan) or built on its root: a word as typed comes first. An Arabic search is
// already ranked by how its word is met.
func (lexicon *Dictionary) exactness(entry *Entry, searched []string, language Language) int {
	if language == Arabic || len(searched) == 0 {
		return 1
	}
	words := meaningWordsOf(withoutNotes(entry.searchText(language)))
	for _, searchedWord := range searched {
		if !slices.ContainsFunc(words, func(word string) bool {
			return word == searchedWord || lexicon.isVerbOf(word, searchedWord, language)
		}) {
			return 0
		}
	}
	return 1
}

// primary is 1 when what was searched is the word's main meaning: the first meaning of its first sense (كَتَبَ is first
// "Menulis"; وَضَعَ is "Meletak", and "Menulis" only in its fourth sense). Of words as exact, those that mean it first
// come first. An Arabic search is ranked by how its word is met.
func (lexicon *Dictionary) primary(entry *Entry, searched []string, language Language) int {
	if language == Arabic || len(searched) == 0 || lexicon.senseIn(entry, language) > 1 {
		return 0
	}
	meanings := meaningsWithoutNotes(entry.searchText(language))
	if len(meanings) == 0 {
		return 0
	}
	if lexicon.meaningNearness(strings.TrimSpace(meanings[0]), searched, language) >= verbNearness {
		return 1
	}
	return 0
}

// The prefix and ending that make the verb of a root in Malay.
const (
	verbPrefix = "me"
	// causativeSuffix makes a verb that makes or does for: mencantikkan is to beautify.
	causativeSuffix = "kan"
)

// verbNearness is how near the verb of a root is to the root searched: Malay dictionaries give a verb's meaning as
// its meN- form (اِشْتَرَى is "Membeli"), while a learner types the root (beli).
const verbNearness = 0.95

// isVerbOf says whether a Malay word is the meN- verb of a root searched as it is: membeli of beli, menulis of tulis,
// memahami of faham. A verb in -kan makes or does for (mencantikkan of cantik, to beautify): it means something else.
func (lexicon *Dictionary) isVerbOf(word, searched string, language Language) bool {
	return language == Malay && strings.HasPrefix(word, verbPrefix) && len(word) > len(searched) &&
		!(strings.HasSuffix(word, causativeSuffix) && !strings.HasSuffix(searched, causativeSuffix)) &&
		lexicon.root(searched, language) == searched && lexicon.root(word, language) == searched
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

// fullBonusSenses is how many of a word's senses keep the whole bonus of use: from the third sense on, the bonus
// shrinks in proportion (the fourth gets half).
const fullBonusSenses = 2

// scoredEntry is a found entry with what orders it.
type scoredEntry struct {
	entry                                      *Entry
	exact, primary, score, sense, used, length int
}

// byRelevance orders found entries: those that write the word as typed first, then by relevance, so the percent shown
// only ever goes down; of entries as near, a word's first sense before a later one (كَتَبَ is first "write"; وَضَعَ is
// so only in its fourth sense), then the more used word, the shorter text, the id.
func (lexicon *Dictionary) byRelevance(entries []*Entry, query string, language Language) []*Entry {
	searched := meaningWordsOf(normalizeLatin(query))
	candidates := make([]scoredEntry, len(entries))
	best := 0
	for index, entry := range entries {
		candidates[index] = scoredEntry{entry, lexicon.exactness(entry, searched, language), lexicon.primary(entry, searched, language),
			lexicon.relevanceOf(entry, query, language), lexicon.senseIn(entry, language), lexicon.commonness(entry),
			len(entry.searchText(language))}
		best = max(best, candidates[index].score)
	}
	// The use of a word is weighed against the others that answer as well: those within contenders of the nearest. At
	// least 1, so the use of a word is a share of something.
	mostUsed := 1
	for _, candidate := range candidates {
		if candidate.score >= best-contenders {
			mostUsed = max(mostUsed, candidate.used)
		}
	}
	// Whole points, so results as near and as used are still ordered by their sense.
	ordering := func(candidate scoredEntry) int {
		// A word used much for its other senses is not used much for a minor one.
		share := min(1, fullBonusSenses/float64(candidate.sense))
		return candidate.score + primaryBonus*candidate.primary +
			int(math.Round(share*mostUsedBonus*float64(min(candidate.used, mostUsed))/float64(mostUsed)))
	}
	slices.SortStableFunc(candidates, func(first, second scoredEntry) int {
		return cmp.Or(cmp.Compare(second.exact, first.exact), cmp.Compare(ordering(second), ordering(first)),
			cmp.Compare(first.sense, second.sense),
			cmp.Compare(second.used, first.used), cmp.Compare(first.length, second.length),
			cmp.Compare(first.entry.ID, second.entry.ID))
	})
	ordered := make([]*Entry, len(candidates))
	for index, candidate := range candidates {
		ordered[index] = candidate.entry
	}
	return ordered
}
