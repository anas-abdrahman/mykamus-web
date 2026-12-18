package dictionary

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"

	"app/models"
)

// The script of each language's terms.
var scripts = map[Language]string{Arabic: "Arab", Malay: "Latn", English: "Latn"}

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

func entries() *db.Query { return db.Table("lexicon.entries") }

func forms() *db.Query {
	return db.Table("lexicon.forms").Select("entry_id", "kind", "position", "text")
}

func translations() *db.Query {
	return db.Table("translation.translations").Select("entry_id", "language_code", "sense_group", "position", "text")
}

func exampleTexts() *db.Query {
	return db.Table("corpus.examples as example").
		Join("corpus.example_texts as text", "text.example_id", "=", "example.id").
		Select("example.entry_id", "example.id", "text.language_code", "text.text")
}

// LockEntry holds an entry until the transaction ends, so that one change of it waits for another.
func LockEntry(ctx context.Context, id int64) error {
	_, err := entries().WhereEq("id", id).LockForUpdate().Value[int64](ctx, "id")
	return err
}

// CreateHiddenEntry starts an entry under the next free id. Visitors see nothing of it until it is published.
func CreateHiddenEntry(ctx context.Context) (int64, error) {
	return entries().InsertGetID(ctx, db.Values{"hidden": true})
}

// DeleteEntry removes an entry and everything that belongs to it.
func DeleteEntry(ctx context.Context, id int64) error {
	_, err := entries().WhereEq("id", id).Delete(ctx)
	return err
}

// Read returns one entry with everything that belongs to it, including a hidden one.
func Read(ctx context.Context, id int64) (Record, error) {
	entry, err := entries().Select("id", "part_of_speech_code", "hidden").WhereEq("id", id).First[entryRow](ctx)
	if err != nil {
		return Record{}, err
	}
	record := Record{Entry: models.Entry{ID: entry.ID, WordType: text(entry.PartOfSpeechCode), Hidden: entry.Hidden}}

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

	roots, err := db.Table("morphology.entry_morphology as morphology").
		Join("morphology.roots as root", "root.id", "=", "morphology.root_id").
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
	entryRows, err := db.Table("lexicon.entries as entry").
		LeftJoin("morphology.entry_morphology as morphology", "morphology.entry_id", "=", "entry.id").
		LeftJoin("morphology.roots as root", "root.id", "=", "morphology.root_id").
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
		record.Entry = models.Entry{ID: entry.ID, WordType: text(entry.PartOfSpeechCode), Root: text(entry.Root)}

		var own []formRow
		own, form = run(formRows, form, entry.ID, func(row formRow) int64 { return row.EntryID })
		for _, row := range own {
			record.addForm(row)
		}
		var meanings []translationRow
		meanings, translation = run(translationRows, translation, entry.ID, func(row translationRow) int64 { return row.EntryID })
		for _, row := range meanings {
			record.addTranslation(row)
		}
		var sentences []exampleTextRow
		sentences, example = run(textRows, example, entry.ID, func(row exampleTextRow) int64 { return row.EntryID })
		examples := exampleList{}
		for _, row := range sentences {
			examples.add(row.ID, row.LanguageCode, row.Text)
		}
		record.Examples = examples.examples
	}
	return records, nil
}

