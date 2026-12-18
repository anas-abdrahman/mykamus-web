package phrases

import (
	"context"
	"slices"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
	"app/modules/dictionary"
)

// Saved is what Save wrote.
type Saved struct {
	Words, Phrases, Links int
}

// link is a word a phrase is built on, as it is written.
type link struct {
	phrase, word int64
	position     int
	basis        models.PhraseBasis
}

// Save writes what the rules find for every entry: its kind, and for a phrase the words it is built on. What a person
// decided stays: a kind a person set, and a link a person made, verified or rejected. The rules' own unchecked links
// are made again, so Save can be run again after the dictionary changes.
func Save(ctx context.Context, entries []Entry) (Saved, error) {
	linker := NewLinker(entries)
	saved := Saved{}
	idsOfKind := map[models.EntryKind][]int64{}
	links := []link{}
	for _, entry := range entries {
		kind := linker.Kind(entry.Headword)
		idsOfKind[kind] = append(idsOfKind[kind], entry.ID)
		if kind == models.EntryWord {
			saved.Words++
			continue
		}
		saved.Phrases++
		seen := map[int64]bool{}
		for _, found := range linker.Links(entry) {
			if found.WordID != entry.ID && !seen[found.WordID] {
				seen[found.WordID] = true
				links = append(links, link{entry.ID, found.WordID, found.Position, found.Basis})
			}
		}
	}
	saved.Links = len(links)

	err := db.Transaction(ctx, func(ctx context.Context) error {
		for _, kind := range models.EntryKinds() {
			if err := saveKind(ctx, kind, idsOfKind[kind]); err != nil {
				return err
			}
		}
		_, err := db.Table(tables.PhraseWords).
			WhereEq("origin", models.OriginRule).WhereEq("review_status", models.ReviewUnverified).Delete(ctx)
		if err != nil {
			return err
		}
		return saveLinks(ctx, links)
	})
	return saved, err
}

// saveKind gives the entries the kind the rules found, unless a person set the kind of one.
func saveKind(ctx context.Context, kind models.EntryKind, ids []int64) error {
	for chunk := range slices.Chunk(ids, dictionary.RowsPerStatement) {
		_, err := db.Table(tables.Entries).
			WhereIn("id", chunk).
			WhereEq("entry_kind_origin", models.OriginRule).
			WhereNe("entry_kind", kind).
			Update(ctx, db.Values{"entry_kind": kind})
		if err != nil {
			return err
		}
	}
	return nil
}

// saveLinks writes the links of the entries that are phrases. A link a person kept or rejected is left as it is.
func saveLinks(ctx context.Context, links []link) error {
	phraseIDs, err := db.Table(tables.Entries).WhereEq("entry_kind", models.EntryPhrase).Pluck[int64](ctx, "id")
	if err != nil {
		return err
	}
	isPhrase := make(map[int64]bool, len(phraseIDs))
	for _, id := range phraseIDs {
		isPhrase[id] = true
	}
	links = slices.DeleteFunc(links, func(found link) bool { return !isPhrase[found.phrase] })

	for chunk := range slices.Chunk(links, dictionary.RowsPerStatement) {
		rows := make([]db.Values, len(chunk))
		for index, found := range chunk {
			rows[index] = db.Values{
				"phrase_entry_id": found.phrase, "word_entry_id": found.word, "position": found.position,
				"basis": found.basis,
			}
		}
		if _, err := db.Table(tables.PhraseWords).InsertOrIgnore(ctx, rows...); err != nil {
			return err
		}
	}
	return nil
}
