package dictionary

import (
	"math"
	"slices"
	"strings"
)

// Two meanings are near when the dictionary gives them together for the same Arabic words: keamanan and ketenteraman
// are both meanings of أَمْن، أَمَان and طُمَأْنِينَة. How near is how often they come together, against how often each
// comes at all (co ÷ √(a × b)). The graph is the dictionary's own, so every link can be shown and checked: no model.

// synonymGraph holds, for one language, the entries that give each meaning.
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
	// synonymWeight is how near, at most, an entry found only by a synonym is.
	synonymWeight = 0.6
	// mostBySynonym is how many entries, at most, a search lists for its synonyms.
	mostBySynonym = 20
)

// Synonym is a meaning near the one searched, and how near (0 to 1).
type Synonym struct {
	Text      string  `json:"text"`
	Nearness  float64 `json:"nearness"`
	together  int
	entriesOf []int32
}

// meaningsOf are the short meanings of an entry in one language, as compared: lower case, notes in brackets left out.
func meaningsOf(text string) []string {
	meanings := []string{}
	for _, meaning := range strings.FieldsFunc(bracketedNote.ReplaceAllString(text, " "), func(character rune) bool {
		return character == ',' || character == ';'
	}) {
		meaning = strings.Join(strings.Fields(meaning), " ")
		if words := len(strings.Fields(meaning)); words == 0 || words > longestMeaning || len(meaning) < 3 {
			continue
		}
		if !slices.Contains(meanings, meaning) {
			meanings = append(meanings, meaning)
		}
	}
	return meanings
}

// graph is the synonym graph of a language, built the first time it is asked for.
func (d *Dictionary) graph(language Language) *synonymGraph {
	d.synonymsOnce.Do(func() {
		d.synonymGraphs = map[Language]*synonymGraph{}
		for _, one := range []Language{Malay, English} {
			graph := &synonymGraph{entriesOf: map[string][]int32{}, meanings: make([][]string, len(d.entries))}
			for index := range d.entries {
				graph.meanings[index] = meaningsOf(d.entries[index].searchText(one))
				for _, meaning := range graph.meanings[index] {
					graph.entriesOf[meaning] = append(graph.entriesOf[meaning], int32(index))
				}
			}
			d.synonymGraphs[one] = graph
		}
	})
	return d.synonymGraphs[language]
}

// Synonyms are the meanings nearest a Malay or English search, nearest first.
func (d *Dictionary) Synonyms(query string, language Language) []Synonym {
	if language == Arabic {
		return nil
	}
	graph := d.graph(language)
	searched := strings.Join(strings.Fields(NormalizeLatin(query)), " ")
	giving := graph.entriesOf[searched]
	if len(giving) == 0 {
		return nil
	}
	// Counted by word, not by entry: the senses of one word (تَأْمِين: keamanan, asuransi, garansi) are one voice.
	together := map[string]map[int64]bool{}
	for _, entry := range giving {
		word := d.MainOf(&d.entries[entry]).ID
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
		nearness := float64(count) / math.Sqrt(float64(d.wordsGiving(graph.entriesOf[searched]))*
			float64(d.wordsGiving(graph.entriesOf[meaning])))
		if nearness >= weakestSynonym {
			found = append(found, Synonym{meaning, math.Round(nearness*100) / 100, count, graph.entriesOf[meaning]})
		}
	}
	slices.SortFunc(found, func(a, b Synonym) int {
		if a.Nearness != b.Nearness {
			return int(math.Copysign(1, b.Nearness-a.Nearness))
		}
		return strings.Compare(a.Text, b.Text)
	})
	return found[:min(len(found), mostSynonyms)]
}

// wordsGiving is how many words, counting the senses of one word once, the entries are.
func (d *Dictionary) wordsGiving(entries []int32) int {
	words := map[int64]bool{}
	for _, entry := range entries {
		words[d.MainOf(&d.entries[entry]).ID] = true
	}
	return len(words)
}

// bySynonyms are the entries that give a synonym of the search, with how near each is, nearest synonym first, leaving
// out those already found.
func (d *Dictionary) bySynonyms(synonyms []Synonym, found map[*Entry]bool) ([]*Entry, map[*Entry]float64) {
	entries, nearness := []*Entry{}, map[*Entry]float64{}
	for _, synonym := range synonyms {
		for _, index := range synonym.entriesOf {
			entry := &d.entries[index]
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
