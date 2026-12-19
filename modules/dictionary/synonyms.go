package dictionary

import (
	"cmp"
	"math"
	"regexp"
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// synonymGraph holds, for one language, the entries that give each meaning. Two meanings are near when the dictionary
// gives them together for the same Arabic words: keamanan and ketenteraman are both meanings of أَمْن، أَمَان and
// طُمَأْنِينَة. How near is how often they come together, against how often each comes at all (co ÷ √(first × second)).
// The graph is the dictionary's own, so every link can be shown and checked: no model.
type synonymGraph struct {
	entriesOf map[string][]int32
	meanings  [][]string
}

// The rules a synonym must meet.
const (
	// fewestTogether is how many entries, at least, give both meanings.
	fewestTogether = 2
	// weakestSynonym is the least nearness kept.
	weakestSynonym = 0.2
	// mostSynonyms is how many are kept for a search.
	mostSynonyms = 6
	// longestMeaning is the most words a meaning has to count as one: longer ones explain rather than translate.
	longestMeaning = 3
	// shortestMeaning is the fewest characters a meaning has to count as one: shorter ones are abbreviations or letters.
	shortestMeaning = 3
	// synonymWeight is how near, at most, an entry found only by a synonym is.
	synonymWeight = 0.6
	// mostBySynonym is how many entries, at most, a search lists for its synonyms.
	mostBySynonym = 20
	// nearnessScale is what a nearness is multiplied by before it is rounded, to keep hundredths.
	nearnessScale = 100
)

// Synonym is a meaning near the one searched, and how near (0 to 1).
type Synonym struct {
	Text      string  `json:"text"`
	Nearness  float64 `json:"nearness"`
	together  int
	entriesOf []int32
}

// compareSynonyms orders the nearest first, and those as near by their text.
func compareSynonyms(first, second Synonym) int {
	return cmp.Or(cmp.Compare(second.Nearness, first.Nearness), strings.Compare(first.Text, second.Text))
}

// nearestSynonyms are the synonyms kept for a search: each text once, at its highest nearness, the nearest first, and
// no more than mostSynonyms.
func nearestSynonyms(found []Synonym) []Synonym {
	nearestOf := make(map[string]Synonym, len(found))
	for _, synonym := range found {
		if kept, listed := nearestOf[synonym.Text]; !listed || synonym.Nearness > kept.Nearness {
			nearestOf[synonym.Text] = synonym
		}
	}
	nearest := make([]Synonym, 0, len(nearestOf))
	for _, synonym := range nearestOf {
		nearest = append(nearest, synonym)
	}
	slices.SortFunc(nearest, compareSynonyms)
	return nearest[:min(len(nearest), mostSynonyms)]
}

// roundedNearness is a nearness rounded to hundredths.
func roundedNearness(nearness float64) float64 {
	return math.Round(nearness*nearnessScale) / nearnessScale
}

// meaningsOf are the short meanings of an entry in one language, as compared: lower case, notes in brackets left out.
func meaningsOf(text string) []string {
	meanings := []string{}
	for _, meaning := range meaningsWithoutNotes(text) {
		meaning = strings.Join(strings.Fields(meaning), " ")
		if words := len(strings.Fields(meaning)); words == 0 || words > longestMeaning || len(meaning) < shortestMeaning {
			continue
		}
		if !slices.Contains(meanings, meaning) {
			meanings = append(meanings, meaning)
		}
	}
	return meanings
}

// graph is the synonym graph of a language, built the first time it is asked for.
func (lexicon *Dictionary) graph(language Language) *synonymGraph {
	lexicon.synonymsOnce.Do(func() {
		lexicon.synonymGraphs = map[Language]*synonymGraph{}
		for _, translated := range translatedLanguages {
			graph := &synonymGraph{entriesOf: map[string][]int32{}, meanings: make([][]string, len(lexicon.entries))}
			for index := range lexicon.entries {
				graph.meanings[index] = meaningsOf(lexicon.entries[index].searchText(translated))
				for _, meaning := range graph.meanings[index] {
					graph.entriesOf[meaning] = append(graph.entriesOf[meaning], int32(index))
				}
			}
			lexicon.synonymGraphs[translated] = graph
		}
	})
	return lexicon.synonymGraphs[language]
}

// synonymQuery is a search for its synonyms.
type synonymQuery struct {
	query    string
	language Language
}

// Synonyms are the meanings nearest a Malay or English search, or the Arabic words nearest an Arabic one, nearest
// first. The list is shared by every request: it must not be changed.
func (lexicon *Dictionary) Synonyms(query string, language Language) []Synonym {
	return lexicon.synonymAnswers.answer(synonymQuery{query, language}, func() []Synonym {
		if language == Arabic {
			return lexicon.arabicSynonyms(query)
		}
		return lexicon.latinSynonyms(query, language)
	})
}

// latinSynonyms are the meanings nearest a Malay or English search.
func (lexicon *Dictionary) latinSynonyms(query string, language Language) []Synonym {
	graph := lexicon.graph(language)
	searched := normalizeLatin(query)
	giving := graph.entriesOf[searched]
	if len(giving) == 0 {
		return nil
	}
	// Counted by word, not by entry: the senses of one word (تَأْمِين: keamanan, asuransi, garansi) are one voice.
	together := map[string]map[int64]bool{}
	for _, entry := range giving {
		word := lexicon.MainOf(&lexicon.entries[entry]).ID
		for _, meaning := range graph.meanings[entry] {
			if meaning == searched {
				continue
			}
			if together[meaning] == nil {
				together[meaning] = map[int64]bool{}
			}
			together[meaning][word] = true
		}
	}
	found := []Synonym{}
	for meaning, words := range together {
		count := len(words)
		if count < fewestTogether {
			continue
		}
		nearness := float64(count) / math.Sqrt(float64(lexicon.wordsGiving(graph.entriesOf[searched]))*
			float64(lexicon.wordsGiving(graph.entriesOf[meaning])))
		if nearness >= weakestSynonym {
			found = append(found, Synonym{meaning, roundedNearness(nearness), count, graph.entriesOf[meaning]})
		}
	}
	return nearestSynonyms(found)
}

// wordsGiving is how many words, counting the senses of one word once, the entries are.
func (lexicon *Dictionary) wordsGiving(entries []int32) int {
	words := map[int64]bool{}
	for _, entry := range entries {
		words[lexicon.MainOf(&lexicon.entries[entry]).ID] = true
	}
	return len(words)
}

// bySynonyms are the entries that give a synonym of the search, with how near each is, nearest synonym first, leaving
// out those already found.
func (lexicon *Dictionary) bySynonyms(synonyms []Synonym, found map[*Entry]bool) ([]*Entry, map[*Entry]float64) {
	entries, nearness := []*Entry{}, map[*Entry]float64{}
	for _, synonym := range synonyms {
		for _, index := range synonym.entriesOf {
			entry := &lexicon.entries[index]
			if found[entry] {
				continue
			}
			if _, listed := nearness[entry]; !listed {
				if len(entries) == mostBySynonym {
					continue
				}
				entries = append(entries, entry)
			}
			nearness[entry] = max(nearness[entry], synonymWeight*synonym.Nearness)
		}
	}
	return entries, nearness
}

// The rules an Arabic synonym meets.
const (
	// fewestShared is how many meanings, at least, two Arabic words share.
	fewestShared = 2
	// wordsSearched is how many of the words an Arabic search names are compared.
	wordsSearched = 3
)

// translatedMeaning is a short meaning of a word in one of the languages it is explained in.
type translatedMeaning struct {
	language Language
	text     string
}

// arabicSynonyms are the Arabic words that share most meanings, Malay and English, with the words an Arabic search
// names: سِلْم and صُلْح for سَلَام. A word's meanings are those of all its senses.
func (lexicon *Dictionary) arabicSynonyms(query string) []Synonym {
	needle := newArabicNeedle(query)
	searched := map[int64]bool{}
	for _, entry := range lexicon.rank(query, Arabic) {
		if tier, _ := arabicMatch(entry, needle); tier > afterArticle || len(searched) == wordsSearched {
			break
		}
		searched[lexicon.MainOf(entry).ID] = true
	}
	if len(searched) == 0 {
		return nil
	}
	searchedMeanings := map[translatedMeaning]bool{}
	for word := range searched {
		for meaning := range lexicon.meaningSet(lexicon.Find(word)) {
			searchedMeanings[meaning] = true
		}
	}
	shared := map[int64]int{}
	for meaning := range searchedMeanings {
		for _, index := range lexicon.graph(meaning.language).entriesOf[meaning.text] {
			mainEntry := lexicon.MainOf(&lexicon.entries[index])
			// A phrase is not a word to search for instead.
			if !searched[mainEntry.ID] && !mainEntry.Phrase {
				shared[mainEntry.ID]++
			}
		}
	}
	found := []Synonym{}
	for word, count := range shared {
		if count < fewestShared {
			continue
		}
		entry := lexicon.Find(word)
		wordMeanings := lexicon.meaningSet(entry)
		nearness := float64(count) / math.Sqrt(float64(len(searchedMeanings))*float64(len(wordMeanings)))
		if nearness >= weakestSynonym {
			found = append(found, Synonym{Text: wordOf(entry.Arabic), Nearness: roundedNearness(nearness)})
		}
	}
	return nearestSynonyms(found)
}

// meaningSet is every short meaning of a word, in Malay and English, over all its senses.
func (lexicon *Dictionary) meaningSet(entry *Entry) map[translatedMeaning]bool {
	senses := lexicon.sensesOf[entry.ID]
	if len(senses) == 0 {
		senses = []*Entry{entry}
	}
	set := map[translatedMeaning]bool{}
	for _, sense := range senses {
		for _, language := range translatedLanguages {
			for _, meaning := range meaningsOf(sense.searchText(language)) {
				set[translatedMeaning{language, meaning}] = true
			}
		}
	}
	return set
}

// pluralMarkers are what an entry writes before the plural of a word: ج، جـ، ج. or جمع.
var pluralMarkers = []string{
	spell(arabic.Jim), spell(arabic.Jim, arabic.Tatweel), spell(arabic.Jim) + ".", spell(arabic.Jim, arabic.Mim, arabic.Ain),
}

// pluralAfter starts a note of the plural after a word: بَيْرَق ج: بَيَارِق.
var pluralAfter = regexp.MustCompile(`\s(` + strings.Join(quoted(pluralMarkers), "|") + `)\s*:.*$`)

// quoted are the texts written so that a regular expression reads each as it is.
func quoted(texts []string) []string {
	quotedTexts := make([]string, len(texts))
	for index, text := range texts {
		quotedTexts[index] = regexp.QuoteMeta(text)
	}
	return quotedTexts
}

// wordOf is the word of a headword, as a search for it is typed: before its present, without notes in brackets or of
// the plural.
func wordOf(headword string) string {
	word, _, _ := strings.Cut(headword, arabic.FormSeparator)
	word = pluralAfter.ReplaceAllString(word, "")
	word = strings.TrimSpace(withoutNotes(word))
	if first, _, found := strings.Cut(word, string(arabic.Comma)); found {
		word = first
	}
	return strings.Join(strings.Fields(word), " ")
}
