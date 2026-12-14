package admin

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/database/queries"
	"app/database/repository"
	"app/models"
	"app/modules/integrations/claude"
	"app/services"
)

// mostSuggestions caps what the assistant can cost in a day.
const mostSuggestions = 200

// Question is the word the assistant is asked about.
type Question struct {
	ID      int64  `json:"id"`
	Arabic  string `json:"arabic"`
	Form    string `json:"form"`
	Malay   string `json:"malay"`
	English string `json:"english"`
}

// Rules says what the question must hold.
func (q *Question) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Arabic, rule.Required.Message("Fill in the Arabic word first."), rule.Max(500).Message(tooLong)),
		rule.Field(&q.Form, rule.Max(500).Message(tooLong)),
		rule.Field(&q.Malay, rule.Max(1000).Message(tooLong)),
		rule.Field(&q.English, rule.Max(1000).Message(tooLong)),
	)
}

// Assist asks the assistant what a word could say. It only proposes: the answer goes back to the form, and nothing
// is saved to the dictionary.
func Assist(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditDictionary()); err != nil {
		return web.Fail(err)
	}
	helper := services.From(r).Assistant
	if !helper.Enabled() {
		return web.Abort(http.StatusNotFound)
	}
	question, err := r.Validate[Question]()
	if err != nil {
		return web.Fail(err)
	}

	recent, err := repository.Queries(r).CountRecentSuggestions(r)
	if err != nil {
		return web.Fail(err)
	}
	if recent >= mostSuggestions {
		return web.JSON(map[string]string{"error": "Today's limit of AI suggestions is reached."})
	}

	answer, err := helper.Suggest(r, claude.Word{
		Arabic: question.Arabic, Form: question.Form, Malay: question.Malay, English: question.English,
	})
	if errors.Is(err, claude.ErrDeclined) {
		return web.JSON(map[string]string{"error": "The AI could not answer for this word."})
	}
	if err != nil {
		slog.ErrorContext(r, "assistant failed", "error", err)
		message := "The AI could not be reached. Please try again."
		switch {
		case errors.Is(err, claude.ErrNoCredit):
			message = "The Claude API credit has run out. Add credit at console.anthropic.com."
		case errors.Is(err, claude.ErrBadKey):
			message = "The Claude API key was not accepted. Check ANTHROPIC_API_KEY."
		}
		return web.JSON(map[string]string{"error": message})
	}

	content, err := json.Marshal(answer.Suggestion)
	if err != nil {
		return web.Fail(err)
	}
	// A word that is not in the dictionary yet has no entry to point at.
	err = repository.Queries(r).SaveSuggestion(r, queries.SaveSuggestionParams{
		EntryID:      repository.ID(question.ID),
		Arabic:       question.Arabic,
		Model:        answer.Model,
		Content:      content,
		InputTokens:  int32(answer.InputTokens),
		OutputTokens: int32(answer.OutputTokens),
		RequestedBy:  repository.ID(models.CurrentUser(r).ID),
	})
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"suggestion": answer.Suggestion})
}
