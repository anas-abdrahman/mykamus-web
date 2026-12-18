package feature_test

import (
	"fmt"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/database/tables"
	"app/models"
	rules "app/modules/community"
	"app/modules/community/access"
	"app/modules/community/corrections"
	"app/modules/dictionary"
	"app/tests"
)

func openCommunity(t *testing.T) *laraveltest.Client {
	t.Helper()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL": "https://kamus.test", "COMMUNITY_ENABLED": "true", "WORD_LISTS_ENABLED": "true", "ANTHROPIC_API_KEY": "",
	}))
	if _, err := dictionary.Import(client.Context(), "../testdata/dictionary.jsonl.gz"); err != nil {
		t.Fatal(err)
	}
	return client
}

// join makes a member and returns a browser signed in as them.
func join(t *testing.T, client *laraveltest.Client, handle string) (*laraveltest.Client, int64) {
	t.Helper()
	user, err := access.Create(client.Context(), access.Registration{
		Name: handle, Handle: handle, Email: handle + "@example.test", Password: "a-long-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := access.Accept(client.Context(), rules.Viewer{ID: user.ID}); err != nil {
		t.Fatal(err)
	}
	return client.NewBrowser().ActingAs(&user), user.ID
}

func statusOf(t *testing.T, client *laraveltest.Client, id int64) models.CorrectionStatus {
	t.Helper()
	status, err := db.Table(tables.Corrections).WhereEq("id", id).Value[models.CorrectionStatus](client.Context(), "status")
	if err != nil {
		t.Fatalf("suggestion %d: %v", id, err)
	}
	return status
}

func malayOf(t *testing.T, client *laraveltest.Client, entry int64) string {
	t.Helper()
	response := client.Get(fmt.Sprintf("/api/v1/words/%d", entry))
	want(t, 200, response.Status, response.Body)
	return decode(t, response.Body)["malay"].(string)
}

// suggest sends a new Malay meaning for entry 1 and returns the suggestion's id, or 0 when it was refused.
func suggest(t *testing.T, client, browser *laraveltest.Client, entry int64, malay string) int64 {
	t.Helper()
	current, err := corrections.Current(client.Context(), entry)
	if err != nil {
		t.Fatal(err)
	}
	browser.PostJSON(fmt.Sprintf("/community/words/%d/suggest", entry), map[string]any{
		"arabic": current.Arabic, "malay": malay, "english": current.English,
		"word_type": current.WordType, "root": current.Root, "plural": current.Plural, "note": "Checked a book",
	})
	found, err := db.Table(tables.Corrections).WhereEq("entry_id", entry).WhereEq("status", models.CorrectionPending).
		OrderByDesc("id").Pluck[int64](client.Context(), "id")
	if err != nil {
		t.Fatal(err)
	}
	if len(found) == 0 {
		return 0
	}
	return found[0]
}

func vote(browser *laraveltest.Client, id int64, agree bool) *webtest.Response {
	return browser.PostJSON(fmt.Sprintf("/community/suggestions/%d/vote", id), map[string]any{"agree": agree})
}

// crowd makes new members and has each of them vote the same way.
func crowd(t *testing.T, client *laraveltest.Client, name string, size int, id int64, agree bool) {
	t.Helper()
	for voter := range size {
		browser, _ := join(t, client, fmt.Sprintf("%s_%d", name, voter))
		response := vote(browser, id, agree)
		want(t, 200, response.Status, response.Body)
	}
}

func adminOf(client *laraveltest.Client) *laraveltest.Client { return staff(client, models.Admin) }

// However many agree, the suggestion only waits: the dictionary changes when an admin approves it.
func TestVotesNeverPublish(t *testing.T) {
	client := openCommunity(t)
	before := malayOf(t, client, 1)
	author, _ := join(t, client, "author_one")

	id := suggest(t, client, author, 1, "Makna baharu")
	if id == 0 {
		t.Fatal("the suggestion was not kept")
	}
	crowd(t, client, "for", 3*corrections.SupportedAt, id, true)

	if got := statusOf(t, client, id); got != models.CorrectionPending {
		t.Fatalf("votes decided it: %s", got)
	}
	if got := malayOf(t, client, 1); got != before {
		t.Fatalf("votes changed the dictionary: %q", got)
	}
	contains(t, client.Get("/api/v1/changes?after=0").Body, `"results":[]`)

	approved := adminOf(client).PostJSON(fmt.Sprintf("/community/suggestions/%d/approve", id), map[string]any{})
	want(t, 200, approved.Status, approved.Body)
	if statusOf(t, client, id) != models.CorrectionApproved || malayOf(t, client, 1) != "Makna baharu" {
		t.Fatalf("not published by the admin: %s, %q", statusOf(t, client, id), malayOf(t, client, 1))
	}
	contains(t, client.Get("/api/v1/changes?after=0").Body, "Makna baharu")

	undone := adminOf(client).PostJSON(fmt.Sprintf("/community/suggestions/%d/undo", id), map[string]any{})
	want(t, 200, undone.Status, undone.Body)
	if statusOf(t, client, id) != models.CorrectionUndone || malayOf(t, client, 1) != before {
		t.Fatalf("not undone: %s, %q", statusOf(t, client, id), malayOf(t, client, 1))
	}
}

// A member whose vote counts double still publishes nothing.
func TestTrustedVotesNeverPublish(t *testing.T) {
	client := openCommunity(t)
	before := malayOf(t, client, 1)
	author, _ := join(t, client, "author_trusted")
	id := suggest(t, client, author, 1, "Makna dipercayai")

	for voter := range corrections.SupportedAt {
		browser, userID := join(t, client, fmt.Sprintf("trusted_%d", voter))
		for range 5 { // five approved suggestions make a member trusted
			err := db.Table(tables.Corrections).Insert(client.Context(), db.Values{
				"entry_id": 2, "author_id": userID, "content": db.NewJSON(map[string]any{}),
				"previous": db.NewJSON(map[string]any{}), "status": models.CorrectionApproved,
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		vote(browser, id, true)
	}

	if statusOf(t, client, id) != models.CorrectionPending || malayOf(t, client, 1) != before {
		t.Fatalf("trusted votes decided: %s, %q", statusOf(t, client, id), malayOf(t, client, 1))
	}
}

// Permission to moderate is not permission to publish into the dictionary.
func TestOnlyAnAdminDecidesASuggestion(t *testing.T) {
	client := openCommunity(t)
	before := malayOf(t, client, 1)
	author, _ := join(t, client, "author_two")
	id := suggest(t, client, author, 1, "Makna lain")
	approve := fmt.Sprintf("/community/suggestions/%d/approve", id)

	refused := author.PostJSON(approve, map[string]any{})
	want(t, 403, refused.Status, refused.Body)

	moderator, moderatorID := join(t, client, "moderator_one")
	setRole(t, client, moderatorID, models.Moderator)
	for _, action := range []string{"approve", "reject", "undo"} {
		refused := moderator.PostJSON(fmt.Sprintf("/community/suggestions/%d/%s", id, action), map[string]any{})
		want(t, 403, refused.Status, refused.Body)
	}
	if statusOf(t, client, id) != models.CorrectionPending || malayOf(t, client, 1) != before {
		t.Fatalf("decided without an admin: %s", statusOf(t, client, id))
	}
}

// Votes against flag a suggestion; rejecting it is the admin's decision. The votes order what waits.
func TestVotesOnlyRankWhatWaits(t *testing.T) {
	client := openCommunity(t)
	author, _ := join(t, client, "author_rank")
	other, _ := join(t, client, "author_rank_two")
	liked := suggest(t, client, author, 1, "Disokong")
	disliked := suggest(t, client, other, 2, "Dibantah")
	crowd(t, client, "liked", 1, liked, true)
	crowd(t, client, "disliked", -corrections.DisputedAt+1, disliked, false)

	if got := statusOf(t, client, disliked); got != models.CorrectionPending {
		t.Fatalf("votes rejected it: %s", got)
	}
	items := list(props(t, client.NewBrowser().Get("/community").Body, "community/Index")["items"])
	if len(items) != 2 || items[0].(map[string]any)["id"] != float64(liked) {
		t.Fatalf("not ordered by votes: %v", items)
	}

	rejected := adminOf(client).PostJSON(fmt.Sprintf("/community/suggestions/%d/reject", disliked), map[string]any{})
	want(t, 200, rejected.Status, rejected.Body)
	if statusOf(t, client, disliked) != models.CorrectionRejected {
		t.Fatal("the admin could not reject it")
	}
}

func TestALockedWordTakesNoSuggestions(t *testing.T) {
	client := openCommunity(t)
	author, _ := join(t, client, "author_three")
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })
	client.NewBrowser().ActingAs(&admin).PostJSON("/community/words/1/lock", map[string]any{"locked": true})

	if id := suggest(t, client, author, 1, "Cuba juga"); id != 0 {
		t.Fatal("a locked word took a suggestion")
	}
}

// A suggestion written against how a word used to read is not published over the newer text.
func TestAnOutdatedSuggestionIsNotPublished(t *testing.T) {
	client := openCommunity(t)
	first, _ := join(t, client, "first_one")
	second, _ := join(t, client, "second_one")
	a := suggest(t, client, first, 1, "Versi pertama")
	b := suggest(t, client, second, 1, "Versi kedua")

	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })
	staff := client.NewBrowser().ActingAs(&admin)
	staff.PostJSON(fmt.Sprintf("/community/suggestions/%d/approve", a), map[string]any{})
	staff.PostJSON(fmt.Sprintf("/community/suggestions/%d/approve", b), map[string]any{})

	if statusOf(t, client, b) != models.CorrectionOutdated || malayOf(t, client, 1) != "Versi pertama" {
		t.Fatalf("%s, %q", statusOf(t, client, b), malayOf(t, client, 1))
	}
}

