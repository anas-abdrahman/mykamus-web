package dictionary

import (
	"regexp"
	"slices"
	"strings"

	"app/modules/linguistics/engine"
	englishmorphology "app/modules/linguistics/english/morphology"
	englishspelling "app/modules/linguistics/english/spelling"
	englishsyntax "app/modules/linguistics/english/syntax"
	malaymorphology "app/modules/linguistics/malay/morphology"
	malayspelling "app/modules/linguistics/malay/spelling"
	malaysyntax "app/modules/linguistics/malay/syntax"
	"app/modules/linguistics/stem"
)

// A Malay or English search finds the words built on the same root: tulis finds "Menulis", aman finds "Keamanan".
// The roots come from the Malay and English morphology engines, checked against the words this dictionary's own
// meanings use; each entry is indexed by the roots of its meanings.

// meaningIndex is, for one language, its stemmer, the root of each word its meanings use, how to find the root of
// another word, the entries whose meanings use each root, and those that use each word as it is; for English, the
// verbs its meanings give (to write).
type meaningIndex struct {
	stemmer *stem.Stemmer
	verbs   map[string]bool
	roots   map[string]string
	rootOf  func(word string) string
	byRoot  map[string][]int32
	byWord  map[string][]int32
}

// root is the root of a word: the one found once for a word of the meanings, worked out for another.
func (index *meaningIndex) root(word string) string {
	if root, found := index.roots[word]; found {
		return root
	}
	return index.rootOf(word)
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
		index := &meaningIndex{stemmer: stemmer, rootOf: rooterFor(language, stemmer), roots: map[string]string{},
			byRoot: map[string][]int32{}, byWord: map[string][]int32{}}
		for word := range counts {
			index.roots[word] = index.rootOf(word)
		}
		for position := range lexicon.entries {
			seenRoots, seenWords := map[string]bool{}, map[string]bool{}
			for _, word := range meaningWordsOf(lexicon.entries[position].searchText(language)) {
				if root := index.root(word); !seenRoots[root] {
					seenRoots[root] = true
					index.byRoot[root] = append(index.byRoot[root], int32(position))
				}
				if !seenWords[word] {
					seenWords[word] = true
					index.byWord[word] = append(index.byWord[word], int32(position))
				}
			}
		}
		if language == English {
			index.verbs = lexicon.englishVerbs()
		}
		lexicon.meanings[language] = index
	}
}

// infinitive finds a verb as an English meaning gives it: "To Write", "Ink; to blot".
var infinitive = regexp.MustCompile(`(?i)(?:^|[,;(/]\s*)to\s+([a-z]+)`)

// englishVerbs are the verbs the English meanings give, in lower case.
func (lexicon *Dictionary) englishVerbs() map[string]bool {
	verbs := map[string]bool{}
	for position := range lexicon.entries {
		for _, found := range infinitive.FindAllStringSubmatch(lexicon.entries[position].English, -1) {
			verbs[strings.ToLower(found[1])] = true
		}
	}
	return verbs
}

// stemmerFor is the stemmer of a language, made from how often its words are used.
func stemmerFor(language Language, counts map[string]int) *stem.Stemmer {
	if language == English {
		return englishmorphology.NewStemmer(counts)
	}
	return malaymorphology.NewStemmer(counts)
}

// rooterFor finds the root of a word in a language: by the English morphology engine, which knows the irregular
// words and the rules of spelling (ran is run, stopped is stop), or by the Malay stemmer.
func rooterFor(language Language, stemmer *stem.Stemmer) func(word string) string {
	if language == English {
		return englishmorphology.NewEngine(stemmer).Root
	}
	return stemmer.Stem
}

// Root is the root of a Malay or English word as this dictionary's meanings show it (keamanan is aman), or the word
// itself when no root is found.
func (lexicon *Dictionary) Root(word string, language Language) string {
	return lexicon.root(word, language)
}

// Morphology is the morphology engine of Malay or English, which reads roots as this dictionary's meanings show
// them, with the affixes (Malay) or the forms (English) that write each word from its root; nil for a language
// without one.
func (lexicon *Dictionary) Morphology(language Language) engine.Engine {
	index := lexicon.meanings[language]
	switch {
	case index == nil:
		return nil
	case language == Malay:
		return malaymorphology.NewEngine(index.stemmer)
	}
	return englishmorphology.NewEngine(index.stemmer)
}

// Spelling is the spelling engine of Malay or English, which knows the words this dictionary's meanings use; nil for
// a language without one.
func (lexicon *Dictionary) Spelling(language Language) engine.Engine {
	index := lexicon.meanings[language]
	switch {
	case index == nil:
		return nil
	case language == Malay:
		return malayspelling.NewEngine(index.stemmer)
	}
	return englishspelling.NewEngine(index.stemmer)
}

// Syntax is the syntax engine of Malay or English, which knows the words (and, for English, the verbs) this
// dictionary's meanings use; nil for a language without one.
func (lexicon *Dictionary) Syntax(language Language) engine.Engine {
	index := lexicon.meanings[language]
	switch {
	case index == nil:
		return nil
	case language == Malay:
		return malaysyntax.NewEngine(index.stemmer)
	}
	return englishsyntax.NewEngine(index.stemmer, index.verbs)
}

// root is a word's root in a language, or the word when the language has no index.
func (lexicon *Dictionary) root(word string, language Language) string {
	if index := lexicon.meanings[language]; index != nil {
		return index.root(word)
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
		root := index.root(word)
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
