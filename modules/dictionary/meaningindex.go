package dictionary

import (
	"slices"

	"app/modules/linguistics/stem"
)

// A Malay or English search finds the words built on the same root: tulis finds "Menulis", aman finds "Keamanan".
// The roots come from package stem, checked against the words this dictionary's own meanings use; each entry is
// indexed by the roots of its meanings.

// meaningIndex is, for one language, its stemmer and the entries whose meanings use each root.
type meaningIndex struct {
	stemmer *stem.Stemmer
	byRoot  map[string][]int32
}

// buildMeaningIndexes counts the words of the meanings in each language, makes a stemmer from them, and indexes each
// entry by its roots.
func (d *Dictionary) buildMeaningIndexes() {
	d.meanings = map[Language]*meaningIndex{}
	for _, language := range []Language{Malay, English} {
		counts := map[string]int{}
		for index := range d.entries {
			for _, word := range meaningWordsOf(d.entries[index].searchText(language)) {
				counts[word]++
			}
		}
		stemmer := stem.Malay(counts)
		if language == English {
			stemmer = stem.English(counts)
		}
		stemmer.Prepare()
		byRoot := map[string][]int32{}
		for index := range d.entries {
			seen := map[string]bool{}
			for _, word := range meaningWordsOf(d.entries[index].searchText(language)) {
				root := stemmer.Stem(word)
				if !seen[root] {
					seen[root] = true
					byRoot[root] = append(byRoot[root], int32(index))
				}
			}
		}
		d.meanings[language] = &meaningIndex{stemmer, byRoot}
	}
}

// root is a word's root in a language, or the word when the language has no index.
func (d *Dictionary) root(word string, language Language) string {
	if index := d.meanings[language]; index != nil {
		return index.stemmer.Stem(word)
	}
	return word
}

// byRoots are the entries whose meanings use the roots of every word searched.
func (d *Dictionary) byRoots(query string, language Language) []*Entry {
	index := d.meanings[language]
	words := meaningWordsOf(query)
	if index == nil || len(words) == 0 {
		return nil
	}
	var found []int32
	for position, word := range words {
		postings := index.byRoot[index.stemmer.Stem(word)]
		if position == 0 {
			found = slices.Clone(postings)
			continue
		}
		found = slices.DeleteFunc(found, func(entry int32) bool {
			_, has := slices.BinarySearch(postings, entry)
			return !has
		})
	}
	entries := make([]*Entry, len(found))
	for position, entry := range found {
		entries[position] = &d.entries[entry]
	}
	return entries
}
