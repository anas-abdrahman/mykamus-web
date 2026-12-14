package dictionary

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
)

// The first dictionary wrote each sense of a word as an entry of its own (بَأْس: keberanian, kekuatan…). Package senses
// numbers them under the word's main entry, in lexicon.entries; here they are held in memory, so a search shows one card
// for the word with its senses numbered, and each sense's page shows the others.

// Sense is one sense of a word written as several entries.
type Sense struct {
	ID       int64  `json:"id"`
	Position int    `json:"position"`
	Form     string `json:"form,omitempty"`
	Malay    string `json:"malay"`
	English  string `json:"english"`
	Slug     string `json:"slug"`
}

type senseRow struct {
	ID            int64
	MainEntryID   int64
	SensePosition int
}

type copyRow struct {
	ID          int64
	DuplicateOf int64
}

// readSenses reads the senses of the words written as several entries, and the copies hidden in favour of an entry.
func readSenses(ctx context.Context) ([]senseRow, []copyRow, error) {
	senses, err := db.Select[senseRow](ctx, `SELECT id, main_entry_id, sense_position FROM lexicon.entries
WHERE main_entry_id IS NOT NULL AND sense_position IS NOT NULL AND NOT hidden ORDER BY main_entry_id, sense_position`)
	if err != nil {
		return nil, nil, fmt.Errorf("read the senses: %w", err)
	}
	copies, err := db.Select[copyRow](ctx, `SELECT id, duplicate_of FROM lexicon.entries WHERE duplicate_of IS NOT NULL`)
	if err != nil {
		return nil, nil, fmt.Errorf("read the copies: %w", err)
	}
	return senses, copies, nil
}

// withSenses groups the senses under their main entry. A word left with one sense (the others hidden since) is not
// grouped.
func (d *Dictionary) withSenses(rows []senseRow, copies []copyRow) {
	d.mainOf = map[int64]int64{}
	d.sensesOf = map[int64][]*Entry{}
	d.copyOf = map[int64]int64{}
	for _, row := range rows {
		if sense := d.Find(row.ID); sense != nil && d.Find(row.MainEntryID) != nil {
			d.sensesOf[row.MainEntryID] = append(d.sensesOf[row.MainEntryID], sense)
		}
	}
	for main, senses := range d.sensesOf {
		if len(senses) < 2 {
			delete(d.sensesOf, main)
			continue
		}
		for position, sense := range senses {
			d.mainOf[sense.ID] = main
			sense.SenseNumber = position + 1
		}
		d.Find(main).Senses = d.SensesOf(main)
	}
	for _, row := range copies {
		d.copyOf[row.ID] = row.DuplicateOf
	}
}

// SensesOf are the senses of the word an entry is a sense of, in order; nil for a word written as one entry.
func (d *Dictionary) SensesOf(id int64) []Sense {
	main, grouped := d.mainOf[id]
	if !grouped {
		return nil
	}
	senses := make([]Sense, 0, len(d.sensesOf[main]))
	for _, entry := range d.sensesOf[main] {
		senses = append(senses, Sense{entry.ID, entry.SenseNumber, entry.Form, entry.Malay, entry.English, entry.Slug})
	}
	return senses
}

// MainOf is the main entry of the word an entry is a sense of: the entry itself for a word written as one entry.
func (d *Dictionary) MainOf(entry *Entry) *Entry {
	if main, grouped := d.mainOf[entry.ID]; grouped {
		if found := d.Find(main); found != nil {
			return found
		}
	}
	return entry
}

// CopyOf is the entry kept in place of a hidden copy, or nil: an old address of the copy leads there.
func (d *Dictionary) CopyOf(id int64) *Entry {
	if kept, copied := d.copyOf[id]; copied {
		return d.Find(kept)
	}
	return nil
}

// byWord lists each word once, at the place of its first sense found, as its main entry.
func (d *Dictionary) byWord(entries []*Entry) []*Entry {
	listed := make([]*Entry, 0, len(entries))
	seen := map[int64]bool{}
	for _, entry := range entries {
		main := d.MainOf(entry)
		if seen[main.ID] {
			continue
		}
		seen[main.ID] = true
		listed = append(listed, main)
	}
	return listed
}

// phrasesOfWord are the phrases built on any sense of a word, shortest first, each once.
func (d *Dictionary) phrasesOfWord(entry *Entry) []*Entry {
	senses, grouped := d.sensesOf[entry.ID]
	if !grouped {
		return d.phrasesOf[entry.ID]
	}
	phrases := []*Entry{}
	for _, sense := range senses {
		for _, phrase := range d.phrasesOf[sense.ID] {
			if !slices.Contains(phrases, phrase) {
				phrases = append(phrases, phrase)
			}
		}
	}
	slices.SortStableFunc(phrases, func(a, b *Entry) int { return len(a.Arabic) - len(b.Arabic) })
	return phrases
}
