package feature_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/relations"
)

const malayMeanings = "SELECT entry_id, lower(text) AS text FROM translation.translations WHERE language_code = 'ms'"

// Words that merely share a translation are never shown as related; only what a person verified is.
func TestOnlyVerifiedRelationsAreShown(t *testing.T) {
	client := open(t)
	ctx := client.Context()
	staff := client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })

	// Two words that share a Malay meaning, and a third.
	shared, err := db.Select[struct{ First, Second int64 }](ctx, `SELECT a.entry_id AS first, b.entry_id AS second
FROM (`+malayMeanings+`) a JOIN (`+malayMeanings+`) b ON a.text = b.text AND a.entry_id < b.entry_id ORDER BY 1, 2 LIMIT 1`)
	if err != nil || len(shared) == 0 {
		t.Fatalf("no two words share a meaning: %v", err)
	}
	first, second := shared[0].First, shared[0].Second
	third := first + 1
	if third == second {
		third++
	}

	related := func(id int64) []string {
		t.Helper()
		response := client.Get(fmt.Sprintf("/api/v1/words/%d/related", id))
		want(t, 200, response.Status, response.Body)
		found := []string{}
		for _, one := range list(decode(t, response.Body)["results"]) {
			result := one.(map[string]any)
			found = append(found, fmt.Sprintf("%s %v", result["relation"], result["word"].(map[string]any)["id"]))
		}
		return found
	}

	if got := related(first); len(got) != 0 {
		t.Fatalf("a shared translation counted as a relation: %v", got)
	}

	// Recorded but not yet verified: still not shown.
	if _, err := db.Exec(ctx, "INSERT INTO semantics.relations (from_entry_id, to_entry_id, type_code, origin) VALUES (?, ?, 'synonym', 'ai')",
		first, second); err != nil {
		t.Fatal(err)
	}
	if got := related(first); len(got) != 0 {
		t.Fatalf("an unverified relation was shown: %v", got)
	}

	// The third word is the feminine of the first.
	if err := relations.Add(ctx, staff, third, first, "feminine_of"); err != nil {
		t.Fatal(err)
	}
	if got := related(first); !slices.Equal(got, []string{fmt.Sprintf("feminine %d", third)}) {
		t.Errorf("first: %v", got)
	}
	if got := related(third); !slices.Equal(got, []string{fmt.Sprintf("masculine %d", first)}) {
		t.Errorf("third: %v", got)
	}

	// Verifying the recorded synonym shows it from both sides.
	if err := relations.Add(ctx, staff, first, second, "synonym"); err != nil {
		t.Fatal(err)
	}
	if got := related(second); !slices.Equal(got, []string{fmt.Sprintf("synonym %d", first)}) {
		t.Errorf("second: %v", got)
	}

	word := decode(t, client.Get(fmt.Sprintf("/api/v1/words/%d", first)).Body)
	page := client.Get("/word/" + word["slug"].(string))
	want(t, 200, page.Status, page.Body)
	if got := list(props(t, page.Body, "Word")["related"]); len(got) != 2 {
		t.Errorf("the page lists %d related words", len(got))
	}
	if strings.Contains(page.Body, `"similar"`) {
		t.Error("the page still lists words by shared translation")
	}
}

// The admin page records a relation; a teacher, who cannot edit the dictionary, cannot.
func TestAdminAddsARelation(t *testing.T) {
	client := open(t)
	add := map[string]any{"type": "plural_of", "to": 2}

	refused := staff(client, models.Teacher).PostJSON("/admin/entries/1/relations", add)
	want(t, 403, refused.Status, refused.Body)

	saved := staff(client, models.Admin).PostJSON("/admin/entries/1/relations", add)
	want(t, 200, saved.Status, saved.Body)
	links, err := relations.Of(client.Context(), 2)
	if err != nil || len(links) != 1 || links[0].Relation != "plural" || links[0].EntryID != 1 {
		t.Fatalf("relations of 2: %+v (%v)", links, err)
	}

	gone := staff(client, models.Admin).PostJSON(fmt.Sprintf("/admin/relations/%d/delete", links[0].ID), map[string]any{})
	want(t, 200, gone.Status, gone.Body)
	if links, err := relations.Of(client.Context(), 2); err != nil || len(links) != 0 {
		t.Fatalf("still related: %+v (%v)", links, err)
	}
}
