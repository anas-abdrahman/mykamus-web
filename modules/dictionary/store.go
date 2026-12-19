package dictionary

import (
	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
)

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
