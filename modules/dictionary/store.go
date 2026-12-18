package dictionary

import (
	"context"
	"fmt"
	"maps"
	"time"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
)

// The scripts of the language data.
const (
	scriptArabic = "Arab"
	scriptLatin  = "Latn"
)

// The script of each language's terms.
var scripts = map[Language]string{Arabic: scriptArabic, Malay: scriptLatin, English: scriptLatin}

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

// Entries starts a query over every entry, hidden or not.
func Entries() *db.Query { return db.Table(tables.Entries) }

// VisibleEntries starts a query over the entries visitors can see.
func VisibleEntries() *db.Query { return Entries().WhereEq("hidden", false) }

func forms() *db.Query {
	return db.Table(tables.Forms).Select("entry_id", "kind", "position", "text")
}

func translations() *db.Query {
	return db.Table(tables.Translations).Select("entry_id", "language_code", "sense_group", "position", "text")
}

func exampleTexts() *db.Query {
	return db.Table(tables.Examples+" as example").
		Join(tables.ExampleTexts+" as text", "text.example_id", "=", "example.id").
		Select("example.entry_id", "example.id", "text.language_code", "text.text")
}

// VisibleHeadwords starts a query over the headword form of each visible entry: the form is "form" and its entry is
// "entry".
func VisibleHeadwords() *db.Query {
	return db.Table(tables.Forms+" as form").
		Join(tables.Entries+" as entry", "entry.id", "=", "form.entry_id").
		WhereEq("entry.hidden", false).
		WhereEq("form.kind", models.Headword)
}

// MeaningsText is a subquery that joins the meanings of the entry whose id is in entryColumn into one text, empty
// when it has none: those in the given languages, or in every language when none is given. It is meant for SelectSub.
func MeaningsText(entryColumn string, languages ...Language) *db.Query {
	meanings := db.Table(tables.Translations+" as translation").
		SelectRaw("coalesce(string_agg(translation.text, ? order by translation.language_code, translation.position), '')",
			senseSeparator).
		WhereColumn("translation.entry_id", "=", entryColumn)
	if len(languages) > 0 {
		meanings = meanings.WhereIn("translation.language_code", languages)
	}
	return meanings
}

// resetReview adds to the changes of a row what makes it unverified again: whoever checked it checked what it said
// before.
func resetReview(changes db.Values) db.Values {
	reset := db.Values{"review_status": models.ReviewUnverified, "verified_by": nil, "verified_at": nil}
	maps.Copy(reset, changes)
	return reset
}

// LockEntry holds an entry until the transaction ends, so that one change of it waits for another.
func LockEntry(ctx context.Context, id int64) error {
	_, err := Entries().WhereEq("id", id).LockForUpdate().Value[int64](ctx, "id")
	return err
}

// CreateHiddenEntry starts an entry under the next free id. Visitors see nothing of it until it is published.
func CreateHiddenEntry(ctx context.Context) (int64, error) {
	return Entries().InsertGetID(ctx, db.Values{"hidden": true})
}

// DeleteEntry removes an entry and everything that belongs to it.
func DeleteEntry(ctx context.Context, id int64) error {
	_, err := Entries().WhereEq("id", id).Delete(ctx)
	return err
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

// TextOrEmpty is the value of a column that may be NULL, empty when it is.
func TextOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// NullIfEmpty is a value to write to a column that holds NULL rather than an empty text.
func NullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// NullIfZero is a reference to write to a column that holds NULL rather than zero.
func NullIfZero(value int64) any {
	if value == 0 {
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
	_, err := Entries().WhereEq("id", id).Update(ctx, db.Values{
		"part_of_speech_code": NullIfEmpty(content.WordType), "hidden": content.Hidden, "updated_at": time.Now(),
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
			_, err = db.Table(tables.Translations).Upsert(ctx, []db.Values{{
				"entry_id": id, "language_code": term.Language, "sense_group": term.Sense, "position": term.Position,
				"text": term.Text,
			}}, []string{"entry_id", "language_code", "position"}, []string{"text", "sense_group"})
		} else {
			_, err = db.Table(tables.Forms).Upsert(ctx, []db.Values{{
				"entry_id": id, "language_code": term.Language, "script_code": scripts[language], "kind": string(term.Kind),
				"position": term.Position, "text": term.Text,
			}}, []string{"entry_id", "kind", "position"}, []string{"text"})
		}
		if err != nil {
			return err
		}
	}

	for _, kind := range models.FormKinds() {
		_, err := db.Table(tables.Forms).WhereEq("entry_id", id).WhereEq("kind", string(kind)).
			WhereGe("position", end[place{Arabic, kind}]).Delete(ctx)
		if err != nil {
			return err
		}
	}
	for _, language := range translatedLanguages {
		_, err := db.Table(tables.Translations).WhereEq("entry_id", id).WhereEq("language_code", string(language)).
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
		roots := db.Table(tables.Roots).WhereEq("language_code", string(Arabic)).WhereEq("letters", letters)
		if _, err := db.Table(tables.Roots).InsertOrIgnore(ctx, db.Values{"letters": letters}); err != nil {
			return err
		}
		found, err := roots.Value[int64](ctx, "id")
		if err != nil {
			return err
		}
		rootID = found
	}

	morphology := db.Table(tables.EntryMorphology).WhereEq("entry_id", id)
	exists, err := morphology.Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return db.Table(tables.EntryMorphology).Insert(ctx, db.Values{"entry_id": id, "root_id": rootID})
	}
	_, err = morphology.WhereDistinctFrom("root_id", rootID).Update(ctx, resetReview(db.Values{"root_id": rootID}))
	return err
}

// writeExamples writes the examples in order and removes those past the last. An example written again is unverified:
// whoever checked it checked the old words.
func writeExamples(ctx context.Context, id int64, examples []models.Example) error {
	for position, example := range examples {
		if _, err := db.Table(tables.Examples).InsertOrIgnore(ctx, db.Values{"entry_id": id, "position": position}); err != nil {
			return err
		}
		exampleID, err := db.Table(tables.Examples).WhereEq("entry_id", id).WhereEq("position", position).
			Value[int64](ctx, "id")
		if err != nil {
			return err
		}
		for language, words := range map[Language]string{Arabic: example.Arabic, Malay: example.Malay, English: example.English} {
			texts := db.Table(tables.ExampleTexts)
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
		_, err = db.Table(tables.Examples).WhereEq("id", exampleID).WhereNe("review_status", models.ReviewUnverified).
			Update(ctx, resetReview(nil))
		if err != nil {
			return err
		}
	}
	_, err := db.Table(tables.Examples).WhereEq("entry_id", id).WhereGe("position", len(examples)).Delete(ctx)
	return err
}
