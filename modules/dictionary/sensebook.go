package dictionary

import (
	"context"
	"fmt"
	"slices"
	"strings"
)

// Sense is one sense of a word written as several entries. The first dictionary wrote each sense as an entry of its own
// (بَأْس: keberanian, kekuatan…). Package senses numbers them under the word's main entry, in the entries table; here
// they are held in memory, so a search shows one card for the word with its senses numbered, and each sense's page shows
// the others.
type Sense struct {
	ID       int64  `json:"id"`
	Position int    `json:"position"`
	Form     string `json:"form,omitempty"`
	Malay    string `json:"malay"`
	English  string `json:"english"`
	Slug     string `json:"slug"`
}

// senseRow is an entry that is a sense of a word, and the main entry of the word.
type senseRow struct {
	ID            int64
	MainEntryID   int64
	SensePosition int
}

// copyRow is an entry hidden in favour of another with the same Arabic and meanings.
type copyRow struct {
	ID          int64
	DuplicateOf int64
}

// readSenses reads the senses of the words written as several entries, and the copies hidden in favour of an entry.
func readSenses(ctx context.Context) ([]senseRow, []copyRow, error) {
	senses, err := VisibleEntries().Select("id", "main_entry_id", "sense_position").
		WhereNotNull("main_entry_id").WhereNotNull("sense_position").
		OrderBy("main_entry_id").OrderBy("sense_position").Get[senseRow](ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("read the senses: %w", err)
	}
	copies, err := Entries().Select("id", "duplicate_of").WhereNotNull("duplicate_of").Get[copyRow](ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("read the copies: %w", err)
	}
	return senses, copies, nil
}

// withSenses groups the senses under their main entry. A word left with one sense (the others hidden since) is not
// grouped.
func (lexicon *Dictionary) withSenses(rows []senseRow, copies []copyRow) {
	lexicon.mainOf = map[int64]int64{}
	lexicon.sensesOf = map[int64][]*Entry{}
	lexicon.copyOf = map[int64]int64{}
	for _, row := range rows {
		if sense := lexicon.Find(row.ID); sense != nil && lexicon.Find(row.MainEntryID) != nil {
			lexicon.sensesOf[row.MainEntryID] = append(lexicon.sensesOf[row.MainEntryID], sense)
		}
	}
	for main, senses := range lexicon.sensesOf {
		if len(senses) < 2 {
			delete(lexicon.sensesOf, main)
			continue
		}
		for position, sense := range senses {
			lexicon.mainOf[sense.ID] = main
			sense.SenseNumber = position + 1
		}
		lexicon.Find(main).Senses = lexicon.SensesOf(main)
	}
	for _, row := range copies {
		lexicon.copyOf[row.ID] = row.DuplicateOf
	}
}

// SensesOf are the senses of the word an entry is a sense of, in order; nil for a word written as one entry.
func (lexicon *Dictionary) SensesOf(id int64) []Sense {
	main, grouped := lexicon.mainOf[id]
	if !grouped {
		return nil
	}
	senses := make([]Sense, 0, len(lexicon.sensesOf[main]))
	for _, entry := range lexicon.sensesOf[main] {
		senses = append(senses, Sense{entry.ID, entry.SenseNumber, entry.Form, entry.Malay, entry.English, entry.Slug})
	}
	return senses
}

// MainOf is the main entry of the word an entry is a sense of: the entry itself for a word written as one entry.
func (lexicon *Dictionary) MainOf(entry *Entry) *Entry {
	if main, grouped := lexicon.mainOf[entry.ID]; grouped {
		if found := lexicon.Find(main); found != nil {
			return found
		}
	}
	return entry
}

// CopyOf is the entry kept in place of a hidden copy, or nil: an old address of the copy leads there.
func (lexicon *Dictionary) CopyOf(id int64) *Entry {
	if kept, copied := lexicon.copyOf[id]; copied {
		return lexicon.Find(kept)
	}
	return nil
}

// byWord lists each word once, at the place of its first sense found, as its main entry.
func (lexicon *Dictionary) byWord(entries []*Entry) []*Entry {
	listed := make([]*Entry, 0, len(entries))
	seen := map[int64]bool{}
	for _, entry := range entries {
		main := lexicon.MainOf(entry)
		if seen[main.ID] {
			continue
		}
		seen[main.ID] = true
		listed = append(listed, main)
	}
	return listed
}

// phrasesOfWord are the phrases built on any sense of a word, shortest first, each once.
func (lexicon *Dictionary) phrasesOfWord(entry *Entry) []*Entry {
	senses, grouped := lexicon.sensesOf[entry.ID]
	if !grouped {
		return lexicon.phrasesOf[entry.ID]
	}
	phrases := []*Entry{}
	for _, sense := range senses {
		for _, phrase := range lexicon.phrasesOf[sense.ID] {
			if !slices.Contains(phrases, phrase) {
				phrases = append(phrases, phrase)
			}
		}
	}
	shortestFirst(phrases)
	return phrases
}

// senseIn is an entry's place among the senses of its word, from 1, as a search in a language weighs it. A word whose
// first sense has no meaning in that language may give it again further on: قَدِيْم is first "Yang Tua, Kuno, Antik",
// in Malay only, and its second sense, "Yang Lama, Yang Antik", is the one in English, "Old, Ancient". A later sense
// that shares a meaning in the other language with the first sense is the first sense for that language.
func (lexicon *Dictionary) senseIn(entry *Entry, language Language) int {
	position := max(entry.SenseNumber, 1)
	senses := lexicon.sensesOf[lexicon.MainOf(entry).ID]
	if position == 1 || len(senses) == 0 || language == Arabic || senses[0].searchText(language) != "" {
		return position
	}
	other := otherTranslation(language)
	firstSenseMeanings := meaningsSaid(senses[0].searchText(other))
	for meaning := range meaningsSaid(entry.searchText(other)) {
		if firstSenseMeanings[meaning] {
			return 1
		}
	}
	return position
}

// meaningsSaid are the meanings of a text, each as its words that count: "Yang Antik" is antik.
func meaningsSaid(text string) map[string]bool {
	said := map[string]bool{}
	for _, meaning := range meaningsOf(text) {
		if words := meaningWordsOf(meaning); len(words) > 0 {
			said[strings.Join(words, " ")] = true
		}
	}
	return said
}
