package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/modules/dictionary"
	"app/modules/dictionary/senses"
	"app/services"
)

// groupedWord publishes four entries of one headword, as the first dictionary wrote the senses of a word, and groups
// them as the rules do. It returns their ids in order.
func groupedWord(t *testing.T, client *laraveltest.Client, admin models.User) []int64 {
	t.Helper()
	ctx := client.Context()
	meanings := []string{"Hiasan", "Hiasan, Perhiasan", "Emas", "Ukiran"}
	ids := make([]int64, len(meanings))
	entries := make([]senses.Entry, len(meanings))
	for index, malay := range meanings {
		ids[index] = publishWord(t, client, admin, "زُخْرُف", malay)
		entries[index] = senses.Entry{ID: ids[index], Headword: "زُخْرُف", Malay: malay}
	}
	if _, err := senses.Save(ctx, senses.Groups(entries), nil); err != nil {
		t.Fatal(err)
	}
	if err := services.From(ctx).Dictionary.Refresh(ctx); err != nil {
		t.Fatal(err)
	}
	return ids
}

type grouping struct {
	ID             int64
	Hidden         bool
	MainEntryID    *int64
	SensePosition  *int64
	DuplicateOf    *int64
	GroupingOrigin string
}

func groupingOf(t *testing.T, client *laraveltest.Client, id int64) grouping {
	t.Helper()
	rows, err := db.Select[struct {
		Hidden         bool
		Main           int64
		Position       int64
		Duplicate      int64
		GroupingOrigin string
	}](client.Context(), `SELECT hidden, coalesce(main_entry_id, 0) AS main, coalesce(sense_position, 0) AS position,
coalesce(duplicate_of, 0) AS duplicate, grouping_origin FROM lexicon.entries WHERE id = ?`, id)
	if err != nil || len(rows) != 1 {
		t.Fatalf("entry %d: %v", id, err)
	}
	row := rows[0]
	found := grouping{ID: id, Hidden: row.Hidden, GroupingOrigin: row.GroupingOrigin}
	if row.Main != 0 {
		found.MainEntryID, found.SensePosition = &row.Main, &row.Position
	}
	if row.Duplicate != 0 {
		found.DuplicateOf = &row.Duplicate
	}
	return found
}

func senseRows(t *testing.T, client *laraveltest.Client, query string, arguments ...any) int {
	t.Helper()
	rows, err := db.Select[struct{ Total int }](client.Context(), query, arguments...)
	if err != nil {
		t.Fatal(err)
	}
	return rows[0].Total
}

