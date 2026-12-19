package feature_test

import (
	"context"
	"fmt"
	"testing"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
	"app/modules/grammar"
)

// A teacher adds a sentence with the engine's i'rab as a draft; it reaches learners only after two teachers approve
// it, and a correction or a rejection takes it back.
func TestTeachersPublishASentenceOfNahwu(t *testing.T) {
	client := open(t)
	ctx := client.Context()
	first, second := newAccount(client, models.Admin), newAccount(client, models.Admin)
	teacher := client.NewBrowser().ActingAs(&first).WithoutRedirects()

	added := teacher.PostJSON("/admin/grammar", map[string]any{
		"text": "ذَهَبَ الطَّالِبُ إِلَى الْمَسْجِدِ", "translation_ms": "Pelajar itu pergi ke masjid",
		"level": 2, "source": models.SourceTeacher,
	})
	if added.Status >= 400 {
		t.Fatalf("adding: %d %s", added.Status, added.Body)
	}
	id, err := db.Table(tables.Sentences).OrderByDesc("id").Value[int64](ctx, "id")
	if err != nil {
		t.Fatal(err)
	}
	sentence, err := grammar.Find(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if len(sentence.Words) != 4 || sentence.ReviewStatus != models.ReviewUnverified {
		t.Fatalf("%d words, status %s", len(sentence.Words), sentence.ReviewStatus)
	}
	for _, word := range sentence.Words {
		if word.Origin != models.OriginRule {
			t.Errorf("%s: origin %s, want the engine's draft", word.Text, word.Origin)
		}
	}
	if sentence.Words[1].Role != models.RoleFail || sentence.Words[3].Role != models.RoleMajrur {
		t.Errorf("the engine read %s and %s", sentence.Words[1].Role, sentence.Words[3].Role)
	}

	page := teacher.Get(fmt.Sprintf("/admin/grammar/%d", id))
	want(t, 200, page.Status, page.Body)
	options := props(t, page.Body, "admin/GrammarSentence")["options"].(map[string]any)
	if len(list(options["roles"])) != len(models.GrammarRoles()) {
		t.Errorf("the roles to pick from: %v", options["roles"])
	}

	// Learners see nothing yet; one approval is not enough.
	public := fmt.Sprintf("/nahwu/%d", id)
	want(t, 404, client.Get(public).Status, "")
	review := fmt.Sprintf("/admin/grammar/%d/review", id)
	teacher.PostJSON(review, map[string]any{"decision": models.DecisionApprove})
	if status := sentenceStatusOf(t, ctx, id); status != models.ReviewUnverified {
		t.Fatalf("after one approval: %s", status)
	}
	// The same teacher approving again still counts once.
	teacher.PostJSON(review, map[string]any{"decision": models.DecisionApprove})
	if status := sentenceStatusOf(t, ctx, id); status != models.ReviewUnverified {
		t.Fatalf("one teacher approved twice: %s", status)
	}
	client.NewBrowser().ActingAs(&second).PostJSON(review, map[string]any{"decision": models.DecisionApprove})
	if status := sentenceStatusOf(t, ctx, id); status != models.ReviewVerified {
		t.Fatalf("after two approvals: %s", status)
	}
	shown := client.Get(public)
	want(t, 200, shown.Status, shown.Body)
	words := list(props(t, shown.Body, "NahwuSentence")["words"])
	names := words[1].(map[string]any)["names"].(map[string]any)
	if names["role"].(map[string]any)["malay"] != "Fa'il" || names["reason"] == "" {
		t.Errorf("the learner reads %v", names)
	}
	listed := client.Get("/nahwu?level=2")
	want(t, 200, listed.Status, listed.Body)
	if len(list(props(t, listed.Body, "Nahwu")["sentences"])) != 1 {
		t.Error("the published sentence is not listed at its level")
	}

	// A teacher's correction clears the approvals and takes the sentence back from learners.
	corrected := teacher.PostJSON(fmt.Sprintf("/admin/grammar/%d/irab", id), map[string]any{"words": []map[string]any{{
		"position": 2, "word_type": models.WordIsm, "role": models.RoleFail, "state": models.CaseMarfu,
		"sign": models.SignDamma, "sign_kind": models.SignWritten, "irab_text": "فَاعِلٌ مَرْفُوعٌ",
	}}})
	if corrected.Status >= 400 {
		t.Fatalf("correcting: %d %s", corrected.Status, corrected.Body)
	}
	sentence, err = grammar.Find(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if sentence.ReviewStatus != models.ReviewUnverified || sentence.Approvals != 0 ||
		sentence.Words[1].Origin != models.OriginPerson || sentence.Words[1].SignKind != models.SignWritten {
		t.Errorf("after the correction: %s, %d approvals, %+v", sentence.ReviewStatus, sentence.Approvals,
			sentence.Words[1])
	}
	want(t, 404, client.Get(public).Status, "")

	// A rejection sends it back.
	teacher.PostJSON(review, map[string]any{"decision": models.DecisionReject, "note": "Semak semula."})
	if status := sentenceStatusOf(t, ctx, id); status != models.ReviewRejected {
		t.Errorf("after a rejection: %s", status)
	}

	// What a form may not hold is refused.
	for name, form := range map[string]map[string]any{
		"a level past the last": {"text": "زَيْدٌ قَائِمٌ", "translation_ms": "Zaid berdiri",
			"level": models.LastGrammarLevel + 1, "source": models.SourceTeacher},
		"no translation": {"text": "زَيْدٌ قَائِمٌ", "level": 1, "source": models.SourceTeacher},
	} {
		if refused := teacher.PostJSON("/admin/grammar", form); refused.Status < 400 {
			t.Errorf("%s was accepted: %d", name, refused.Status)
		}
	}
	if refused := teacher.PostJSON(review, map[string]any{"decision": "maybe"}); refused.Status < 400 {
		t.Errorf("an unknown decision was accepted: %d", refused.Status)
	}

	// A learner may neither add nor review.
	user := newAccount(client, models.Learner)
	learner := client.NewBrowser().ActingAs(&user).WithoutRedirects()
	want(t, 403, learner.PostJSON(review, map[string]any{"decision": models.DecisionApprove}).Status, "")
}

// sentenceStatusOf is the review status of a sentence.
func sentenceStatusOf(t *testing.T, ctx context.Context, id int64) models.ReviewStatus {
	t.Helper()
	status, err := db.Table(tables.Sentences).WhereEq("id", id).Value[models.ReviewStatus](ctx, "review_status")
	if err != nil {
		t.Fatal(err)
	}
	return status
}
