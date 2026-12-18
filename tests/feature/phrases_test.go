package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/tables"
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
		rows := headwordsOf(t, ctx)
		entries := make([]phrases.Entry, len(rows))
		for index, row := range rows {
			entries[index] = phrases.Entry{ID: row.ID, Headword: row.Headword}
		}
		return entries
	}
	kindOf := func(id int64) models.EntryKind {
		kind, err := db.Table(tables.Entries).WhereEq("id", id).Value[models.EntryKind](ctx, "entry_kind")
		if err != nil {
			t.Fatalf("kind of %d: %v", id, err)
		}
		return kind
	}
	linkedTo := func(id int64) map[int64]models.ReviewStatus {
		found, err := db.Table(tables.PhraseWords).Select("word_entry_id", "review_status").
			WhereEq("phrase_entry_id", id).Get[struct {
			WordEntryID  int64
			ReviewStatus models.ReviewStatus
		}](ctx)
		if err != nil {
			t.Fatal(err)
		}
		links := map[int64]models.ReviewStatus{}
		for _, row := range found {
			links[row.WordEntryID] = row.ReviewStatus
		}
		return links
	}

	if _, err := phrases.Save(ctx, entriesOf()); err != nil {
		t.Fatal(err)
	}
	if kindOf(phrase) != models.EntryPhrase || kindOf(peace) != models.EntryWord {
		t.Errorf("kinds: phrase %s, word %s", kindOf(phrase), kindOf(peace))
	}
	if links := linkedTo(phrase); links[peace] != models.ReviewUnverified || links[greeting] != models.ReviewUnverified {
		t.Errorf("links: %v", links)
	}

	// A person rejects one link and sets a kind; saving again keeps both.
	_, err := db.Table(tables.PhraseWords).WhereEq("phrase_entry_id", phrase).WhereEq("word_entry_id", greeting).
		Update(ctx, db.Values{"review_status": models.ReviewRejected})
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Table(tables.Entries).WhereEq("id", peace).
		Update(ctx, db.Values{"entry_kind": models.EntryPhrase, "entry_kind_origin": models.OriginPerson})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := phrases.Save(ctx, entriesOf()); err != nil {
		t.Fatal(err)
	}
	if links := linkedTo(phrase); links[greeting] != models.ReviewRejected || links[peace] != models.ReviewUnverified {
		t.Errorf("after saving again: %v", links)
	}
	if kindOf(peace) != models.EntryPhrase {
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
	entries := headwordsOf(t, ctx)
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