func TestCommunityPages(t *testing.T) {
	client := openCommunity(t)
	visitor := client.NewBrowser()
	page := visitor.Get("/community")
	want(t, 200, page.Status, page.Body)
	props(t, page.Body, "community/Index")

	// A visitor who wants to suggest is asked to sign in.
	asked := visitor.Get("/community/words/1/suggest")
	want(t, 200, asked.Status, asked.Body)
	props(t, asked.Body, "community/Login")

	member, _ := join(t, client, "page_member")
	form := member.Get("/community/words/1/suggest")
	want(t, 200, form.Status, form.Body)
	props(t, form.Body, "community/Suggest")

	// A member is not staff.
	if got := member.Get("/admin"); got.Status != 403 {
		t.Errorf("a member saw the admin pages: %d", got.Status)
	}
}

// The message after sending a suggestion is shown, and the list's tab does not stand in its place.
func TestTheThanksIsShownOnTheList(t *testing.T) {
	client := openCommunity(t)
	member, _ := join(t, client, "thanked_one")
	current, err := corrections.Current(client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	sent := member.PostJSON("/community/words/1/suggest", map[string]any{
		"arabic": current.Arabic, "malay": "Makna lain", "english": current.English,
	})
	shown := props(t, sent.Body, "community/Index")
	if shown["status"] != "Thank you. An admin will check your suggestion." || shown["tab"] != "pending" {
		t.Errorf("status %v, tab %v", shown["status"], shown["tab"])
	}
}

// The app is told where to suggest a correction only while the community is open.
func TestTheAppLearnsWhereToSuggest(t *testing.T) {
	client := openCommunity(t)
	contains(t, client.Get("/api/v1/words/1/related").Body, "/community/words/1/suggest")
}

func TestCommunityIsClosedByDefault(t *testing.T) {
	client := open(t)
	if body := client.Get("/api/v1/words/1/related").Body; strings.Contains(body, "suggest_url") {
		t.Errorf("a closed community offers suggestions: %s", body)
	}
	for _, path := range []string{"/community", "/community/login"} {
		if response := client.Get(path); response.Status != 404 {
			t.Errorf("%s answered %d", path, response.Status)
		}
	}
}
