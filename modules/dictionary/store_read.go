package dictionary

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
)

// entryRow is an entry as it is read, with the letters of its root when it has one.
type entryRow struct {
	ID               int64
	PartOfSpeechCode *string
	Hidden           bool
	Root             *string
}

// formRow is one Arabic form of an entry.
type formRow struct {
	EntryID  int64
	Kind     string
	Position int
	Text     string
}

// translationRow is one meaning of an entry.
type translationRow struct {
	EntryID      int64
	LanguageCode string
	SenseGroup   int
	Position     int
	Text         string
}

// exampleTextRow is one language of an example; an example's languages come one to a row.
type exampleTextRow struct {
	EntryID      int64
	ID           int64
	LanguageCode string
	Text         string
}

// Read returns one entry with everything that belongs to it, including a hidden one.
func Read(ctx context.Context, id int64) (Record, error) {
	entry, err := Entries().Select("id", "part_of_speech_code", "hidden").WhereEq("id", id).First[entryRow](ctx)
	if err != nil {
		return Record{}, err
	}
	record := Record{Entry: models.Entry{ID: entry.ID, WordType: TextOrEmpty(entry.PartOfSpeechCode), Hidden: entry.Hidden}}

	formRows, err := forms().WhereEq("entry_id", id).OrderBy("position").Get[formRow](ctx)
	if err != nil {
		return Record{}, fmt.Errorf("read the forms of entry %d: %w", id, err)
	}
	for _, form := range formRows {
		record.addForm(form)
	}
	translationRows, err := translations().WhereEq("entry_id", id).OrderBy("language_code").OrderBy("position").
		Get[translationRow](ctx)
	if err != nil {
		return Record{}, fmt.Errorf("read the translations of entry %d: %w", id, err)
	}
	for _, translation := range translationRows {
		record.addTranslation(translation)
	}
	textRows, err := exampleTexts().WhereEq("example.entry_id", id).OrderBy("example.position").Get[exampleTextRow](ctx)
	if err != nil {
		return Record{}, fmt.Errorf("read the examples of entry %d: %w", id, err)
	}
	examples := exampleList{}
	for _, row := range textRows {
		examples.add(row.ID, row.LanguageCode, row.Text)
	}
	record.Examples = examples.examples

	roots, err := db.Table(tables.EntryMorphology+" as morphology").
		Join(tables.Roots+" as root", "root.id", "=", "morphology.root_id").
		WhereEq("morphology.entry_id", id).
		Pluck[string](ctx, "root.letters")
	if err != nil {
		return Record{}, fmt.Errorf("read the root of entry %d: %w", id, err)
	}
	if len(roots) > 0 {
		record.Entry.Root = roots[0]
	}
	return record, nil
}

// ReadAll returns every visible entry, ordered by id.
func ReadAll(ctx context.Context) ([]Record, error) {
	entryRows, err := db.Table(tables.Entries+" as entry").
		LeftJoin(tables.EntryMorphology+" as morphology", "morphology.entry_id", "=", "entry.id").
		LeftJoin(tables.Roots+" as root", "root.id", "=", "morphology.root_id").
		Select("entry.id", "entry.part_of_speech_code", "entry.hidden", "root.letters as root").
		WhereEq("entry.hidden", false).
		OrderBy("entry.id").
		Get[entryRow](ctx)
	if err != nil {
		return nil, fmt.Errorf("read the entries: %w", err)
	}
	formRows, err := forms().OrderBy("entry_id").OrderBy("position").Get[formRow](ctx)
	if err != nil {
		return nil, fmt.Errorf("read the forms: %w", err)
	}
	translationRows, err := translations().OrderBy("entry_id").OrderBy("language_code").OrderBy("position").
		Get[translationRow](ctx)
	if err != nil {
		return nil, fmt.Errorf("read the translations: %w", err)
	}
	textRows, err := exampleTexts().WhereNotNull("example.entry_id").OrderBy("example.entry_id").
		OrderBy("example.position").Get[exampleTextRow](ctx)
	if err != nil {
		return nil, fmt.Errorf("read the examples: %w", err)
	}

	// All four lists are ordered by entry, so one walk through each puts them together.
	records := make([]Record, len(entryRows))
	form, translation, example := 0, 0, 0
	for index, entry := range entryRows {
		record := &records[index]
		record.Entry = models.Entry{ID: entry.ID, WordType: TextOrEmpty(entry.PartOfSpeechCode), Root: TextOrEmpty(entry.Root)}

		var own []formRow
		own, form = rowsOfEntry(formRows, form, entry.ID, func(row formRow) int64 { return row.EntryID })
		for _, row := range own {
			record.addForm(row)
		}
		var meanings []translationRow
		meanings, translation = rowsOfEntry(translationRows, translation, entry.ID, func(row translationRow) int64 { return row.EntryID })
		for _, row := range meanings {
			record.addTranslation(row)
		}
		var sentences []exampleTextRow
		sentences, example = rowsOfEntry(textRows, example, entry.ID, func(row exampleTextRow) int64 { return row.EntryID })
		examples := exampleList{}
		for _, row := range sentences {
			examples.add(row.ID, row.LanguageCode, row.Text)
		}
		record.Examples = examples.examples
	}
	return records, nil
}

// TextOrEmpty is the value of a column that may be NULL, empty when it is.
func TextOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func (record *Record) addForm(row formRow) {
	kind := models.TermKind(row.Kind)
	if kind == models.Spelling {
		record.Entry.Spelling = row.Text
		return
	}
	record.Terms = append(record.Terms, models.Term{
		EntryID: row.EntryID, Language: string(Arabic), Kind: kind, Position: row.Position, Text: row.Text,
	})
}

func (record *Record) addTranslation(row translationRow) {
	record.Terms = append(record.Terms, models.Term{
		EntryID: row.EntryID, Language: row.LanguageCode, Kind: models.Meaning,
		Sense: row.SenseGroup, Position: row.Position, Text: row.Text,
	})
}

// exampleList gathers the texts of each example, which come one language to a row.
type exampleList struct {
	examples []models.Example
	last     int64
}

func (list *exampleList) add(id int64, language, text string) {
	if len(list.examples) == 0 || id != list.last {
		list.examples = append(list.examples, models.Example{})
		list.last = id
	}
	example := &list.examples[len(list.examples)-1]
	switch Language(language) {
	case Arabic:
		example.Arabic = text
	case Malay:
		example.Malay = text
	case English:
		example.English = text
	}
}

// rowsOfEntry returns the rows of one entry from a list ordered by entry, looking from the given position on, and where to
// look next.
func rowsOfEntry[T any](rows []T, from int, id int64, entryOf func(T) int64) ([]T, int) {
	for from < len(rows) && entryOf(rows[from]) < id {
		from++
	}
	end := from
	for end < len(rows) && entryOf(rows[end]) == id {
		end++
	}
	return rows[from:end], end
}
