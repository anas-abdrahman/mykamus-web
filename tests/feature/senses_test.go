package feature_test

import (
	"errors"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/database/tables"
	"app/models"
	"app/modules/dictionary"
	"app/modules/dictionary/editorial"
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
	GroupingOrigin models.Origin
}

func groupingOf(t *testing.T, client *laraveltest.Client, id int64) grouping {
	t.Helper()
	found, err := db.Table(tables.Entries).
		Select("id", "hidden", "main_entry_id", "sense_position", "duplicate_of", "grouping_origin").
		WhereEq("id", id).
		First[grouping](client.Context())
	if err != nil {
		t.Fatalf("entry %d: %v", id, err)
	}
	return found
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
	err := db.Table(tables.PhraseWords).Insert(ctx, db.Values{
		"phrase_entry_id": phrase, "word_entry_id": perhiasan, "basis": models.BasisMeaning,
	})
	if err != nil {
		t.Fatal(err)
	}
	deck, err := db.Table(tables.Decks).InsertGetID(ctx, db.Values{"owner_id": adminUser.ID, "title": "Kelas"})
	if err != nil {
		t.Fatal(err)
	}
	err = db.Table(tables.DeckEntries).Insert(ctx, db.Values{"deck_id": deck, "entry_id": perhiasan, "position": 0})
	if err != nil {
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
	if !merged.Hidden || merged.DuplicateOf == nil || *merged.DuplicateOf != hiasan || merged.GroupingOrigin != models.OriginPerson {
		t.Errorf("the merged sense: %+v", merged)
	}
	record, err := dictionary.Read(ctx, hiasan)
	if err != nil || record.Content().Malay != "Hiasan; Perhiasan" {
		t.Errorf("the meanings kept: %q (%v)", record.Content().Malay, err)
	}
	published := db.Table(tables.Revisions).WhereIn("entry_id", []int64{hiasan, perhiasan}).
		WhereEq("status", models.Published).WhereNotNull("version").WhereLike("note", "Same meaning%", true)
	if rowsIn(t, ctx, published) != 2 {
		t.Error("the merge is not published for the apps")
	}
	phraseLink := db.Table(tables.PhraseWords).WhereEq("word_entry_id", hiasan).WhereEq("phrase_entry_id", phrase)
	deckEntry := db.Table(tables.DeckEntries).WhereEq("deck_id", deck).WhereEq("entry_id", hiasan)
	if rowsIn(t, ctx, phraseLink) != 1 || rowsIn(t, ctx, deckEntry) != 1 {
		t.Error("what pointed at the merged sense does not point at the sense kept")
	}
	for position, id := range []int64{hiasan, emas, ukiran} {
		if got := groupingOf(t, client, id); got.SensePosition == nil || int(*got.SensePosition) != position+1 {
			t.Errorf("sense %d is not numbered %d: %+v", id, position+1, got)
		}
	}

	// "Ukiran" is another word.
	post(t, admin, fmt.Sprintf("/admin/senses/%d/separate", ukiran), nil, 302)
	if got := groupingOf(t, client, ukiran); got.MainEntryID != nil || got.GroupingOrigin != models.OriginPerson {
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
	if rowsIn(t, ctx, db.Table(tables.AuditLog).WhereLike("action", "senses.%", true)) != 3 {
		t.Error("the decisions are not in the audit log")
	}
}

// A draft on one of the senses stops a merge before anything is published or moved.
func TestAMergeBlockedByADraftChangesNothing(t *testing.T) {
	client := open(t)
	ctx := client.Context()
	admin := client.Create(factories.User, func(u *models.User) { u.Role = models.Admin })
	ids := groupedWord(t, client, admin)
	hiasan, perhiasan := ids[0], ids[1]

	record, err := dictionary.Read(ctx, perhiasan)
	if err != nil {
		t.Fatal(err)
	}
	content := record.Content()
	content.Malay = "Perhiasan, Hiasan indah"
	if err := editorial.SaveDraft(ctx, admin, perhiasan, editorial.Correction{Content: content, Note: "work in progress"}); err != nil {
		t.Fatal(err)
	}

	if err := senses.Merge(ctx, admin, hiasan, perhiasan); !errors.Is(err, editorial.ErrHasDraft) {
		t.Fatalf("a merge over a draft: %v", err)
	}
	if got := groupingOf(t, client, perhiasan); got.Hidden || got.DuplicateOf != nil || got.GroupingOrigin == models.OriginPerson {
		t.Errorf("the sense was changed: %+v", got)
	}
	merged := db.Table(tables.Revisions).WhereLike("note", "Same meaning%", true)
	if rowsIn(t, ctx, merged) != 0 || rowsIn(t, ctx, db.Table(tables.AuditLog).WhereLike("action", "senses.%", true)) != 0 {
		t.Error("a refused merge left a trace")
	}
}
