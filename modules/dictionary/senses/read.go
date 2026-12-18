package senses

import (
	"context"

	"go.laravel.com/db"
)

// Row is an entry as the rules read it: every visible entry, and the copies the rules hid before.
type Row struct {
	ID         int64
	Headword   string
	EntryKind  string
	Malay      string
	English    string
	Revisions  int
	Referenced bool
	Decided    bool
}

// ReadRows reads the entries the rules group, in the order of their ids.
func ReadRows(ctx context.Context) ([]Row, error) {
	return db.Select[Row](ctx, `SELECT e.id, f.text AS headword, e.entry_kind,
	coalesce((SELECT string_agg(t.text, '; ' ORDER BY t.position) FROM translation.translations t
		WHERE t.entry_id = e.id AND t.language_code = 'ms'), '') AS malay,
	coalesce((SELECT string_agg(t.text, '; ' ORDER BY t.position) FROM translation.translations t
		WHERE t.entry_id = e.id AND t.language_code = 'en'), '') AS english,
	(SELECT count(*) FROM knowledge.revisions r WHERE r.entry_id = e.id) AS revisions,
	EXISTS (SELECT 1 FROM learning.deck_entries x WHERE x.entry_id = e.id)
		OR EXISTS (SELECT 1 FROM progress.study_records x WHERE x.entry_id = e.id)
		OR EXISTS (SELECT 1 FROM community.corrections x WHERE x.entry_id = e.id)
		OR EXISTS (SELECT 1 FROM community.locked_entries x WHERE x.entry_id = e.id)
		OR EXISTS (SELECT 1 FROM lexicon.phrase_words x WHERE x.origin = 'person'
			AND (x.word_entry_id = e.id OR x.phrase_entry_id = e.id)) AS referenced,
	e.grouping_origin = 'person' AS decided
FROM lexicon.entries e
JOIN lexicon.forms f ON f.entry_id = e.id AND f.kind = 'headword'
WHERE NOT e.hidden OR e.duplicate_of IS NOT NULL AND e.grouping_origin = 'rule'
ORDER BY e.id`)
}

// Entries are the rows as the rules take them, with the entries whose group a person decided.
func Entries(rows []Row) (entries []Entry, decided map[int64]bool) {
	entries = make([]Entry, len(rows))
	decided = map[int64]bool{}
	for index, row := range rows {
		entries[index] = Entry{ID: row.ID, Headword: row.Headword, Phrase: row.EntryKind == "phrase",
			Malay: row.Malay, English: row.English, Revisions: row.Revisions, Referenced: row.Referenced}
		decided[row.ID] = row.Decided
	}
	return entries, decided
}

// SaveAll reads the dictionary and saves the groups the rules find in it.
func SaveAll(ctx context.Context) (Saved, error) {
	rows, err := ReadRows(ctx)
	if err != nil {
		return Saved{}, err
	}
	entries, decided := Entries(rows)
	return Save(ctx, Groups(entries), decided)
}
