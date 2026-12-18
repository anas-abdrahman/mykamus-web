package feature_test

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/tables"
	"app/models"
	"app/modules/dictionary"
	"app/tests"
)

// open starts the site with a few hundred words of the dictionary.
func open(t *testing.T) *laraveltest.Client {
	t.Helper()
	client := tests.New(t, laraveltest.Env(map[string]string{"APP_URL": "https://kamus.test", "ANTHROPIC_API_KEY": ""}))
	if _, err := dictionary.Import(client.Context(), "../testdata/dictionary.jsonl.gz"); err != nil {
		t.Fatal(err)
	}
	return client
}

// headwordRow is the headword of an entry.
type headwordRow struct {
	ID       int64
	Headword string
}

// headwordsOf reads the headword of every entry, in the order of their ids.
func headwordsOf(t *testing.T, ctx context.Context) []headwordRow {
	t.Helper()
	rows, err := db.Table(tables.Forms).
		Select("entry_id as id", "text as headword").
		WhereEq("kind", models.Headword).
		OrderBy("entry_id").
		Get[headwordRow](ctx)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}

// rowsIn counts the rows a query finds.
func rowsIn(t *testing.T, ctx context.Context, query *db.Query) int {
	t.Helper()
	total, err := query.Count(ctx)
	if err != nil {
		t.Fatal(err)
	}
	return total
}

func want(t *testing.T, status int, got int, body string) {
	t.Helper()
	if got != status {
		t.Fatalf("status %d, want %d: %.300s", got, status, body)
	}
}

func contains(t *testing.T, body string, texts ...string) {
	t.Helper()
	for _, text := range texts {
		if !strings.Contains(body, text) {
			t.Fatalf("%q is not in the answer: %.500s", text, body)
		}
	}
}

func decode(t *testing.T, body string) map[string]any {
	t.Helper()
	var data map[string]any
	if err := json.Unmarshal([]byte(body), &data); err != nil {
		t.Fatalf("not JSON: %.300s", body)
	}
	return data
}

var pageData = regexp.MustCompile(`(?s)<script data-page="app" type="application/json">(.*?)</script>`)

// props reads what a page was rendered with, checking that it is the expected component.
func props(t *testing.T, body, component string) map[string]any {
	t.Helper()
	found := pageData.FindStringSubmatch(body)
	if found == nil {
		t.Fatalf("no page in the answer: %.500s", body)
	}
	var page struct {
		Component string
		Props     map[string]any
	}
	if err := json.Unmarshal([]byte(found[1]), &page); err != nil {
		t.Fatal(err)
	}
	if page.Component != component {
		t.Fatalf("component %q, want %q", page.Component, component)
	}
	return page.Props
}

func list(value any) []any { found, _ := value.([]any); return found }
