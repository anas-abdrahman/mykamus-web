package dictionary

import (
	"slices"

	"app/modules/linguistics/stem"
)

// A Malay or English search finds the words built on the same root: tulis finds "Menulis", aman finds "Keamanan".
// The roots come from package stem, checked against the words this dictionary's own meanings use; each entry is
// indexed by the roots of its meanings.

// meaningIndex is, for one language, its stemmer, the entries whose meanings use each root, and those that use each
// word as it is.
type meaningIndex struct {
	stemmer *stem.Stemmer
	byRoot  map[string][]int32
	byWord  map[string][]int32
}

// buildMeaningIndexes counts the words of the meanings in each language, makes a stemmer from them, and indexes each
// entry by its roots.
func (lexicon *Dictionary) buildMeaningIndexes() {
	lexicon.meanings = map[Language]*meaningIndex{}
	for _, language := range translatedLanguages {
		counts := map[string]int{}
		for index := range lexicon.entries {
			for _, word := range meaningWordsOf(lexicon.entries[index].searchText(language)) {
				counts[word]++
			}
		}
		stemmer := stemmerFor(language, counts)
		stemmer.Prepare()
		byRoot, byWord := map[string][]int32{}, map[string][]int32{}
		for index := range lexicon.entries {
			seenRoots, seenWords := map[string]bool{}, map[string]bool{}
			for _, word := range meaningWordsOf(lexicon.entries[index].searchText(language)) {
				if root := stemmer.Stem(word); !seenRoots[root] {
					seenRoots[root] = true
					byRoot[root] = append(byRoot[root], int32(index))
				}
				if !seenWords[word] {
					seenWords[word] = true
					byWord[word] = append(byWord[word], int32(index))
				}
			}
		}
		lexicon.meanings[language] = &meaningIndex{stemmer, byRoot, byWord}
	}
}

// stemmerFor is the stemmer of a language, made from how often its words are used.
func stemmerFor(language Language, counts map[string]int) *stem.Stemmer {
	if language == English {
		return stem.English(counts)
	}
	return stem.Malay(counts)
}

// Root is the root of a Malay or English word as this dictionary's meanings show it (keamanan is aman), or the word
// itself when no root is found.
func (lexicon *Dictionary) Root(word string, language Language) string {
	return lexicon.root(word, language)
}

// root is a word's root in a language, or the word when the language has no index.
func (lexicon *Dictionary) root(word string, language Language) string {
	if index := lexicon.meanings[language]; index != nil {
		return index.stemmer.Stem(word)
	}
	return word
}

// rootOf says whether one word is the root of the other: tulis of menulis, sakit of kesakitan. Two words built on one
// root with different affixes (kesakitan, penyakit) are not counted alike: the affixes change the meaning.
func (lexicon *Dictionary) rootOf(word, other string, language Language) bool {
	return lexicon.root(word, language) == other || lexicon.root(other, language) == word
}

// byRoots are the entries whose meanings use, for every word searched, its root or, when the word searched is a root,
// a word built on it: kesakitan finds "Sakit", tulis finds "Menulis".
func (lexicon *Dictionary) byRoots(query string, language Language) []*Entry {
	index := lexicon.meanings[language]
	words := meaningWordsOf(query)
	if index == nil || len(words) == 0 {
		return nil
	}
	var found []int32
	for position, word := range words {
		root := index.stemmer.Stem(word)
		postings := index.byWord[root]
		if root == word {
			postings = index.byRoot[root]
		}
		if position == 0 {
			found = slices.Clone(postings)
			continue
		}
		found = slices.DeleteFunc(found, func(entry int32) bool {
			_, contained := slices.BinarySearch(postings, entry)
			return !contained
		})
	}
	entries := make([]*Entry, len(found))
	for position, entry := range found {
		entries[position] = &lexicon.entries[entry]
	}
	return entries
}
