package dictionary

import (
	"strconv"
	"strings"
)

// Entry is one word as visitors and apps get it.
type Entry struct {
	ID      int64  `json:"id"`
	Arabic  string `json:"arabic"`
	Form    string `json:"form"`
	Malay   string `json:"malay"`
	English string `json:"english"`
	Slug    string `json:"slug"`
	// Phrase says the entry is a phrase built on words of the dictionary, not a word.
	Phrase bool `json:"phrase,omitempty"`
	// Senses are, on the main entry of a word written as several entries, all its senses in order; SenseNumber is the
	// entry's own number among them.
	Senses      []Sense `json:"senses,omitempty"`
	SenseNumber int     `json:"sense,omitempty"`

	record                                   Record
	searchArabic, searchMalay, searchEnglish string
	// searchHeadword and searchForms are the headword, and the spelling with the other forms, as an Arabic search
	// compares them (arabicText).
	searchHeadword, searchForms string
}

// Text is the entry's words in one language.
func (entry *Entry) Text(language Language) string {
	switch language {
	case Arabic:
		return entry.Arabic
	case Malay:
		return entry.Malay
	}
	return entry.English
}

// Title is the Arabic word with its related form.
func (entry *Entry) Title() string {
	if entry.Form == "" {
		return entry.Arabic
	}
	return entry.Arabic + " : " + entry.Form
}

// searchText is the entry's words in one language as a search compares them.
func (entry *Entry) searchText(language Language) string {
	switch language {
	case Arabic:
		return entry.searchArabic
	case Malay:
		return entry.searchMalay
	}
	return entry.searchEnglish
}

// longestSlugText is the most characters the readable part of an address keeps.
const longestSlugText = 60

// slug is the readable part of a word's address, such as "41204-buku".
func slug(id int64, malay, english string) string {
	source := malay
	if strings.TrimSpace(source) == "" {
		source = english
	}

	words := strings.Join(strings.FieldsFunc(strings.ToLower(firstMeaning(source)), func(character rune) bool {
		return !isLatinLetterOrDigit(character)
	}), "-")
	// The cut may fall just after the dash that joined two words.
	words = strings.TrimRight(words[:min(len(words), longestSlugText)], "-")

	number := strconv.FormatInt(id, 10)
	if words == "" {
		return number
	}
	return number + "-" + words
}
