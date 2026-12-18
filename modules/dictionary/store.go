package dictionary

import (
	"context"
	"encoding/json"
	"fmt"

	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
	"app/models"
)

// The script of each language's terms.
var scripts = map[Language]string{Arabic: "Arab", Malay: "Latn", English: "Latn"}

// Read returns one entry with everything that belongs to it, including a hidden one.
func Read(ctx context.Context, id int64) (Record, error) {
	q := repository.Queries(ctx)
	row, err := q.GetEntry(ctx, id)
	if err != nil {
		return Record{}, repository.Found(err, "lexicon.entries")
	}
	record := Record{Entry: models.Entry{ID: row.ID, WordType: row.PartOfSpeechCode.String, Hidden: row.Hidden}}

	forms, err := q.ListEntryForms(ctx, id)
	if err != nil {
		return Record{}, fmt.Errorf("read the forms of entry %d: %w", id, err)
	}
	for _, form := range forms {
		record.addForm(queries.ListFormsRow(form))
	}
	translations, err := q.ListEntryTranslations(ctx, id)
	if err != nil {
		return Record{}, fmt.Errorf("read the translations of entry %d: %w", id, err)
	}
	for _, translation := range translations {
		record.addTranslation(queries.ListTranslationsRow(translation))
	}
	texts, err := q.ListEntryExampleTexts(ctx, id)
	if err != nil {
		return Record{}, fmt.Errorf("read the examples of entry %d: %w", id, err)
	}
	examples := exampleList{}
	for _, text := range texts {
		examples.add(text.ID, text.LanguageCode, text.Text)
	}
	record.Examples = examples.examples

	// Only an entry that has a root has a row to find.
	if root, err := q.GetEntryRoot(ctx, id); err == nil {
		record.Entry.Root = root
	}
	return record, nil
}

// ReadAll returns every visible entry, ordered by id.
func ReadAll(ctx context.Context) ([]Record, error) {
	q := repository.Queries(ctx)
	entries, err := q.ListVisibleEntries(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the entries: %w", err)
	}
	forms, err := q.ListForms(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the forms: %w", err)
	}
	translations, err := q.ListTranslations(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the translations: %w", err)
	}
	texts, err := q.ListExampleTexts(ctx)
	if err != nil {
		return nil, fmt.Errorf("read the examples: %w", err)
	}

	// All four lists are ordered by entry, so one walk through each puts them together.
	records := make([]Record, len(entries))
	form, translation, text := 0, 0, 0
	for i, entry := range entries {
		record := &records[i]
		record.Entry = models.Entry{ID: entry.ID, WordType: entry.PartOfSpeechCode.String, Root: entry.Root.String}

		var own []queries.ListFormsRow
		own, form = run(forms, form, entry.ID, func(f queries.ListFormsRow) int64 { return f.EntryID })
		for _, row := range own {
			record.addForm(row)
		}
		var meanings []queries.ListTranslationsRow
		meanings, translation = run(translations, translation, entry.ID, func(t queries.ListTranslationsRow) int64 { return t.EntryID })
		for _, row := range meanings {
			record.addTranslation(row)
		}
		var sentences []queries.ListExampleTextsRow
		sentences, text = run(texts, text, entry.ID, func(t queries.ListExampleTextsRow) int64 { return t.EntryID.Int64 })
		examples := exampleList{}
		for _, row := range sentences {
			examples.add(row.ID, row.LanguageCode, row.Text)
		}
		record.Examples = examples.examples
	}
	return records, nil
}

func (r *Record) addForm(row queries.ListFormsRow) {
	kind := models.TermKind(row.Kind)
	if kind == models.Spelling {
		r.Entry.Spelling = row.Text
		return
	}
	r.Terms = append(r.Terms, models.Term{
		EntryID: row.EntryID, Language: string(Arabic), Kind: kind, Position: int(row.Position), Text: row.Text,
	})
}

func (r *Record) addTranslation(row queries.ListTranslationsRow) {
	r.Terms = append(r.Terms, models.Term{
		EntryID: row.EntryID, Language: row.LanguageCode, Kind: models.Meaning,
		Sense: int(row.SenseGroup), Position: int(row.Position), Text: row.Text,
	})
}

// exampleList gathers the texts of each example, which come one language to a row.
type exampleList struct {
	examples []models.Example
	last     int64
}

