package admin

import (
	"errors"
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/modules/grammar"
	"app/modules/linguistics/arabic/nahwu"
	"app/services"
)

// sentencesPerList is how many sentences the teachers' list shows at once.
const sentencesPerList = 50

// grammarStatuses are the lists of the teachers' screen, the sentences waiting for review first.
var grammarStatuses = []models.ReviewStatus{models.ReviewUnverified, models.ReviewVerified, models.ReviewRejected}

// SentenceForm is a sentence a teacher adds.
type SentenceForm struct {
	Text          string                `json:"text"`
	TranslationMs string                `json:"translation_ms"`
	TranslationEn string                `json:"translation_en"`
	Level         int                   `json:"level"`
	Source        models.SentenceSource `json:"source"`
}

// Rules says what the form must hold.
func (f *SentenceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Text, rule.Required.Message("The Arabic sentence is needed."), rule.Max(500).Message(tooLong)),
		rule.Field(&f.TranslationMs,
			rule.Required.Message("The Malay translation is needed."), rule.Max(1000).Message(tooLong)),
		rule.Field(&f.TranslationEn, rule.Max(1000).Message(tooLong)),
		rule.Field(&f.Level, rule.Required, rule.Between(models.FirstGrammarLevel, models.LastGrammarLevel).
			Message("Choose a level from "+strconv.Itoa(models.FirstGrammarLevel)+" to "+
				strconv.Itoa(models.LastGrammarLevel)+".")),
		rule.Field(&f.Source, rule.Required, rule.In(models.SentenceSources()...).Message("Unknown source.")),
	)
}

// IrabForm is a teacher's i'rab of every part of a sentence.
type IrabForm struct {
	Words []WordIrabForm `json:"words"`
}

// Rules says what the form must hold.
func (f *IrabForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Words, rule.Required.Message("The sentence has no words.")))
}

// WordIrabForm is the i'rab of one part of a sentence.
type WordIrabForm struct {
	Position int                    `json:"position"`
	WordType models.GrammarWordType `json:"word_type"`
	Role     models.GrammarRole     `json:"role"`
	State    models.CaseState       `json:"state"`
	Sign     models.CaseSign        `json:"sign"`
	SignKind models.SignKind        `json:"sign_kind"`
	IrabText string                 `json:"irab_text"`
}

// Rules says what the form must hold.
func (f *WordIrabForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Position, rule.Required, rule.Min(1)),
		rule.Field(&f.WordType, rule.Required, rule.In(models.GrammarWordTypes()...).Message("Unknown word type.")),
		rule.Field(&f.Role, rule.In(models.GrammarRoles()...).Message("Unknown role.")),
		rule.Field(&f.State, rule.In(models.CaseStates()...).Message("Unknown case.")),
		rule.Field(&f.Sign, rule.In(models.CaseSigns()...).Message("Unknown sign.")),
		rule.Field(&f.SignKind, rule.In(models.SignKinds()...).Message("Unknown kind of sign.")),
		rule.Field(&f.IrabText, rule.Max(1000).Message(tooLong)),
	)
}

// ReviewForm is what a teacher decides of a sentence's i'rab.
type ReviewForm struct {
	Decision models.ReviewDecision `json:"decision"`
	Note     string                `json:"note"`
}

// Rules says what the form must hold.
func (f *ReviewForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Decision, rule.Required, rule.In(models.ReviewDecisions()...).Message("Unknown decision.")),
		rule.Field(&f.Note, rule.Max(1000).Message(tooLong)),
	)
}

// Grammar lists the sentences of nahwu in a review status, with the form to add one.
func Grammar(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReviewGrammar()); err != nil {
		return web.Fail(err)
	}
	status := models.ReviewStatus(r.URL.Query().Get("status"))
	if !slices.Contains(grammarStatuses, status) {
		status = grammarStatuses[0]
	}
	found, err := grammar.List(r, status, 0, sentencesPerList)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Nahwu"})
	return inertia.Render("admin/Grammar", inertia.Props{
		"status": status, "statuses": grammarStatuses, "sentences": found, "sources": models.SentenceSources(),
		"first_level": models.FirstGrammarLevel, "last_level": models.LastGrammarLevel,
		"approvals_to_publish": models.ApprovalsToPublish,
	})
}

// AddSentence keeps a sentence a teacher wrote, with the engine's i'rab as a draft, and opens it for checking.
func AddSentence(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReviewGrammar()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[SentenceForm]()
	if err != nil {
		return web.Fail(err)
	}
	suggest, failed := nahwuEngine(r)
	if failed != nil {
		return failed
	}
	id, err := grammar.Create(r, grammar.NewSentence{
		Text: form.Text, TranslationMs: form.TranslationMs, TranslationEn: form.TranslationEn, Level: form.Level,
		Source: form.Source,
	}, *models.CurrentUser(r), suggest)
	switch {
	case errors.Is(err, grammar.ErrEmptySentence):
		inertia.Flash(r, "toast", err.Error())
		return web.Back()
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "Sentence added. Check the i'rab the engine suggested.")
	return web.Redirect("/admin/grammar/" + strconv.FormatInt(id, 10))
}

// GrammarSentence shows a sentence with the i'rab of its words, what the engine notes of them and the reviews.
func GrammarSentence(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReviewGrammar()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	sentence, err := grammar.Find(r, id)
	if err != nil {
		return web.Fail(err)
	}
	reviews, err := grammar.Reviews(r, id)
	if err != nil {
		return web.Fail(err)
	}
	suggest, failed := nahwuEngine(r)
	if failed != nil {
		return failed
	}
	head.Merge(r, head.Head{Title: "Nahwu sentence"})
	return inertia.Render("admin/GrammarSentence", inertia.Props{
		"sentence": sentence, "reviews": reviews, "notes": grammar.Explanations(suggest, sentence.Text),
		"options": nahwu.AllOptions(), "approvals_to_publish": models.ApprovalsToPublish,
		"reviewer_id": models.CurrentUser(r).ID,
	})
}

// SaveSentenceIrab keeps a teacher's i'rab of a sentence, which then waits for review again.
func SaveSentenceIrab(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReviewGrammar()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[IrabForm]()
	if err != nil {
		return web.Fail(err)
	}
	words := make([]grammar.WordIrab, len(form.Words))
	for index, word := range form.Words {
		words[index] = grammar.WordIrab(word)
	}
	if err := grammar.SaveIrab(r, id, words); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", "I'rab saved. It needs "+strconv.Itoa(models.ApprovalsToPublish)+" approvals again.")
	return web.Back()
}

// ReviewSentence keeps what a teacher decided of a sentence's i'rab.
func ReviewSentence(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReviewGrammar()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[ReviewForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := grammar.Review(r, id, *models.CurrentUser(r), form.Decision, form.Note); err != nil {
		return web.Fail(err)
	}
	if form.Decision == models.DecisionReject {
		inertia.Flash(r, "toast", "Rejected. Correct the i'rab and save it to send it for review again.")
	} else {
		inertia.Flash(r, "toast", "Approved.")
	}
	return web.Back()
}

// nahwuEngine is the nahwu engine reading verbs from the published dictionary.
func nahwuEngine(r *web.Request) (*nahwu.Engine, *web.Response) {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return nil, web.Fail(err)
	}
	return nahwu.New(services.From(r).WordForms.Index(words, words.FormEntries)), nil
}
