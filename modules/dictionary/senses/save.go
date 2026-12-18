package senses

import (
	"context"
	"slices"

	"go.laravel.com/db"

	"app/models"
	"app/modules/dictionary"
)

// Saved is what Save wrote.
type Saved struct {
	Groups, Senses, Copies int
}

// Save writes the groups: each sense's main entry and number, and each copy hidden, pointing at the entry kept. What the
// rules wrote before is undone first, so Save can run again after the dictionary changes; a group in which a person
// decided anything is left as it is.
func Save(ctx context.Context, groups []Group, decided map[int64]bool) (Saved, error) {
	saved := Saved{}
	senseRows := []db.Values{}
	copiesOf := map[int64][]int64{}
	for _, group := range groups {
		if touchesDecided(group, decided) {
			continue
		}
		saved.Groups++
		for index, id := range group.Senses {
			senseRows = append(senseRows, db.Values{"id": id, "main_entry_id": group.Main, "sense_position": index + 1})
		}
		for id, keeper := range group.Copies {
			copiesOf[keeper] = append(copiesOf[keeper], id)
			saved.Copies++
		}
	}
	saved.Senses = len(senseRows)

	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := undoRules(ctx); err != nil {
			return err
		}
		// A statement cannot give many entries different numbers by updating them, so the numbers are written as rows
		// of entries that exist already: each insert turns into an update of the two columns. A group a person
		// decided never gets here.
		for chunk := range slices.Chunk(senseRows, dictionary.RowsPerStatement) {
			_, err := dictionary.Entries().Upsert(ctx, chunk, []string{"id"}, []string{"main_entry_id", "sense_position"})
			if err != nil {
				return err
			}
		}
		for keeper, copies := range copiesOf {
			for chunk := range slices.Chunk(copies, dictionary.RowsPerStatement) {
				_, err := dictionary.VisibleEntries().
					WhereIn("id", chunk).
					WhereEq("grouping_origin", models.OriginRule).
					Update(ctx, db.Values{"hidden": true, "duplicate_of": keeper})
				if err != nil {
					return err
				}
			}
		}
		return nil
	})
	return saved, err
}

// undoRules takes back what the rules wrote: the copies they hid and the senses they numbered.
func undoRules(ctx context.Context) error {
	_, err := dictionary.Entries().
		WhereNotNull("duplicate_of").WhereEq("grouping_origin", models.OriginRule).
		Update(ctx, db.Values{"hidden": false, "duplicate_of": nil})
	if err != nil {
		return err
	}
	_, err = dictionary.Entries().
		WhereNotNull("main_entry_id").WhereEq("grouping_origin", models.OriginRule).
		Update(ctx, db.Values{"main_entry_id": nil, "sense_position": nil})
	return err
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
