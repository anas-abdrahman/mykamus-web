package feature_test

import (
	"net/url"
	"strconv"
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/database/repository"
	"app/models"
)

// staff returns a browser signed in as a new member of staff.
func staff(client *laraveltest.Client, role models.Role) *laraveltest.Client {
	user := client.Create(factories.User, func(u *models.User) { u.Role = role })
	return client.NewBrowser().ActingAs(&user)
}

func correction(malay string) url.Values {
	return url.Values{"arabic": {"كِتَاب"}, "malay": {malay}, "english": {"Test word"}}
}

func onlyRevision(t *testing.T, client *laraveltest.Client) models.EntryRevision {
	t.Helper()
	rows, err := repository.Queries(client.Context()).ListOpenRevisions(client.Context(), 10)
	if err != nil || len(rows) != 1 {
		t.Fatalf("want one open revision, got %d (%v)", len(rows), err)
	}
	revision, err := repository.Revision(rows[0])
	if err != nil {
		t.Fatal(err)
	}
	return revision
}

func step(revision models.EntryRevision, action string) string {
	return "/admin/revisions/" + strconv.FormatInt(revision.ID, 10) + "/" + action
}

// post sends a form and checks the status before any redirect is followed.
func post(t *testing.T, browser *laraveltest.Client, path string, form url.Values, status int) {
	t.Helper()
	if form == nil {
		form = url.Values{}
	}
	response := browser.WithoutRedirects().Post(path, form)
	want(t, status, response.Status, response.Body)
}

func TestLogin(t *testing.T) {
	client := open(t)

	client.WithoutRedirects().Get("/admin").AssertRedirect("/admin/login")
	post(t, client, "/admin/entries/1/revision", correction("x"), 302)
	if who, signedIn := props(t, client.Get("/admin/login").Body, "admin/Login")["staff"]; signedIn {
		t.Errorf("the sign-in page says someone is signed in: %v", who)
	}

	user := client.Create(factories.User)
	visitor := client.NewBrowser()
	wrong := url.Values{"email": {user.Email}, "password": {"wrong"}}
	contains(t, visitor.From("/admin/login").Post("/admin/login", wrong).Body, "E-mel atau kata laluan salah.")
	visitor.Post("/admin/login", url.Values{"email": {user.Email}, "password": {"password"}}).AssertAuthenticatedAs(&user)

	attacker := client.NewBrowser()
	for range 5 {
		attacker.From("/admin/login").Post("/admin/login", wrong)
	}
	blocked := attacker.From("/admin/login").Post("/admin/login", url.Values{"email": {user.Email}, "password": {"password"}})
	contains(t, blocked.Body, "Terlalu banyak percubaan.")
}

func TestDraftReachesNobodyUntilPublished(t *testing.T) {
	client := open(t)
	admin := staff(client, models.Admin)
	before := decode(t, client.Get("/api/v1/words/1").Body)

	post(t, admin, "/admin/entries/1/revision", correction("Perkataan ujian"), 302)
	if decode(t, client.Get("/api/v1/words/1").Body)["malay"] != before["malay"] {
		t.Error("a draft is public")
	}
	contains(t, client.Get("/api/v1/changes").Body, `"results":[]`)

	post(t, admin, step(onlyRevision(t, client), "publish"), nil, 302)
	if decode(t, client.Get("/api/v1/words/1").Body)["malay"] != "Perkataan ujian" {
		t.Error("the publication is not public")
	}
	changes := decode(t, client.Get("/api/v1/changes").Body)
	first := list(changes["results"])[0].(map[string]any)
	if changes["version"] != 1.0 || first["id"] != 1.0 || first["reviewed"] != false {
		t.Errorf("changes = %v", changes)
	}
	contains(t, client.Get("/api/v1/changes?after=1").Body, `"results":[]`)

	// The history keeps how the entry was.
	rows, err := repository.Queries(client.Context()).ListEntryRevisions(client.Context(), 1)
	if err != nil {
		t.Fatal(err)
	}
	history, err := repository.Revisions(rows)
	if err != nil || len(history) != 2 || history[1].Version != nil || history[1].Content.Malay != before["malay"] {
		t.Errorf("history = %+v (%v)", history, err)
	}
}

