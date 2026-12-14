package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/modules/community/access"
)

// listed is how many suggestions a browser sees on a tab of the community page.
func listed(t *testing.T, browser *laraveltest.Client, tab string) int {
	t.Helper()
	response := browser.Get("/community?status=" + tab)
	want(t, 200, response.Status, response.Body)
	return len(list(props(t, response.Body, "community/Index")["items"]))
}

func count(t *testing.T, client *laraveltest.Client, query string, args ...any) int {
	t.Helper()
	rows, err := db.Select[struct{ Total int }](client.Context(), query, args...)
	if err != nil {
		t.Fatal(err)
	}
	return rows[0].Total
}

func report(browser *laraveltest.Client, id int64) {
	browser.PostJSON(fmt.Sprintf("/community/suggestions/%d/report", id), map[string]any{"reason": "abuse"})
}

func TestNobodyWritesBeforeAgreeingToTheTerms(t *testing.T) {
	client := openCommunity(t)
	user, err := access.Create(client.Context(), access.Registration{
		Name: "New", Handle: "brand_new", Email: "brand_new@example.test", Password: "a-long-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	browser := client.NewBrowser().ActingAs(&user)

	if id := suggest(t, client, browser, 1, "Belum setuju"); id != 0 {
		t.Fatal("a suggestion was taken before the terms were agreed")
	}
	agreed := browser.PostJSON("/community/terms", map[string]any{})
	want(t, 200, agreed.Status, agreed.Body)
	if id := suggest(t, client, browser, 1, "Sudah setuju"); id == 0 {
		t.Fatal("no suggestion after agreeing")
	}
}

// A report hides the suggestion from the reporter; three hide it from everyone until staff look.
func TestReportedSuggestionsAreHidden(t *testing.T) {
	client := openCommunity(t)
	author, _ := join(t, client, "rude_author")
	id := suggest(t, client, author, 1, "Sesuatu yang tidak elok")
	bystander, _ := join(t, client, "bystander")

	first, _ := join(t, client, "reporter_one")
	report(first, id)
	report(first, id)
	if listed(t, first, "pending") != 0 || listed(t, bystander, "pending") != 1 {
		t.Fatal("one report should hide it from the reporter only")
	}
	for _, handle := range []string{"reporter_two", "reporter_three"} {
		browser, _ := join(t, client, handle)
		report(browser, id)
	}
	if listed(t, bystander, "pending") != 0 {
		t.Fatal("three reports did not hide it")
	}
	// A hidden suggestion takes no more votes.
	vote(bystander, id, true)
	if got := count(t, client, "SELECT count(*) AS total FROM community.correction_votes"); got != 0 {
		t.Fatalf("%d votes on a hidden suggestion", got)
	}

	// Members cannot do what staff do.
	refused := bystander.PostJSON(fmt.Sprintf("/community/suggestions/%d/dismiss", id), map[string]any{})
	want(t, 403, refused.Status, refused.Body)
	// A member asking for the staff's list gets the ordinary one.
	if tab := props(t, bystander.Get("/community?status=reported").Body, "community/Index")["tab"]; tab != "pending" {
		t.Errorf("a member opened the tab %v", tab)
	}

	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })
	staff := client.NewBrowser().ActingAs(&admin)
	if listed(t, staff, "reported") != 1 {
		t.Fatal("staff do not see the report")
	}
	staff.PostJSON(fmt.Sprintf("/community/suggestions/%d/dismiss", id), map[string]any{})
	if listed(t, bystander, "pending") != 1 || listed(t, staff, "reported") != 0 {
		t.Fatal("dismissing did not bring it back")
	}

	staff.PostJSON(fmt.Sprintf("/community/suggestions/%d/remove", id), map[string]any{})
	if listed(t, bystander, "rejected") != 0 || statusOf(t, client, id) != "rejected" {
		t.Fatal("removing did not take it away")
	}
}

func TestBlockingAndSuspending(t *testing.T) {
	client := openCommunity(t)
	author, _ := join(t, client, "noisy_author")
	id := suggest(t, client, author, 1, "Bising")
	reader, _ := join(t, client, "quiet_reader")

	reader.PostJSON(fmt.Sprintf("/community/suggestions/%d/block", id), map[string]any{})
	if listed(t, reader, "pending") != 0 {
		t.Fatal("a blocked author is still shown")
	}
	reader.PostJSON("/community/unblock", map[string]any{"handle": "noisy_author"})
	if listed(t, reader, "pending") != 1 {
		t.Fatal("unblocking did not bring them back")
	}

	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })
	client.NewBrowser().ActingAs(&admin).PostJSON("/community/suspend", map[string]any{"handle": "noisy_author"})
	if other := suggest(t, client, author, 2, "Lagi"); other != 0 {
		t.Fatal("a suspended member still writes")
	}
}