func (l *exampleList) add(id int64, language, text string) {
	if len(l.examples) == 0 || id != l.last {
		l.examples = append(l.examples, models.Example{})
		l.last = id
	}
	example := &l.examples[len(l.examples)-1]
	switch Language(language) {
	case Arabic:
		example.Arabic = text
	case Malay:
		example.Malay = text
	case English:
		example.English = text
	}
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

// Write makes an entry hold what the content says. Rows are updated in place, so whatever refers to them stays
// attached. Call it inside a transaction.
func Write(ctx context.Context, record Record, content models.Content) error {
	q := repository.Queries(ctx)
	id := record.Entry.ID

	err := q.UpdateEntry(ctx, queries.UpdateEntryParams{
		ID: id, PartOfSpeechCode: repository.Text(content.WordType), Hidden: content.Hidden,
	})
	if err != nil {
		return fmt.Errorf("save entry %d: %w", id, err)
	}

	// The first spelling still finds the word as long as the Arabic itself is unchanged.
	spelling := record.Entry.Spelling
	if record.Content().Arabic != content.Arabic {
		spelling = content.Arabic
	}
	if err := writeTerms(ctx, id, spelling, content); err != nil {
		return fmt.Errorf("save the terms of entry %d: %w", id, err)
	}
	if record.Entry.Root != content.Root {
		if err := writeRoot(ctx, id, content.Root); err != nil {
			return fmt.Errorf("save the root of entry %d: %w", id, err)
		}
	}
	if err := writeExamples(ctx, id, content.Examples); err != nil {
		return fmt.Errorf("save the examples of entry %d: %w", id, err)
	}
	return nil
}

// place is one list of terms of an entry: its forms of one kind, or its translations into one language.
type place struct {
	language Language
	kind     models.TermKind
}

func writeTerms(ctx context.Context, id int64, spelling string, content models.Content) error {
	q := repository.Queries(ctx)
	terms := Terms(id, content)
	if spelling != "" {
		terms = append(terms, models.Term{EntryID: id, Language: string(Arabic), Kind: models.Spelling, Text: spelling})
	}

	// The position after the last one written in each list; what is left beyond it is removed.
	end := map[place]int16{}
	for _, term := range terms {
		language := Language(term.Language)
		position := int16(term.Position)
		end[place{language, term.Kind}] = position + 1

		var err error
		if term.Kind == models.Meaning {
			err = q.UpsertTranslation(ctx, queries.UpsertTranslationParams{
				EntryID: id, LanguageCode: term.Language, SenseGroup: int16(term.Sense), Position: position, Text: term.Text,
			})
		} else {
			err = q.UpsertForm(ctx, queries.UpsertFormParams{
				EntryID: id, LanguageCode: term.Language, ScriptCode: scripts[language], Kind: string(term.Kind),
				Position: position, Text: term.Text,
			})
		}
		if err != nil {
			return err
		}
	}

	for _, kind := range []models.TermKind{models.Headword, models.Related, models.Plural, models.Spelling} {
		err := q.DeleteFormsFrom(ctx, queries.DeleteFormsFromParams{
			EntryID: id, Kind: string(kind), Position: end[place{Arabic, kind}],
		})
		if err != nil {
			return err
		}
	}
	for _, language := range []Language{Malay, English} {
		err := q.DeleteTranslationsFrom(ctx, queries.DeleteTranslationsFromParams{
			EntryID: id, LanguageCode: string(language), Position: end[place{language, models.Meaning}],
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func writeRoot(ctx context.Context, id int64, letters string) error {
	q := repository.Queries(ctx)
	root := repository.ID(0)
	if letters != "" {
		rootID, err := q.UpsertRoot(ctx, letters)
		if err != nil {
			return err
		}
		root = repository.ID(rootID)
	}
	return q.SetEntryRoot(ctx, queries.SetEntryRootParams{EntryID: id, RootID: root})
}

func writeExamples(ctx context.Context, id int64, examples []models.Example) error {
	q := repository.Queries(ctx)
	for position, example := range examples {
		exampleID, err := q.UpsertExample(ctx, queries.UpsertExampleParams{EntryID: id, Position: int16(position)})
		if err != nil {
			return err
		}
		for language, text := range map[Language]string{Arabic: example.Arabic, Malay: example.Malay, English: example.English} {
			if text == "" {
				err = q.DeleteExampleText(ctx, queries.DeleteExampleTextParams{ExampleID: exampleID, LanguageCode: string(language)})
			} else {
				err = q.SetExampleText(ctx, queries.SetExampleTextParams{ExampleID: exampleID, LanguageCode: string(language), Text: text})
			}
			if err != nil {
				return err
			}
		}
		if _, err := db.Exec(ctx, `UPDATE corpus.examples SET review_status = 'unverified', verified_by = NULL, verified_at = NULL
WHERE id = ? AND review_status <> 'unverified'`, exampleID); err != nil {
			return err
		}
	}
	return q.DeleteExamplesFrom(ctx, queries.DeleteExamplesFromParams{EntryID: id, Position: int16(len(examples))})
}

// insertBatch is how many entries go into the database with each statement of an import.
const insertBatch = 5000

// asRows encodes a batch for a query that reads its rows from JSON.
func asRows(rows any) (json.RawMessage, error) {
	encoded, err := json.Marshal(rows)
	if err != nil {
		return nil, fmt.Errorf("encode rows: %w", err)
	}
	return encoded, nil
}