func TestHiddenEntryDisappears(t *testing.T) {
	client := open(t)
	admin := staff(client, models.Admin)

	form := correction("")
	form.Set("hidden", "1")
	post(t, admin, "/admin/entries/2/revision", form, 302)
	post(t, admin, step(onlyRevision(t, client), "publish"), nil, 302)
	want(t, 404, client.Get("/api/v1/words/2").Status, "")
}

func TestOnlyAdminWritesAndPublishes(t *testing.T) {
	client := open(t)
	admin, user := staff(client, models.Admin), staff(client, models.Learner)

	post(t, user, "/admin/entries/1/revision", correction("Satu"), 403)
	post(t, user, "/admin/entries", correction("Satu"), 403)
	post(t, admin, "/admin/entries/1/revision", correction("Satu"), 302)
	revision := onlyRevision(t, client)

	for _, action := range []string{"review", "publish", "discard"} {
		post(t, user, step(revision, action), nil, 403)
	}
	want(t, 403, user.Get("/admin/export").Status, "")
	post(t, admin, step(revision, "review"), nil, 302)
	if onlyRevision(t, client).ReviewerID == nil {
		t.Error("the review is not recorded")
	}

	// Changed words have not been checked, so the review is dropped.
	post(t, admin, "/admin/entries/1/revision", correction("Dua"), 302)
	if changed := onlyRevision(t, client); changed.Status != models.Draft || changed.ReviewerID != nil || changed.Content.Malay != "Dua" {
		t.Errorf("revision = %+v", changed)
	}
}

func TestInvalidWords(t *testing.T) {
	client := open(t)
	admin := staff(client, models.Admin)

	contains(t, admin.From("/admin/new").Post("/admin/entries", url.Values{"arabic": {" "}}).Body,
		"Perkataan Arab diperlukan.")
}

func TestNewWord(t *testing.T) {
	client := open(t)
	admin := staff(client, models.Admin)
	before := decode(t, client.Get("/api/v1/stats").Body)["entries"].(float64)

	post(t, admin, "/admin/entries", correction("Perkataan baharu"), 302)
	revision := onlyRevision(t, client)
	id := strconv.FormatInt(revision.EntryID, 10)
	want(t, 200, admin.Get("/admin/entries/"+id).Status, "")
	post(t, admin, step(revision, "publish"), nil, 302)

	if decode(t, client.Get("/api/v1/words/"+id).Body)["malay"] != "Perkataan baharu" {
		t.Error("the new word is not public")
	}
	if decode(t, client.Get("/api/v1/stats").Body)["entries"].(float64) != before+1 {
		t.Error("the count did not grow")
	}
}

func TestDiscardingANewWordRemovesIt(t *testing.T) {
	client := open(t)
	admin := staff(client, models.Admin)

	post(t, admin, "/admin/entries", correction("Sementara"), 302)
	revision := onlyRevision(t, client)
	post(t, admin, step(revision, "discard"), nil, 302)
	want(t, 404, admin.Get("/admin/entries/"+strconv.FormatInt(revision.EntryID, 10)).Status, "")
}

func TestAdminPages(t *testing.T) {
	client := open(t)
	admin := staff(client, models.Admin)

	entries := admin.Get("/admin?query=kitab&language=ms")
	page := props(t, entries.Body, "admin/Entries")
	if who, _ := page["staff"].(map[string]any); who["can_edit"] != true || len(list(page["results"])) != 26 {
		t.Errorf("entries = %v", page["staff"])
	}
	if entries.Header.Get("Cache-Control") != "no-store" {
		t.Error("an admin page may be kept")
	}
	contains(t, entries.Body, "noindex, nofollow")

	props(t, admin.Get("/admin/new").Body, "admin/Entry")
	props(t, admin.Get("/admin/entries/1").Body, "admin/Entry")
	want(t, 404, admin.Get("/admin/entries/999999").Status, "")
	export := admin.Get("/admin/export")
	want(t, 200, export.Status, export.Body)
	contains(t, export.Header.Get("Content-Disposition"), "mykamus-corrections.json")

	post(t, admin, "/admin/logout", nil, 302)
}
