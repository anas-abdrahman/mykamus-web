package feature_test

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/models"
	"app/modules/dictionary"
	"app/modules/linguistics/arabic/sarf"
	"app/tests"
)

// firstOf finds the first word whose headword the rules read as a verb, and the first they refuse.
func firstOf(t *testing.T, client *laraveltest.Client) (verb, other string) {
	t.Helper()
	rows, err := db.Select[struct {
		EntryID int64
		Text    string
	}](client.Context(), "SELECT entry_id, text FROM lexicon.forms WHERE kind = 'headword' ORDER BY entry_id")
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		_, err := sarf.Parse(row.Text)
		if err == nil && verb == "" {
			verb = slugOf(t, client, row.EntryID)
		}
		if err != nil && other == "" {
			other = slugOf(t, client, row.EntryID)
		}
		if verb != "" && other != "" {
			return verb, other
		}
	}
	t.Fatal("the sample dictionary has no verb the rules read")
	return "", ""
}

func slugOf(t *testing.T, client *laraveltest.Client, id int64) string {
	t.Helper()
	return decode(t, client.Get(fmt.Sprintf("/api/v1/words/%d", id)).Body)["slug"].(string)
}

func tasrifOn(t *testing.T, client *laraveltest.Client, slug string) map[string]any {
	t.Helper()
	page := client.Get("/word/" + slug)
	want(t, 200, page.Status, page.Body)
	found, _ := props(t, page.Body, "Word")["tasrif"].(map[string]any)
	return found
}

// apiTasrifPath is where the API gives the tasrif of the word a slug names.
func apiTasrifPath(slug string) string {
	id, _, _ := strings.Cut(slug, "-")
	return "/api/v1/words/" + id + "/tasrif"
}

func TestTasrifIsShownOnlyWhenSwitchedOn(t *testing.T) {
	client := open(t)
	verb, _ := firstOf(t, client)
	if got := tasrifOn(t, client, verb); got != nil {
		t.Errorf("tasrif shown while switched off: %v", got)
	}
	if response := client.Get(apiTasrifPath(verb)); response.Status != 404 {
		t.Errorf("the API gave tasrif while switched off: %d", response.Status)
	}
}

func TestTasrifOfAVerb(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TASRIF_ENABLED": "true", "ANTHROPIC_API_KEY": ""}))
	if _, err := dictionary.Import(client.Context(), "../testdata/dictionary.jsonl.gz"); err != nil {
		t.Fatal(err)
	}
	verb, other := firstOf(t, client)

	table := tasrifOn(t, client, verb)
	if table == nil {
		t.Fatalf("no tasrif for %s", verb)
	}
	if past, present := list(table["past"]), list(table["present"]); len(past) != 14 || len(present) != 14 {
		t.Errorf("%d past and %d present forms", len(past), len(present))
	}
	if imperative := list(table["imperative"]); len(imperative) != 6 {
		t.Errorf("%d imperative forms", len(imperative))
	}
	if subjunctive, jussive, prohibition := list(table["subjunctive"]), list(table["jussive"]), list(table["prohibition"]); len(subjunctive) != 14 || len(jussive) != 14 || len(prohibition) != 6 {
		t.Errorf("%d subjunctive, %d jussive and %d prohibition forms", len(subjunctive), len(jussive), len(prohibition))
	}
	if notes := list(table["notes"]); len(notes) < 4 {
		t.Errorf("%d notes", len(notes))
	}
	if form := table["form"].(float64); form != 7 && len(list(table["passive_past"])) != 14 {
		t.Errorf("%d passive past forms", len(list(table["passive_past"])))
	}
	if table["root"] == "" || table["active"] == "" {
		t.Errorf("root or participle missing: %v", table)
	}
	if got := tasrifOn(t, client, other); got != nil {
		t.Errorf("tasrif shown for %s, which is not a verb the rules read: %v", other, got)
	}

	// The API gives the same table, and says no teacher has checked it yet.
	response := client.Get(apiTasrifPath(verb))
	want(t, 200, response.Status, response.Body)
	answer := decode(t, response.Body)
	fromAPI, _ := answer["tasrif"].(map[string]any)
	if answer["checked_by_teacher"] != false || fromAPI == nil || len(list(fromAPI["past"])) != 14 ||
		fromAPI["root"] != table["root"] {
		t.Errorf("API tasrif: %.300s", response.Body)
	}
	if response := client.Get(apiTasrifPath(other)); response.Status != 404 {
		t.Errorf("the API gave tasrif for %s: %d", other, response.Status)
	}
	if response := client.Get("/api/v1/words/999999999/tasrif"); response.Status != 404 {
		t.Errorf("unknown word: %d", response.Status)
	}
}

