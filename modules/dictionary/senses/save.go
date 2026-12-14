package senses

import (
	"context"
	"strings"

	"go.laravel.com/db"
)

// Saved is what Save wrote.
type Saved struct {
	Groups, Senses, Copies int
}

// rowsPerStatement keeps each statement well under the database's limit of parameters.
const rowsPerStatement = 500

// Save writes the groups: each sense's main entry and number, and each copy hidden, pointing at the entry kept. What the
// rules wrote before is undone first, so Save can run again after the dictionary changes; a group in which a person
// decided anything is left as it is.
func Save(ctx context.Context, groups []Group, decided map[int64]bool) (Saved, error) {
	saved := Saved{}
	type senseRow struct {
		id, main int64
		position int
	}
	type copyRow struct{ id, keeper int64 }
	senseRows, copyRows := []senseRow{}, []copyRow{}
	for _, group := range groups {
		if touchesDecided(group, decided) {
			continue
		}
		saved.Groups++
		for index, id := range group.Senses {
			senseRows = append(senseRows, senseRow{id, group.Main, index + 1})
		}
		for id, keeper := range group.Copies {
			copyRows = append(copyRows, copyRow{id, keeper})
		}
	}
	saved.Senses, saved.Copies = len(senseRows), len(copyRows)

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `UPDATE lexicon.entries SET hidden = false, duplicate_of = NULL
WHERE duplicate_of IS NOT NULL AND grouping_origin = 'rule'`); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `UPDATE lexicon.entries SET main_entry_id = NULL, sense_position = NULL
WHERE main_entry_id IS NOT NULL AND grouping_origin = 'rule'`); err != nil {
			return err
		}
		for start := 0; start < len(senseRows); start += rowsPerStatement {
			chunk := senseRows[start:min(start+rowsPerStatement, len(senseRows))]
			values, arguments := make([]string, len(chunk)), []any{}
			for index, row := range chunk {
				values[index] = "(?::bigint, ?::bigint, ?::smallint)"
				arguments = append(arguments, row.id, row.main, row.position)
			}
			if _, err := db.Exec(ctx, `UPDATE lexicon.entries e SET main_entry_id = v.main, sense_position = v.position
FROM (VALUES `+strings.Join(values, ", ")+`) AS v (id, main, position)
WHERE e.id = v.id AND e.grouping_origin = 'rule'`, arguments...); err != nil {
				return err
			}
		}
		for start := 0; start < len(copyRows); start += rowsPerStatement {
			chunk := copyRows[start:min(start+rowsPerStatement, len(copyRows))]
			values, arguments := make([]string, len(chunk)), []any{}
			for index, row := range chunk {
				values[index] = "(?::bigint, ?::bigint)"
				arguments = append(arguments, row.id, row.keeper)
			}
			if _, err := db.Exec(ctx, `UPDATE lexicon.entries e SET hidden = true, duplicate_of = v.keeper
FROM (VALUES `+strings.Join(values, ", ")+`) AS v (id, keeper)
WHERE e.id = v.id AND e.grouping_origin = 'rule' AND NOT e.hidden`, arguments...); err != nil {
				return err
			}
		}
		return nil
	})
	return saved, err
}

// touchesDecided says whether a person decided anything about an entry of the group.
func touchesDecided(group Group, decided map[int64]bool) bool {
	for _, id := range group.Senses {
		if decided[id] {
			return true
		}
	}
	for id := range group.Copies {
		if decided[id] {
			return true
		}
	}
	return false
}
