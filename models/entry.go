// Package models holds the application's models.
package models

// Entry is one headword article of the dictionary. Its spellings and meanings are rows of their own, see Term. Ids
// are those of the first dictionary, so bookmarks in the apps keep pointing at their words.
type Entry struct {
	ID int64
	// Spelling is the Arabic without diacritics that came with the first dictionary, used to find a word.
	Spelling string
	// WordType and Root stay empty until a person fills them in.
	WordType string
	Root     string
	Hidden   bool
}

// TermKind is what a term is to its entry.
type TermKind string

// The kinds of term.
const (
	Headword TermKind = "headword"
	Related  TermKind = "related"
	Plural   TermKind = "plural"
	Spelling TermKind = "spelling"
	Meaning  TermKind = "meaning"
)

// Term is one word or phrase of an entry, in one language.
type Term struct {
	EntryID  int64
	Language string
	Kind     TermKind
	// Sense groups meanings that say the same thing; Position is the order within the entry, language and kind.
	Sense    int
	Position int
	Text     string
}

// Example is a sentence that shows how a word is used.
type Example struct {
	Arabic  string `json:"arabic"`
	Malay   string `json:"malay"`
	English string `json:"english"`
}

// Content is an entry as a person reads and writes it: what a correction holds.
type Content struct {
	Arabic string `json:"arabic"`
	// Form holds the related forms, separated by "،".
	Form string `json:"form"`
	// Malay and English hold meanings, separated by ",", and by ";" between senses.
	Malay    string    `json:"malay"`
	English  string    `json:"english"`
	WordType string    `json:"word_type"`
	Root     string    `json:"root"`
	Plural   string    `json:"plural"`
	Examples []Example `json:"examples"`
	Hidden   bool      `json:"hidden"`
}