// A reader's form is answered with its verb, only while tasrif is switched on.
func TestAWrittenFormIsFoundOnlyWhenSwitchedOn(t *testing.T) {
	off := open(t)
	if response := off.Get("/api/v1/forms?query=" + url.QueryEscape("يَكْتُبُونَ")); response.Status != 404 {
		t.Errorf("forms while switched off: %d", response.Status)
	}
	client := tests.New(t, laraveltest.Env(map[string]string{"TASRIF_ENABLED": "true", "ANTHROPIC_API_KEY": ""}))
	admin := newAccount(client, models.Admin)
	id := publishWord(t, client, admin, "تَعَلَّمَ - يَتَعَلَّمُ", "belajar")

	response := client.Get("/api/v1/forms?query=" + url.QueryEscape("تَعَلَّمْتُمْ"))
	want(t, 200, response.Status, response.Body)
	results := list(decode(t, response.Body)["results"])
	if len(results) == 0 {
		t.Fatalf("nothing found: %s", response.Body)
	}
	first := results[0].(map[string]any)
	if int64(first["entry_id"].(float64)) != id || first["kind"] != "madi" || first["pronoun"] != "أَنْتُمْ" {
		t.Errorf("found %v", first)
	}
	if response := client.Get("/api/v1/forms"); response.Status != 422 {
		t.Errorf("no query: %d", response.Status)
	}
}

// A word's page lists the words of its root once the index is built, only while tasrif is switched on.
func TestAWordPageListsItsRootFamily(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"TASRIF_ENABLED": "true", "ANTHROPIC_API_KEY": ""}))
	admin := newAccount(client, models.Admin)
	verb := publishWord(t, client, admin, "كَتَبَ - يَكْتُبُ", "menulis")
	writer := publishWord(t, client, admin, "كَاتِب", "penulis")

	page := "/word/" + slugOf(t, client, writer)
	var family map[string]any
	// The index is built in the background: the first pages go on without it.
	for range 100 {
		response := client.Get(page)
		want(t, 200, response.Status, response.Body)
		if family, _ = props(t, response.Body, "Word")["family"].(map[string]any); family != nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if family == nil {
		t.Fatal("no family after ten seconds")
	}
	if family["root"] != "ك ت ب" {
		t.Errorf("root %v", family["root"])
	}
	found := false
	for _, member := range list(family["members"]) {
		word := member.(map[string]any)["word"].(map[string]any)
		if int64(word["id"].(float64)) == verb {
			found = true
		}
	}
	if !found {
		t.Errorf("the verb is not in the family: %v", family["members"])
	}

}

func TestNoRootFamilyWhileTasrifIsOff(t *testing.T) {
	client := open(t)
	admin := newAccount(client, models.Admin)
	publishWord(t, client, admin, "كَتَبَ - يَكْتُبُ", "menulis")
	writer := publishWord(t, client, admin, "كَاتِب", "penulis")
	for range 3 {
		if got := props(t, client.Get("/word/"+slugOf(t, client, writer)).Body, "Word")["family"]; got != nil {
			t.Errorf("family while switched off: %v", got)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