// text is the value of a column that may be NULL, empty when it is.
func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// orNull is a value to write to a column that holds NULL rather than an empty text.
func orNull(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func (r *Record) addForm(row formRow) {
	kind := models.TermKind(row.Kind)
	if kind == models.Spelling {
		r.Entry.Spelling = row.Text
		return
	}
	r.Terms = append(r.Terms, models.Term{
		EntryID: row.EntryID, Language: string(Arabic), Kind: kind, Position: row.Position, Text: row.Text,
	})
}

func (r *Record) addTranslation(row translationRow) {
	r.Terms = append(r.Terms, models.Term{
		EntryID: row.EntryID, Language: row.LanguageCode, Kind: models.Meaning,
		Sense: row.SenseGroup, Position: row.Position, Text: row.Text,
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
	id := record.Entry.ID
	_, err := entries().WhereEq("id", id).Update(ctx, db.Values{
		"part_of_speech_code": orNull(content.WordType), "hidden": content.Hidden, "updated_at": time.Now(),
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
	terms := Terms(id, content)
	if spelling != "" {
		terms = append(terms, models.Term{EntryID: id, Language: string(Arabic), Kind: models.Spelling, Text: spelling})
	}

	// The position after the last one written in each list; what is left beyond it is removed.
	end := map[place]int{}
	for _, term := range terms {
		language := Language(term.Language)
		end[place{language, term.Kind}] = term.Position + 1

		var err error
		if term.Kind == models.Meaning {
			_, err = db.Table("translation.translations").Upsert(ctx, []db.Values{{
				"entry_id": id, "language_code": term.Language, "sense_group": term.Sense, "position": term.Position,
				"text": term.Text,
			}}, []string{"entry_id", "language_code", "position"}, []string{"text", "sense_group"})
		} else {
			_, err = db.Table("lexicon.forms").Upsert(ctx, []db.Values{{
				"entry_id": id, "language_code": term.Language, "script_code": scripts[language], "kind": string(term.Kind),
				"position": term.Position, "text": term.Text,
			}}, []string{"entry_id", "kind", "position"}, []string{"text"})
		}
		if err != nil {
			return err
		}
	}

	for _, kind := range []models.TermKind{models.Headword, models.Related, models.Plural, models.Spelling} {
		_, err := db.Table("lexicon.forms").WhereEq("entry_id", id).WhereEq("kind", string(kind)).
			WhereGe("position", end[place{Arabic, kind}]).Delete(ctx)
		if err != nil {
			return err
		}
	}
	for _, language := range []Language{Malay, English} {
		_, err := db.Table("translation.translations").WhereEq("entry_id", id).WhereEq("language_code", string(language)).
			WhereGe("position", end[place{language, models.Meaning}]).Delete(ctx)
		if err != nil {
			return err
		}
	}
	return nil
}

// writeRoot gives an entry its root, or takes it away when the letters are empty. A root that changes is unverified
// again: whoever checked it checked the old one.
func writeRoot(ctx context.Context, id int64, letters string) error {
	var rootID any
	if letters != "" {
		roots := db.Table("morphology.roots").WhereEq("language_code", string(Arabic)).WhereEq("letters", letters)
		if _, err := db.Table("morphology.roots").InsertOrIgnore(ctx, db.Values{"letters": letters}); err != nil {
			return err
		}
		found, err := roots.Value[int64](ctx, "id")
		if err != nil {
			return err
		}
		rootID = found
	}

	morphology := db.Table("morphology.entry_morphology").WhereEq("entry_id", id)
	exists, err := morphology.Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return db.Table("morphology.entry_morphology").Insert(ctx, db.Values{"entry_id": id, "root_id": rootID})
	}
	_, err = morphology.WhereDistinctFrom("root_id", rootID).Update(ctx, db.Values{
		"root_id": rootID, "review_status": "unverified", "verified_by": nil, "verified_at": nil,
	})
	return err
}

// writeExamples writes the examples in order and removes those past the last. An example written again is unverified:
// whoever checked it checked the old words.
func writeExamples(ctx context.Context, id int64, examples []models.Example) error {
	for position, example := range examples {
		if _, err := db.Table("corpus.examples").InsertOrIgnore(ctx, db.Values{"entry_id": id, "position": position}); err != nil {
			return err
		}
		exampleID, err := db.Table("corpus.examples").WhereEq("entry_id", id).WhereEq("position", position).
			Value[int64](ctx, "id")
		if err != nil {
			return err
		}
		for language, words := range map[Language]string{Arabic: example.Arabic, Malay: example.Malay, English: example.English} {
			texts := db.Table("corpus.example_texts")
			if words == "" {
				_, err = texts.WhereEq("example_id", exampleID).WhereEq("language_code", string(language)).Delete(ctx)
			} else {
				_, err = texts.Upsert(ctx, []db.Values{{"example_id": exampleID, "language_code": string(language), "text": words}},
					[]string{"example_id", "language_code"}, []string{"text"})
			}
			if err != nil {
				return err
			}
		}
		_, err = db.Table("corpus.examples").WhereEq("id", exampleID).WhereNe("review_status", "unverified").
			Update(ctx, db.Values{"review_status": "unverified", "verified_by": nil, "verified_at": nil})
		if err != nil {
			return err
		}
	}
	_, err := db.Table("corpus.examples").WhereEq("entry_id", id).WhereGe("position", len(examples)).Delete(ctx)
	return err
}
