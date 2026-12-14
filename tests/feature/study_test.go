package feature_test

import (
	"encoding/json"
	"testing"

	"go.laravel.com/laraveltest"

	"app/modules/community/access"
	"app/modules/learning/progress"
)

// sendStudy posts the browser's records as the study page does.
func sendStudy(t *testing.T, browser *laraveltest.Client, records map[string]any) {
	t.Helper()
	encoded, err := json.Marshal(records)
	if err != nil {
		t.Fatal(err)
	}
	response := browser.PostJSON("/community/study", map[string]any{"records": string(encoded)})
	if response.Status >= 400 {
		t.Fatalf("sync: %d %.300s", response.Status, response.Body)
	}
}

func keptBox(t *testing.T, client *laraveltest.Client, userID int64) map[string]int {
	t.Helper()
	kept, err := progress.StudyRecordsOf(client.Context(), userID)
	if err != nil {
		t.Fatal(err)
	}
	boxes := map[string]int{}
	for _, one := range kept {
		boxes[progress.StudyKey(one.EntryID, one.Skill)] = one.Box
	}
	return boxes
}

// A learner who chooses to keeps their practice in their account; the newer answer wins, and nobody else sees it.
func TestALearnerKeepsTheirPracticeInTheirAccount(t *testing.T) {
	client := openCommunity(t)
	learner, learnerID := join(t, client, "pelajar")
	other, otherID := join(t, client, "lain")

	record := func(box int, at int64) map[string]any {
		return map[string]any{"box": box, "due": 20000, "recalls": 1, "counted": 20000, "at": at}
	}
	sendStudy(t, learner, map[string]any{
		"1:meaning": record(2, 1000), "2:spelling": record(1, 1000),
		"999999999:meaning": record(1, 1000), "1:singing": record(1, 1000), "not a key": record(1, 1000),
		"2:meaning": map[string]any{"box": 9, "due": 1, "recalls": 0, "counted": 0},
	})
	if got := keptBox(t, client, learnerID); len(got) != 2 || got["1:meaning"] != 2 || got["2:spelling"] != 1 {
		t.Fatalf("kept: %v", got)
	}

	// An older copy, from another browser, does not undo a newer answer; a newer one does.
	sendStudy(t, learner, map[string]any{"1:meaning": record(5, 500)})
	if got := keptBox(t, client, learnerID)["1:meaning"]; got != 2 {
		t.Errorf("an older answer replaced a newer one: box %d", got)
	}
	sendStudy(t, learner, map[string]any{"1:meaning": record(3, 2000)})
	if got := keptBox(t, client, learnerID)["1:meaning"]; got != 3 {
		t.Errorf("a newer answer was not kept: box %d", got)
	}

	page := learner.Get("/community/study")
	want(t, 200, page.Status, page.Body)
	shown, _ := props(t, page.Body, "community/Study")["records"].(map[string]any)
	if len(shown) != 2 || shown["1:meaning"] == nil {
		t.Errorf("the page shows %v", shown)
	}
	if got := keptBox(t, client, otherID); len(got) != 0 {
		t.Errorf("another account sees %v", got)
	}
	otherPage := other.Get("/community/study")
	if shown, _ := props(t, otherPage.Body, "community/Study")["records"].(map[string]any); len(shown) != 0 {
		t.Errorf("another account's page shows %v", shown)
	}

	if response := client.NewBrowser().WithoutRedirects().Get("/community/study"); response.Status != 302 {
		t.Errorf("a visitor got %d, want to be sent to sign in", response.Status)
	}

	if err := access.Delete(client.Context(), learnerID, false); err != nil {
		t.Fatal(err)
	}
	if got := keptBox(t, client, learnerID); len(got) != 0 {
		t.Errorf("a deleted account still keeps %v", got)
	}
}
