package models

import "time"

// Entry is one word of the dictionary. Its spellings and meanings are rows of their own, see Term. Ids are those of
// the first dictionary, so bookmarks in the apps keep pointing at their words.
type Entry struct {
	ID int64 `json:"id"`
	// ArabicSearch is the spelling without diacritics that came with the first dictionary, used to find a word.
	ArabicSearch string `json:"arabic_search"`
	// WordType, Root and Plural stay empty until a person fills them in.
	WordType  string    `json:"word_type"`
	Root      string    `json:"root"`
	Plural    string    `json:"plural"`
	Hidden    bool      `json:"hidden"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TermKind is what a term is to its entry.
type TermKind string

// The kinds of term.
const (
	Headword TermKind = "headword"
	Related  TermKind = "related"
	Meaning  TermKind = "meaning"
)

// Term is one word or phrase of an entry, in one language.
type Term struct {
	ID       int64    `json:"id"`
	EntryID  int64    `json:"entry_id"`
	Language string   `json:"language"`
	Kind     TermKind `json:"kind"`
	// Sense groups meanings that say the same thing; Position is the order within the entry and language.
	Sense    int    `json:"sense"`
	Position int    `json:"position"`
	Text     string `json:"text"`
}

// Example is a sentence that shows how a word is used.
type Example struct {
	Arabic  string `json:"arabic"`
	Malay   string `json:"malay"`
	English string `json:"english"`
}

// EntryExample is one example of an entry.
type EntryExample struct {
	ID       int64  `json:"id"`
	EntryID  int64  `json:"entry_id"`
	Arabic   string `json:"arabic"`
	Malay    string `json:"malay"`
	English  string `json:"english"`
	Position int    `json:"position"`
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
