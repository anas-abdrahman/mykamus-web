// Package morphology is the morphology engine of English: its inflections (the forms of verbs, plurals, comparison),
// its irregular words and the suffixes that make words of words. It writes every form of a word by the rules of
// spelling (Conjugate, Plural, Compare, Derive) and reads a word back to the word it is built on (Engine), explaining
// each rule in Malay. British spelling is the standard. The suffixes the search strips are its Rules, which package
// stem applies, checked against the words the dictionary's meanings use.
package morphology

import (
	"app/models"
	"app/modules/linguistics/stem"
)

// Rules are the suffixes of English, with what each replaces at the end of the root (studies is study). English takes
// one suffix off at most: meanings is meaning, not mean.
var Rules = stem.Rules{
	Language: models.LanguageEnglish,
	Suffixes: [][]stem.Suffix{{
		{Text: "ies", Restores: "y"}, {Text: "es"}, {Text: "s"}, {Text: "ing"}, {Text: "ing", Restores: "e"},
		{Text: "ed"}, {Text: "ed", Restores: "e"}, {Text: "ly"}, {Text: "ness"}, {Text: "ment"},
	}},
	OneStep: true,
}

// NewStemmer is an English stemmer, from how often each word is used in the dictionary's meanings.
func NewStemmer(counts map[string]int) *stem.Stemmer { return stem.New(Rules, counts) }
