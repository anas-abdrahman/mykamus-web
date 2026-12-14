package feature_test

import (
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	rules "app/community"
	"app/community/access"
	"app/community/lists"
	"app/dictionary"
	"app/tests"
)

func makeList(t *testing.T, client *laraveltest.Client, teacher *laraveltest.Client, owner int64) string {
	t.Helper()
	teacher.PostJSON("/community/lists", map[string]any{"title": "Lesson one", "description": ""})
	found, err := lists.Mine(client.Context(), owner)
	if err != nil || len(found) != 1 {
		t.Fatalf("lists: %v %v", found, err)
	}
	return found[0].Code
}

func wordsOn(t *testing.T, client *laraveltest.Client, code string) []int64 {
	t.Helper()
	list, err := lists.Find(client.Context(), code)
	if err != nil {
		t.Fatal(err)
	}
	return list.EntryIDs
}

func rowCount(t *testing.T, client *laraveltest.Client, query string) int {
	t.Helper()
	found, err := db.Select[struct{ Total int }](client.Context(), query)
	if err != nil {
		t.Fatal(err)
	}
	return found[0].Total
}

// A teacher fills a list, a class reads it from the link without an account, and nobody else can change it.
func TestATeacherSharesAWordList(t *testing.T) {
	client := openCommunity(t)
	teacher, owner := join(t, client, "cikgu")
	other, _ := join(t, client, "orang")
	code := makeList(t, client, teacher, owner)

	for _, entry := range []int64{2, 1, 2} {
		teacher.PostJSON("/community/lists/"+code+"/words", map[string]any{"entry_id": entry})
	}
	if got := wordsOn(t, client, code); len(got) != 2 || got[0] != 2 || got[1] != 1 {
		t.Fatalf("words: %v", got)
	}
	response := teacher.PostJSON("/community/lists/"+code+"/words", map[string]any{"entry_id": 999999})
	want(t, 404, response.Status, response.Body)

	response = client.NewBrowser().Get("/list/" + code)
	want(t, 200, response.Status, response.Body)
	if !strings.Contains(response.Body, "Lesson one") || strings.Contains(response.Body, "@example.test") {
		t.Fatal(response.Body)
	}
	response = client.NewBrowser().Get("/list/not-a-code")
	want(t, 404, response.Status, response.Body)

	response = other.Get("/community/lists/" + code)
	want(t, 404, response.Status, response.Body)
	other.PostJSON("/community/lists/"+code+"/words", map[string]any{"entry_id": 3})
	other.PostJSON("/community/lists/"+code+"/words/1/delete", nil)
	other.PostJSON("/community/lists/"+code+"/delete", nil)
	if got := wordsOn(t, client, code); len(got) != 2 {
		t.Fatalf("someone else changed the list: %v", got)
	}

	teacher.PostJSON("/community/lists/"+code+"/words/2/delete", nil)
	if got := wordsOn(t, client, code); len(got) != 1 || got[0] != 1 {
		t.Fatalf("words after removing: %v", got)
	}
	teacher.PostJSON("/community/lists/"+code+"/delete", nil)
	response = client.NewBrowser().Get("/list/" + code)
	want(t, 404, response.Status, response.Body)
}

func TestAReportedListIsRemovedByStaffOnly(t *testing.T) {
	client := openCommunity(t)
	teacher, owner := join(t, client, "cikgu")
	code := makeList(t, client, teacher, owner)

	response := client.NewBrowser().PostJSON("/list/"+code+"/report", map[string]any{"reason": "spam"})
	want(t, 201, response.Status, response.Body)
	// A report alone hides nothing, and the owner is not a moderator.
	teacher.PostJSON("/community/lists/"+code+"/remove", nil)
	response = client.NewBrowser().Get("/list/" + code)
	want(t, 200, response.Status, response.Body)

	staff := rules.Viewer{ID: owner, Permissions: []string{rules.Moderate}}
	found, err := lists.Reported(client.Context(), staff)
	if err != nil || len(found) != 1 || found[0].Reports != "spam" {
		t.Fatalf("reported: %v %v", found, err)
	}
	if err := lists.Remove(client.Context(), staff, code); err != nil {
		t.Fatal(err)
	}
	response = client.NewBrowser().Get("/list/" + code)
	want(t, 404, response.Status, response.Body)
}

