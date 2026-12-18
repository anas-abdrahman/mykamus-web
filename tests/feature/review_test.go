package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/db"

	"app/database/factories"
	"app/database/tables"
	"app/models"
	"app/modules/dictionary"
)

// reviewedTables are the tables whose rows a person checks, and that a change of words undoes the check of.
var reviewedTables = []string{tables.EntryMorphology, tables.Examples}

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
		for _, table := range reviewedTables {
			_, err := db.Table(table).WhereEq("entry_id", 1).Update(ctx, db.Values{
				"review_status": models.ReviewVerified, "verified_by": checker.ID, "verified_at": time.Now(),
			})
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	status := func(table string) models.ReviewStatus {
		t.Helper()
		found, err := db.Table(table).WhereEq("entry_id", 1).Pluck[models.ReviewStatus](ctx, "review_status")
		if err != nil || len(found) != 1 {
			t.Fatalf("%s: %d rows (%v)", table, len(found), err)
		}
		return found[0]
	}

	write(func(content *models.Content) {
		content.Root = "ك ت ب"
		content.Examples = []models.Example{{Arabic: "كَتَبَ الطَّالِبُ", Malay: "Pelajar itu menulis"}}
	})
	check()

	write(func(content *models.Content) { content.WordType = "verb" })
	if got := status(tables.EntryMorphology); got != models.ReviewVerified {
		t.Errorf("an unchanged root is %s", got)
	}

	write(func(content *models.Content) {
		content.Root = "ق ر أ"
		content.Examples[0].Malay = "Pelajar itu membaca"
	})
	for _, table := range reviewedTables {
		if got := status(table); got != models.ReviewUnverified {
			t.Errorf("%s is %s after its words changed", table, got)
		}
	}
}
