package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/laraveltest"

	"app/models"
	"app/modules/dictionary/editorial"
	"app/services"
)

// publishWord adds a word to the dictionary as an admin would, and returns its id.
func publishWord(t *testing.T, client *laraveltest.Client, admin models.User, arabic, malay string) int64 {
	t.Helper()
	ctx := client.Context()
	id, err := editorial.AddWord(ctx, admin, editorial.Correction{
		Content: models.Content{Arabic: arabic, Malay: malay, English: "test"},
	})
	if err != nil {
		t.Fatal(err)
	}
	revisionID, found, err := editorial.OpenRevisionOf(ctx, id)
	if err != nil || !found {
		t.Fatalf("no draft for %s: %v", arabic, err)
	}
	if err := editorial.Publish(ctx, admin, revisionID); err != nil {
		t.Fatal(err)
	}
	return id
}

func headwordOf(t *testing.T, client *laraveltest.Client, id int64) string {
	t.Helper()
	words, err := services.From(client.Context()).Dictionary.Current(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	entry := words.Find(id)
	if entry == nil {
		t.Fatalf("no entry %d", id)
	}
	return entry.Arabic
}

func hasDraft(t *testing.T, client *laraveltest.Client, id int64) bool {
	t.Helper()
	_, found, err := editorial.OpenRevisionOf(client.Context(), id)
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestAnAdminChoosesTheBabOfAVerb(t *testing.T) {
	client := open(t)
	admin := newAccount(client, models.Admin)
	// Verbs that give their present teach the model; verbs that give their past alone wait for a choice.
	for _, headword := range []string{"كَتَبَ - يَكْتُبُ", "نَصَرَ - يَنْصُرُ", "قَتَلَ - يَقْتُلُ", "ضَرَبَ - يَضْرِبُ",
		"جَلَسَ - يَجْلِسُ", "فَتَحَ - يَفْتَحُ"} {
		publishWord(t, client, admin, headword, "kata kerja")
	}
	thank := publishWord(t, client, admin, "شَكَرَ", "berterima kasih")
	help := publishWord(t, client, admin, "نَجَدَ", "menolong")
	good := publishWord(t, client, admin, "حَسُنَ", "menjadi baik")
	written := publishWord(t, client, admin, "رَكَضَ - يَرْكُضُ", "berlari")

	browser := client.NewBrowser().ActingAs(&admin)
	page := browser.Get("/admin/bab?source=model")
	want(t, 200, page.Status, page.Body)
	found := false
	for _, line := range list(props(t, page.Body, "admin/Bab")["lines"]) {
		row := line.(map[string]any)
		if int64(row["id"].(float64)) == thank {
			found = true
			if choices := list(row["choices"]); len(choices) != 2 {
				t.Errorf("شَكَرَ has %d choices", len(choices))
			}
		}
	}
	if !found {
		t.Error("شَكَرَ is not listed for review")
	}

	// A user may neither see the list nor choose.
	user := newAccount(client, models.Learner)
	learner := client.NewBrowser().ActingAs(&user).WithoutRedirects()
	want(t, 403, learner.Get("/admin/bab").Status, "")
	refused := learner.PostJSON(fmt.Sprintf("/admin/bab/%d", thank), map[string]any{"vowel": "damma"})
	want(t, 403, refused.Status, refused.Body)
	if hasDraft(t, client, thank) {
		t.Fatal("a user's choice was saved")
	}

	// Saving makes a draft; the dictionary shows nothing new until it is published.
	saved := browser.PostJSON(fmt.Sprintf("/admin/bab/%d", thank), map[string]any{"vowel": "damma"})
	if saved.Status >= 400 {
		t.Fatalf("saving: %d %s", saved.Status, saved.Body)
	}
	if !hasDraft(t, client, thank) || headwordOf(t, client, thank) != "شَكَرَ" {
		t.Errorf("draft %v, headword %s", hasDraft(t, client, thank), headwordOf(t, client, thank))
	}
	// A second choice does not write over the draft that waits.
	browser.PostJSON(fmt.Sprintf("/admin/bab/%d", thank), map[string]any{"vowel": "kasra", "publish": true})
	if headwordOf(t, client, thank) != "شَكَرَ" {
		t.Errorf("the waiting draft was overwritten: %s", headwordOf(t, client, thank))
	}

	// Publishing writes the present into the entry at once.
	browser.PostJSON(fmt.Sprintf("/admin/bab/%d", help), map[string]any{"vowel": "damma", "publish": true})
	if got := headwordOf(t, client, help); got != "نَجَدَ - يَنْجُدُ" {
		t.Errorf("published headword %s", got)
	}
	// The list is worked out again for the new dictionary: the published verb is gone from it, the draft is marked.
	again := browser.Get("/admin/bab?source=model")
	want(t, 200, again.Status, again.Body)
	for _, line := range list(props(t, again.Body, "admin/Bab")["lines"]) {
		row := line.(map[string]any)
		id := int64(row["id"].(float64))
		if id == help {
			t.Error("a published verb is still listed")
		}
		if id == thank && row["has_draft"] != true {
			t.Error("the verb with a draft is not marked")
		}
	}

	// A present the rules do not allow, or an entry that already gives its present, changes nothing.
	browser.PostJSON(fmt.Sprintf("/admin/bab/%d", good), map[string]any{"vowel": "fatha", "publish": true})
	if hasDraft(t, client, good) || headwordOf(t, client, good) != "حَسُنَ" {
		t.Errorf("حَسُنَ took a present the rules do not allow: %s", headwordOf(t, client, good))
	}
	browser.PostJSON(fmt.Sprintf("/admin/bab/%d", written), map[string]any{"vowel": "kasra", "publish": true})
	if hasDraft(t, client, written) || headwordOf(t, client, written) != "رَكَضَ - يَرْكُضُ" {
		t.Errorf("an entry that gives its present was changed: %s", headwordOf(t, client, written))
	}
	invalid := browser.PostJSON(fmt.Sprintf("/admin/bab/%d", good), map[string]any{"vowel": "sukun"})
	if invalid.Status < 400 {
		t.Errorf("an unknown vowel was accepted: %d", invalid.Status)
	}
}

// An admin sees the verbs whose entries the rules refuse for how they are written, each under its kind.
func TestAnAdminSeesTheEntriesTheRulesRefuse(t *testing.T) {
	client := open(t)
	admin := newAccount(client, models.Admin)
	wrongMarks := publishWord(t, client, admin, "كَادَ - يَكِادُ", "nyaris")
	twoForms := publishWord(t, client, admin, "آثَرَ", "mengutamakan")
	lacksVowel := publishWord(t, client, admin, "دَحَضَ - يَدْحضُ", "menyangkal")

	browser := client.NewBrowser().ActingAs(&admin)
	idsOn := func(kind string) map[int64]bool {
		page := browser.Get("/admin/tasrif?kind=" + kind)
		want(t, 200, page.Status, page.Body)
		ids := map[int64]bool{}
		for _, line := range list(props(t, page.Body, "admin/TasrifProblems")["lines"]) {
			ids[int64(line.(map[string]any)["id"].(float64))] = true
		}
		return ids
	}
	if !idsOn("baris")[wrongMarks] || !idsOn("dua-wazan")[twoForms] {
		t.Error("an entry is missing from its list")
	}
	if idsOn("baris")[lacksVowel] {
		t.Error("a present without its bab vowel belongs on the bab screen, not with wrong marks")
	}
	// It goes to the bab screen instead.
	found := false
	for _, source := range []string{"kamus", "kaedah", "model"} {
		page := browser.Get("/admin/bab?source=" + source)
		for _, line := range list(props(t, page.Body, "admin/Bab")["lines"]) {
			if int64(line.(map[string]any)["id"].(float64)) == lacksVowel {
				found = true
			}
		}
	}
	if !found {
		t.Error("the verb whose present lacks its bab vowel is not on the bab screen")
	}
}
