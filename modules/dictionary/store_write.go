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

// termList is one list of terms of an entry: its forms of one kind, or its translations into one language.
type termList struct {
	language Language
	kind     models.TermKind
}

func writeTerms(ctx context.Context, id int64, spelling string, content models.Content) error {
	terms := termsOf(id, content)
	if spelling != "" {
		terms = append(terms, models.Term{EntryID: id, Language: string(Arabic), Kind: models.Spelling, Text: spelling})
	}

	// The position after the last one written in each list; what is left beyond it is removed.
	end := map[termList]int{}
	for _, term := range terms {
		language := Language(term.Language)
		end[termList{language, term.Kind}] = term.Position + 1

		var err error
		if term.Kind == models.Meaning {
			_, err = db.Table(tables.Translations).Upsert(ctx, []db.Values{{
				"entry_id": id, "language_code": term.Language, "sense_group": term.Sense, "position": term.Position,
				"text": term.Text,
			}}, []string{"entry_id", "language_code", "position"}, []string{"text", "sense_group"})
		} else {
			_, err = db.Table(tables.Forms).Upsert(ctx, []db.Values{{
				"entry_id": id, "language_code": term.Language, "script_code": models.ScriptOf(language), "kind": string(term.Kind),
				"position": term.Position, "text": term.Text,
			}}, []string{"entry_id", "kind", "position"}, []string{"text"})
		}
		if err != nil {
			return err
		}
	}

	for _, kind := range models.FormKinds() {
		_, err := db.Table(tables.Forms).WhereEq("entry_id", id).WhereEq("kind", string(kind)).
			WhereGe("position", end[termList{Arabic, kind}]).Delete(ctx)
		if err != nil {
			return err
		}
	}
	for _, language := range translatedLanguages {
		_, err := db.Table(tables.Translations).WhereEq("entry_id", id).WhereEq("language_code", string(language)).
			WhereGe("position", end[termList{language, models.Meaning}]).Delete(ctx)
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
		if _, err := db.Table(tables.Roots).InsertOrIgnore(ctx, db.Values{"language_code": string(Arabic), "letters": letters}); err != nil {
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
