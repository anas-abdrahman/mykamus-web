package phrases

import (
	"context"

	"go.laravel.com/db"
)

// Headword is a visible entry's headword and meanings, as the rules read them.
type Headword struct {
	ID       int64
	Headword string
	Malay    string
	Meaning  string
}

// ReadHeadwords reads the headword of every visible entry, in the order of their ids.
func ReadHeadwords(ctx context.Context) ([]Headword, error) {
	return db.Select[Headword](ctx, `SELECT f.entry_id AS id, f.text AS headword,
	coalesce((SELECT t.text FROM translation.translations t
		WHERE t.entry_id = f.entry_id AND t.language_code = 'ms' ORDER BY t.position LIMIT 1), '') AS malay,
	coalesce((SELECT string_agg(t.text, '; ' ORDER BY t.language_code, t.position) FROM translation.translations t
		WHERE t.entry_id = f.entry_id), '') AS meaning
FROM lexicon.forms f
JOIN lexicon.entries e ON e.id = f.entry_id AND NOT e.hidden
WHERE f.kind = 'headword'
ORDER BY f.entry_id`)
}

// Entries are the headwords as the rules take them.
func Entries(headwords []Headword) []Entry {
	entries := make([]Entry, len(headwords))
	for index, headword := range headwords {
		entries[index] = Entry{ID: headword.ID, Headword: headword.Headword, Meaning: headword.Meaning}
	}
	return entries
}

// SaveAll reads the dictionary and saves what the rules find in it.
func SaveAll(ctx context.Context) (Saved, error) {
	headwords, err := ReadHeadwords(ctx)
	if err != nil {
		return Saved{}, err
	}
	return Save(ctx, Entries(headwords))
}
