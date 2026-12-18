package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
)

// These rules are kept by the code, not by the database, so a change that breaks them fails here.

// An entry has at most one correction waiting: writing again changes that draft, and a reviewed text that changes is
// a draft again.
func TestAnEntryHasOneOpenDraft(t *testing.T) {
	client := open(t)
	admin := staff(client, models.Admin)

	post(t, admin, "/admin/entries/1/revision", correction("Pertama"), 302)
	first := onlyRevision(t, client)
	post(t, admin, step(first, "review"), nil, 302)
	post(t, admin, "/admin/entries/1/revision", correction("Kedua"), 302)

	second := onlyRevision(t, client)
	if second.ID != first.ID || second.Content.Malay != "Kedua" || second.Status != models.Draft {
		t.Errorf("open revision = #%d %q %s, want #%d \"Kedua\" draft", second.ID, second.Content.Malay, second.Status,
			first.ID)
	}
}

// A member has at most one suggestion waiting for each word.
func TestAMemberHasOneSuggestionWaitingPerWord(t *testing.T) {
	client := openCommunity(t)
	member, memberID := join(t, client, "member_one")
	suggest(t, client, member, 1, "Makna pertama")

	refused := member.PostJSON("/community/words/1/suggest", map[string]any{"arabic": "كِتَاب", "malay": "Makna kedua"})
	want(t, 422, refused.Status, refused.Body)
	contains(t, refused.Body, "You already have a suggestion waiting for this word.")

	waiting, err := db.Table(tables.Corrections).WhereEq("author_id", memberID).WhereEq("status", models.CorrectionPending).
		Count(client.Context())
	if err != nil || waiting != 1 {
		t.Errorf("%d suggestions waiting (%v), want 1", waiting, err)
	}
}
