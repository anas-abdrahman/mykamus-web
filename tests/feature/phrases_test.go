package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/modules/dictionary/phrases"
	"app/services"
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

// A phrase whose word is found too is shown under that word, not beside it, and each page links the two.
func TestAPhraseIsShownUnderItsWord(t *testing.T) {
	client := open(t)
	admin := newAccount(client, models.Admin)
	peace := publishWord(t, client, admin, "سَلَامٌ", "salam")
	phrase := publishWord(t, client, admin, "إِلَى اليَمِين سَلَام!", "hormat kanan gerak")
	ctx := client.Context()
	entries, err := db.Select[struct {
		ID       int64
		Headword string
	}](ctx, "SELECT entry_id AS id, text AS headword FROM lexicon.forms WHERE kind = 'headword'")
	if err != nil {
		t.Fatal(err)
	}
	listed := make([]phrases.Entry, len(entries))
	for index, row := range entries {
		listed[index] = phrases.Entry{ID: row.ID, Headword: row.Headword}
	}
	if _, err := phrases.Save(ctx, listed); err != nil {
		t.Fatal(err)
	}
	if err := services.From(ctx).Dictionary.Refresh(ctx); err != nil {
		t.Fatal(err)
	}

	page := client.Get("/?query=" + url.QueryEscape("سلام") + "&language=ar")
	want(t, 200, page.Status, page.Body)
	found := props(t, page.Body, "Home")
	for _, result := range list(found["results"]) {
		if int64(result.(map[string]any)["id"].(float64)) == phrase {
			t.Error("the phrase is listed beside its word")
		}
	}
	examples, _ := found["examples"].(map[string]any)[fmt.Sprint(peace)].(map[string]any)
	if examples == nil || int64(list(examples["items"])[0].(map[string]any)["id"].(float64)) != phrase {
		t.Errorf("the word's examples: %v", found["examples"])
	}

	word := props(t, client.Get("/word/"+slugOf(t, client, peace)).Body, "Word")
	if len(list(word["phrases"])) != 1 {
		t.Errorf("the word's page lists %v", word["phrases"])
	}
	built := props(t, client.Get("/word/"+slugOf(t, client, phrase)).Body, "Word")
	if words := list(built["built_on"]); len(words) != 1 || int64(words[0].(map[string]any)["id"].(float64)) != peace {
		t.Errorf("the phrase's page says it is built on %v", built["built_on"])
	}

	// The API groups only when asked, so the apps that read it see what they always saw.
	plain := decode(t, client.Get("/api/v1/search?language=ar&query="+url.QueryEscape("سلام")).Body)
	if plain["examples"] != nil || int(plain["total"].(float64)) < 2 {
		t.Errorf("plain search: %v", plain)
	}
}
