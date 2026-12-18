package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/modules/dictionary"
)

// A person's check of a root or an example holds only for the words they checked.
func TestChangedWordsAreCheckedAgain(t *testing.T) {
	client := open(t)
	ctx := client.Context()
	checker := client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })

	write := func(change func(content *models.Content)) {
		t.Helper()
		record, err := dictionary.Read(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		content := record.Content()
		change(&content)
		if err := dictionary.Write(ctx, record, content); err != nil {
			t.Fatal(err)
		}
	}
	check := func() {
		t.Helper()
		for _, table := range []string{"morphology.entry_morphology", "corpus.examples"} {
			if _, err := db.Exec(ctx, "UPDATE "+table+
				" SET review_status = 'verified', verified_by = ?, verified_at = now() WHERE entry_id = 1", checker.ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	status := func(table string) string {
		t.Helper()
		rows, err := db.Select[struct{ ReviewStatus string }](ctx,
			"SELECT review_status FROM "+table+" WHERE entry_id = 1")
		if err != nil || len(rows) != 1 {
			t.Fatalf("%s: %d rows (%v)", table, len(rows), err)
		}
		return rows[0].ReviewStatus
	}

	write(func(content *models.Content) {
		content.Root = "ك ت ب"
		content.Examples = []models.Example{{Arabic: "كَتَبَ الطَّالِبُ", Malay: "Pelajar itu menulis"}}
	})
	check()

	write(func(content *models.Content) { content.WordType = "verb" })
	if got := status("morphology.entry_morphology"); got != "verified" {
		t.Errorf("an unchanged root is %s", got)
	}

	write(func(content *models.Content) {
		content.Root = "ق ر أ"
		content.Examples[0].Malay = "Pelajar itu membaca"
	})
	for _, table := range []string{"morphology.entry_morphology", "corpus.examples"} {
		if got := status(table); got != "unverified" {
			t.Errorf("%s is %s after its words changed", table, got)
		}
	}
}
