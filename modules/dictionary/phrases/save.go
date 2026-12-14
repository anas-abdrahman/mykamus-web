package phrases

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

// Saved is what Save wrote.
type Saved struct {
	Words, Phrases, Links int
}

// rowsPerStatement is how many rows one statement writes, to keep each well under the database's limit of parameters.
const rowsPerStatement = 500

// Save writes what the rules find for every entry: its kind, and for a phrase the words it is built on. What a person
// decided stays: a kind a person set, and a link a person made, verified or rejected. The rules' own unchecked links
// are made again, so Save can be run again after the dictionary changes.
func Save(ctx context.Context, entries []Entry) (Saved, error) {
	linker := NewLinker(entries)
	saved := Saved{}
	type kindRow struct {
		id   int64
		kind string
	}
	type linkRow struct {
		phrase, word int64
		position     int
		basis        string
	}
	kinds, links := []kindRow{}, []linkRow{}
	for _, entry := range entries {
		kind := linker.Kind(entry.Headword)
		kinds = append(kinds, kindRow{entry.ID, kind})
		if kind == Word {
			saved.Words++
			continue
		}
		saved.Phrases++
		seen := map[int64]bool{}
		for _, link := range linker.Links(entry) {
			if link.WordID != entry.ID && !seen[link.WordID] {
				seen[link.WordID] = true
				links = append(links, linkRow{entry.ID, link.WordID, link.Position, link.Basis})
			}
		}
	}
	saved.Links = len(links)

	err := db.Transaction(ctx, func(ctx context.Context) error {
		for start := 0; start < len(kinds); start += rowsPerStatement {
			chunk := kinds[start:min(start+rowsPerStatement, len(kinds))]
			values, arguments := make([]string, len(chunk)), []any{}
			for index, row := range chunk {
				values[index] = "(?::bigint, ?::text)"
				arguments = append(arguments, row.id, row.kind)
			}
			if _, err := db.Exec(ctx, `UPDATE lexicon.entries e SET entry_kind = v.kind
FROM (VALUES `+strings.Join(values, ", ")+`) AS v (id, kind)
WHERE e.id = v.id AND e.entry_kind_origin = 'rule' AND e.entry_kind <> v.kind`, arguments...); err != nil {
				return err
			}
		}
		if _, err := db.Exec(ctx, `DELETE FROM lexicon.phrase_words WHERE origin = 'rule' AND review_status = 'unverified'`); err != nil {
			return err
		}
		for start := 0; start < len(links); start += rowsPerStatement {
			chunk := links[start:min(start+rowsPerStatement, len(links))]
			values, arguments := make([]string, len(chunk)), []any{}
			for index, row := range chunk {
				values[index] = "(?::bigint, ?::bigint, ?::smallint, ?::text)"
				arguments = append(arguments, row.phrase, row.word, row.position, row.basis)
			}
			// A link a person kept or rejected is left as it is.
			if _, err := db.Exec(ctx, `INSERT INTO lexicon.phrase_words (phrase_entry_id, word_entry_id, position, basis)
SELECT v.phrase, v.word, v.position, v.basis
FROM (VALUES `+strings.Join(values, ", ")+`) AS v (phrase, word, position, basis)
JOIN lexicon.entries p ON p.id = v.phrase AND p.entry_kind = 'phrase'
ON CONFLICT (phrase_entry_id, word_entry_id) DO NOTHING`, arguments...); err != nil {
				return err
			}
		}
		return nil
	})
	return saved, err
}
