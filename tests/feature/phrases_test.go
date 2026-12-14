package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/modules/dictionary/phrases"
)

// The rules sort entries into words and phrases and link each phrase to its words; what a person decided stays.
func TestPhrasesAreLinkedToTheirWords(t *testing.T) {
	client := open(t)
	admin := newAccount(client, models.Admin)
	peace := publishWord(t, client, admin, "سَلَام", "salam")
	greeting := publishWord(t, client, admin, "تَحِيَّة", "ucapan hormat")
	phrase := publishWord(t, client, admin, "أَلْقَى تَحِيَّةً أو سَلَاماً (على)", "memberi salam")
	ctx := client.Context()

	entriesOf := func() []phrases.Entry {
		rows, err := db.Select[struct {
			ID       int64
			Headword string
		}](ctx, "SELECT entry_id AS id, text AS headword FROM lexicon.forms WHERE kind = 'headword'")
		if err != nil {
			t.Fatal(err)
		}
		entries := make([]phrases.Entry, len(rows))
		for index, row := range rows {
			entries[index] = phrases.Entry{ID: row.ID, Headword: row.Headword}
		}
		return entries
	}
	kindOf := func(id int64) string {
		found, err := db.Select[struct{ EntryKind string }](ctx, "SELECT entry_kind FROM lexicon.entries WHERE id = ?", id)
		if err != nil || len(found) != 1 {
			t.Fatalf("kind of %d: %v", id, err)
		}
		return found[0].EntryKind
	}
	linkedTo := func(id int64) map[int64]string {
		found, err := db.Select[struct {
			WordEntryID  int64
			ReviewStatus string
		}](ctx, "SELECT word_entry_id, review_status FROM lexicon.phrase_words WHERE phrase_entry_id = ?", id)
		if err != nil {
			t.Fatal(err)
		}
		links := map[int64]string{}
		for _, row := range found {
			links[row.WordEntryID] = row.ReviewStatus
		}
		return links
	}

	if _, err := phrases.Save(ctx, entriesOf()); err != nil {
		t.Fatal(err)
	}
	if kindOf(phrase) != phrases.Phrase || kindOf(peace) != phrases.Word {
		t.Errorf("kinds: phrase %s, word %s", kindOf(phrase), kindOf(peace))
	}
	if links := linkedTo(phrase); links[peace] != "unverified" || links[greeting] != "unverified" {
		t.Errorf("links: %v", links)
	}

	// A person rejects one link and sets a kind; saving again keeps both.
	if _, err := db.Exec(ctx, "UPDATE lexicon.phrase_words SET review_status = 'rejected' WHERE phrase_entry_id = ? AND word_entry_id = ?",
		phrase, greeting); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "UPDATE lexicon.entries SET entry_kind = 'phrase', entry_kind_origin = 'person' WHERE id = ?",
		peace); err != nil {
		t.Fatal(err)
	}
	if _, err := phrases.Save(ctx, entriesOf()); err != nil {
		t.Fatal(err)
	}
	if links := linkedTo(phrase); links[greeting] != "rejected" || links[peace] != "unverified" {
		t.Errorf("after saving again: %v", links)
	}
	if kindOf(peace) != phrases.Phrase {
		t.Errorf("a kind a person set was changed to %s", kindOf(peace))
	}
}
