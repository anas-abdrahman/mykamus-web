package dictionary

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// insertBatch keeps each insert well under PostgreSQL's limit of bound values.
const insertBatch = 5000

// Read returns one entry with its terms and examples, including a hidden one.
func Read(ctx context.Context, id int64) (Record, error) {
	entry, err := model.Find[models.Entry](ctx, id)
	if err != nil {
		return Record{}, err
	}
	terms, err := model.Query[models.Term]().WhereEq("entry_id", id).OrderBy("position").Get(ctx)
	if err != nil {
		return Record{}, fmt.Errorf("read the terms of entry %d: %w", id, err)
	}
	examples, err := model.Query[models.EntryExample]().WhereEq("entry_id", id).OrderBy("position").Get(ctx)
	if err != nil {
		return Record{}, fmt.Errorf("read the examples of entry %d: %w", id, err)
	}
	return Record{Entry: entry, Terms: terms, Examples: examples}, nil
}

// ReadAll returns every visible entry, ordered by id.
func ReadAll(ctx context.Context) ([]Record, error) {
	entries, err := model.Query[models.Entry]().WhereEq("hidden", false).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the entries: %w", err)
	}
	terms, err := model.Query[models.Term]().OrderBy("entry_id").OrderBy("language").OrderBy("position").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the terms: %w", err)
	}
	examples, err := model.Query[models.EntryExample]().OrderBy("entry_id").OrderBy("position").Get(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the examples: %w", err)
	}

	// All three lists are ordered by entry, so one walk through each puts them together.
	records := make([]Record, len(entries))
	term, example := 0, 0
	for i, entry := range entries {
		records[i].Entry = entry
		records[i].Terms, term = run(terms, term, entry.ID, func(t models.Term) int64 { return t.EntryID })
		records[i].Examples, example = run(examples, example, entry.ID, func(e models.EntryExample) int64 { return e.EntryID })
	}
	return records, nil
}

// run returns the rows of one entry from a list ordered by entry, looking from the given position on, and where to
// look next.
func run[T any](rows []T, from int, id int64, entryOf func(T) int64) ([]T, int) {
	for from < len(rows) && entryOf(rows[from]) < id {
		from++
	}
	end := from
	for end < len(rows) && entryOf(rows[end]) == id {
		end++
	}
	return rows[from:end], end
}

// Write replaces the terms and examples of an entry. Call it inside a transaction.
func Write(ctx context.Context, entryID int64, content models.Content) error {
	if _, err := model.Query[models.Term]().WhereEq("entry_id", entryID).Delete(ctx); err != nil {
		return fmt.Errorf("clear the terms of entry %d: %w", entryID, err)
	}
	if _, err := model.Query[models.EntryExample]().WhereEq("entry_id", entryID).Delete(ctx); err != nil {
		return fmt.Errorf("clear the examples of entry %d: %w", entryID, err)
	}

	var examples []db.Values
	for position, example := range content.Examples {
		examples = append(examples, db.Values{
			"entry_id": entryID, "position": position,
			"arabic": example.Arabic, "malay": example.Malay, "english": example.English,
		})
	}
	if err := insert(ctx, "entry_examples", examples); err != nil {
		return err
	}
	return insert(ctx, "terms", termRows(Terms(entryID, content)))
}

func termRows(terms []models.Term) []db.Values {
	rows := make([]db.Values, len(terms))
	for i, term := range terms {
		rows[i] = db.Values{
			"entry_id": term.EntryID, "language": term.Language, "kind": string(term.Kind),
			"sense": term.Sense, "position": term.Position, "text": term.Text,
		}
	}
	return rows
}

func insert(ctx context.Context, table string, rows []db.Values) error {
	for batch := range slices.Chunk(rows, insertBatch) {
		if err := db.Table(table).Insert(ctx, batch...); err != nil {
			return fmt.Errorf("write %s: %w", table, err)
		}
	}
	return nil
}
