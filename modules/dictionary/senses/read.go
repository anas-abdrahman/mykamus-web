package senses

import (
	"context"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
	"app/modules/dictionary"
)

// Row is an entry as the rules read it: every visible entry, and the copies the rules hid before.
type Row struct {
	ID         int64
	Headword   string
	EntryKind  models.EntryKind
	Malay      string
	English    string
	Revisions  int
	Referenced bool
	Decided    bool
}

// ReadRows reads the entries the rules group, in the order of their ids.
func ReadRows(ctx context.Context) ([]Row, error) {
	referenced, err := referencedEntries(ctx)
	if err != nil {
		return nil, err
	}
	revisions := db.Table(tables.Revisions+" as revision").
		SelectRaw("count(*)").
		WhereColumn("revision.entry_id", "=", "entry.id")
	rows, err := db.Table(tables.Entries+" as entry").
		JoinOn(tables.Forms+" as form", func(join *db.Query) *db.Query {
			return join.WhereColumn("form.entry_id", "=", "entry.id").WhereEq("form.kind", models.Headword)
		}).
		Select("entry.id", "form.text as headword", "entry.entry_kind").
		SelectSub(dictionary.MeaningsText("entry.id", dictionary.Malay), "malay").
		SelectSub(dictionary.MeaningsText("entry.id", dictionary.English), "english").
		SelectSub(revisions, "revisions").
		SelectRaw("entry.grouping_origin = ? as decided", models.OriginPerson).
		WhereGroup(func(listed *db.Query) *db.Query {
			return listed.WhereEq("entry.hidden", false).
				OrWhereGroup(func(hiddenByRules *db.Query) *db.Query {
					return hiddenByRules.WhereNotNull("entry.duplicate_of").WhereEq("entry.grouping_origin", models.OriginRule)
				})
		}).
		OrderBy("entry.id").
		Get[Row](ctx)
	if err != nil {
		return nil, err
	}
	for index := range rows {
		rows[index].Referenced = referenced[rows[index].ID]
	}
	return rows, nil
}

// referencedEntries are the entries something else stands on, which the rules must not merge away: word lists,
// practice, members' suggestions, locks, and links a person made.
func referencedEntries(ctx context.Context) (map[int64]bool, error) {
	byPerson := db.Table(tables.PhraseWords).WhereEq("origin", models.OriginPerson)
	ids, err := db.Table(tables.DeckEntries).Select("entry_id").
		Union(db.Table(tables.StudyRecords).Select("entry_id")).
		Union(db.Table(tables.Corrections).Select("entry_id")).
		Union(db.Table(tables.LockedEntries).Select("entry_id")).
		Union(byPerson.Select("phrase_entry_id")).
		Union(byPerson.Select("word_entry_id")).
		Pluck[int64](ctx, "entry_id")
	if err != nil {
		return nil, err
	}
	referenced := make(map[int64]bool, len(ids))
	for _, id := range ids {
		referenced[id] = true
	}
	return referenced, nil
}

// Entries are the rows as the rules take them, with the entries whose group a person decided.
func Entries(rows []Row) (entries []Entry, decided map[int64]bool) {
	entries = make([]Entry, len(rows))
	decided = map[int64]bool{}
	for index, row := range rows {
		entries[index] = Entry{ID: row.ID, Headword: row.Headword, Phrase: row.EntryKind == models.EntryPhrase,
			Malay: row.Malay, English: row.English, Revisions: row.Revisions, Referenced: row.Referenced}
		decided[row.ID] = row.Decided
	}
	return entries, decided
}

// SaveAll reads the dictionary and saves the groups the rules find in it.
func SaveAll(ctx context.Context) (Saved, error) {
	rows, err := ReadRows(ctx)
	if err != nil {
		return Saved{}, err
	}
	entries, decided := Entries(rows)
	return Save(ctx, Groups(entries), decided)
}