func TestListsNeedTheTermsAndGoWithTheAccount(t *testing.T) {
	client := openCommunity(t)
	user, err := access.Create(client.Context(), access.Registration{
		Name: "baru", Handle: "baru", Email: "baru@example.test", Password: "a-long-password",
	})
	if err != nil {
		t.Fatal(err)
	}
	client.NewBrowser().ActingAs(&user).PostJSON("/community/lists", map[string]any{"title": "Too soon"})
	if total := rowCount(t, client, "SELECT count(*) AS total FROM learning.decks"); total != 0 {
		t.Fatalf("a list was made before agreeing to the terms: %d", total)
	}

	teacher, owner := join(t, client, "cikgu")
	code := makeList(t, client, teacher, owner)
	teacher.PostJSON("/community/lists/"+code+"/words", map[string]any{"entry_id": 1})
	if err := access.Delete(client.Context(), owner, false); err != nil {
		t.Fatal(err)
	}
	if total := rowCount(t, client, "SELECT count(*) AS total FROM learning.decks"); total != 0 {
		t.Fatalf("lists left after deleting the account: %d", total)
	}
}

// openOnly is the site with the two switches set as given.
func openOnly(t *testing.T, community, teacherLists string) *laraveltest.Client {
	t.Helper()
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL": "https://kamus.test", "ANTHROPIC_API_KEY": "",
		"COMMUNITY_ENABLED": community, "TEACHER_LISTS_ENABLED": teacherLists,
	}))
	if _, err := dictionary.Import(client.Context(), "../testdata/dictionary.jsonl.gz"); err != nil {
		t.Fatal(err)
	}
	return client
}

// Opening word lists for teachers must not open suggestions, votes or the community API.
func TestTeacherListsOpenWithoutTheCommunity(t *testing.T) {
	client := openOnly(t, "false", "true")
	teacher, owner := join(t, client, "cikgu")
	code := makeList(t, client, teacher, owner)
	teacher.PostJSON("/community/lists/"+code+"/words", map[string]any{"entry_id": 1})

	for _, path := range []string{"/community/lists", "/community/lists/" + code, "/community/terms", "/list/" + code} {
		response := teacher.Get(path)
		want(t, 200, response.Status, path)
	}
	response := client.NewBrowser().Get("/community/login")
	want(t, 200, response.Status, response.Body)

	for _, path := range []string{"/community", "/community/words/1/suggest", "/api/v1/community/questions"} {
		response := teacher.Get(path)
		want(t, 404, response.Status, path)
	}
	for _, path := range []string{
		"/community/words/1/suggest", "/community/words/1/lock", "/community/suggestions/1/vote",
		"/community/suggestions/1/approve", "/community/suggestions/1/report", "/community/suspend",
	} {
		response := teacher.PostJSON(path, map[string]any{"arabic": "x", "agree": true})
		want(t, 404, response.Status, path)
	}
	if total := rowCount(t, client, "SELECT count(*) AS total FROM community.corrections"); total != 0 {
		t.Fatalf("a suggestion was made while the community is closed: %d", total)
	}
	response = client.Get("/api/v1/words/1/related")
	want(t, 200, response.Status, response.Body)
	if strings.Contains(response.Body, "suggest_url") {
		t.Fatal("the app is told where to suggest while the community is closed")
	}
}

func TestTheCommunityOpensWithoutTeacherLists(t *testing.T) {
	client := openOnly(t, "true", "false")
	member, _ := join(t, client, "ahli")

	response := member.Get("/community")
	want(t, 200, response.Status, response.Body)
	response = member.PostJSON("/community/lists", map[string]any{"title": "Closed"})
	want(t, 404, response.Status, response.Body)
	for _, path := range []string{"/community/lists", "/list/00000000-0000-0000-0000-000000000000"} {
		response := member.Get(path)
		want(t, 404, response.Status, path)
	}
}

func TestEverythingIsClosedByDefault(t *testing.T) {
	client := tests.New(t)
	for _, path := range []string{
		"/community", "/community/login", "/community/terms", "/community/lists",
		"/list/00000000-0000-0000-0000-000000000000",
	} {
		response := client.Get(path)
		want(t, 404, response.Status, path)
	}
}