// An admin merges a meaning written twice, takes out an entry that is another word, and keeps the rest; each is a
// person's decision the rules leave alone, and the merge is published.
func TestAnAdminReviewsRepeatedMeanings(t *testing.T) {
	client := open(t)
	ctx := client.Context()
	adminUser := client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })
	admin := client.NewBrowser().ActingAs(&adminUser)
	ids := groupedWord(t, client, adminUser)
	hiasan, perhiasan, emas, ukiran := ids[0], ids[1], ids[2], ids[3]

	// What points at the sense merged away: a phrase built on it and a word list.
	phrase := publishWord(t, client, adminUser, "زُخْرُفُ الكَلَام", "Hiasan kata")
	if _, err := db.Exec(ctx, `INSERT INTO lexicon.phrase_words (phrase_entry_id, word_entry_id, basis)
VALUES (?, ?, 'meaning')`, phrase, perhiasan); err != nil {
		t.Fatal(err)
	}
	deck := senseRows(t, client, `INSERT INTO learning.decks (owner_id, title) VALUES (?, 'Kelas') RETURNING id AS total`,
		adminUser.ID)
	if _, err := db.Exec(ctx, "INSERT INTO learning.deck_entries (deck_id, entry_id, position) VALUES (?, ?, 0)",
		deck, perhiasan); err != nil {
		t.Fatal(err)
	}

	// Every sense also means "test" in English, so their meanings overlap.
	page := props(t, admin.Get("/admin/senses?kind=overlapping").Body, "admin/Senses")
	if groups := list(page["groups"]); len(groups) != 1 || len(list(groups[0].(map[string]any)["senses"])) != 4 {
		t.Fatalf("the word does not wait for review: %v", page["groups"])
	}

	learner := client.Create(factories.User, func(u *models.User) { u.Role = models.Learner })
	post(t, client.NewBrowser().ActingAs(&learner), fmt.Sprintf("/admin/senses/%d/keep", hiasan), nil, 403)

	// Merge "Hiasan, Perhiasan" into "Hiasan".
	post(t, admin, fmt.Sprintf("/admin/senses/%d/merge", perhiasan), url.Values{"into": {fmt.Sprint(hiasan)}}, 302)
	merged := groupingOf(t, client, perhiasan)
	if !merged.Hidden || merged.DuplicateOf == nil || *merged.DuplicateOf != hiasan || merged.GroupingOrigin != "person" {
		t.Errorf("the merged sense: %+v", merged)
	}
	record, err := dictionary.Read(ctx, hiasan)
	if err != nil || record.Content().Malay != "Hiasan; Perhiasan" {
		t.Errorf("the meanings kept: %q (%v)", record.Content().Malay, err)
	}
	if senseRows(t, client, `SELECT count(*) AS total FROM knowledge.revisions WHERE entry_id IN (?, ?)
AND status = 'published' AND version IS NOT NULL AND note LIKE 'Same meaning%'`, hiasan, perhiasan) != 2 {
		t.Error("the merge is not published for the apps")
	}
	if senseRows(t, client, "SELECT count(*) AS total FROM lexicon.phrase_words WHERE word_entry_id = ? AND phrase_entry_id = ?",
		hiasan, phrase) != 1 ||
		senseRows(t, client, "SELECT count(*) AS total FROM learning.deck_entries WHERE deck_id = ? AND entry_id = ?", deck, hiasan) != 1 {
		t.Error("what pointed at the merged sense does not point at the sense kept")
	}
	for position, id := range []int64{hiasan, emas, ukiran} {
		if got := groupingOf(t, client, id); got.SensePosition == nil || int(*got.SensePosition) != position+1 {
			t.Errorf("sense %d is not numbered %d: %+v", id, position+1, got)
		}
	}

	// "Ukiran" is another word.
	post(t, admin, fmt.Sprintf("/admin/senses/%d/separate", ukiran), nil, 302)
	if got := groupingOf(t, client, ukiran); got.MainEntryID != nil || got.GroupingOrigin != "person" {
		t.Errorf("the entry taken out: %+v", got)
	}

	// The rest stay apart, and the word leaves the queue.
	post(t, admin, fmt.Sprintf("/admin/senses/%d/keep", hiasan), nil, 302)
	for _, kind := range []string{"overlapping", "mixed", "distinct"} {
		if groups := list(props(t, admin.Get("/admin/senses?kind="+kind).Body, "admin/Senses")["groups"]); len(groups) != 0 {
			t.Errorf("%s still lists %v", kind, groups)
		}
	}

	// The rules, run again, leave every decision as it was.
	all := []senses.Entry{}
	for _, id := range []int64{hiasan, emas, ukiran} {
		all = append(all, senses.Entry{ID: id, Headword: "زُخْرُف", Malay: "x"})
	}
	if _, err := senses.Save(ctx, senses.Groups(all), map[int64]bool{hiasan: true, emas: true, ukiran: true}); err != nil {
		t.Fatal(err)
	}
	if got := groupingOf(t, client, ukiran); got.MainEntryID != nil {
		t.Errorf("the rules grouped the entry again: %+v", got)
	}
	if got := groupingOf(t, client, perhiasan); !got.Hidden {
		t.Errorf("the rules showed the merged sense again: %+v", got)
	}
	if senseRows(t, client, "SELECT count(*) AS total FROM moderation.audit_log WHERE action LIKE 'senses.%'") != 3 {
		t.Error("the decisions are not in the audit log")
	}
}
