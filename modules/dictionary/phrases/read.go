package phrases

import (
	"context"

	"go.laravel.com/db"

	"app/database/tables"
	"app/modules/dictionary"
)

// Headword is a visible entry's headword and meanings, as the rules read them.
type Headword struct {
	ID       int64
	Headword string
	Malay    string
	Meaning  string
}

// ReadHeadwords reads the headword of every visible entry, in the order of their ids.
func ReadHeadwords(ctx context.Context) ([]Headword, error) {
	firstMalay := db.Table(tables.Translations+" as translation").
		Select("translation.text").
		WhereColumn("translation.entry_id", "=", "form.entry_id").
		WhereEq("translation.language_code", string(dictionary.Malay)).
		OrderBy("translation.position").
		Limit(1)
	rows, err := dictionary.VisibleHeadwords().
		Select("form.entry_id as id", "form.text as headword").
		SelectSub(firstMalay, "malay").
		SelectSub(dictionary.MeaningsText("form.entry_id"), "meaning").
		OrderBy("form.entry_id").
		Get[headwordRow](ctx)
	if err != nil {
		return nil, err
	}
	headwords := make([]Headword, len(rows))
	for index, row := range rows {
		headwords[index] = Headword{ID: row.ID, Headword: row.Headword, Malay: dictionary.TextOrEmpty(row.Malay), Meaning: row.Meaning}
	}
	return headwords, nil
}

// headwordRow is a headword as it is read; an entry without a Malay meaning has none.
type headwordRow struct {
	ID       int64
	Headword string
	Malay    *string
	Meaning  string
}

// Entries are the headwords as the rules take them.
func Entries(headwords []Headword) []Entry {
	entries := make([]Entry, len(headwords))
	for index, headword := range headwords {
		entries[index] = Entry{ID: headword.ID, Headword: headword.Headword, Meaning: headword.Meaning}
	}
	return entries
}

// SaveAll reads the dictionary and saves what the rules find in it.
func SaveAll(ctx context.Context) (Saved, error) {
	headwords, err := ReadHeadwords(ctx)
	if err != nil {
		return Saved{}, err
	}
	return Save(ctx, Entries(headwords))
}
