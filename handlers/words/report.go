package words

import (
	"net/http"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/database/queries"
	"app/database/repository"
	"app/modules/dictionary"
	"app/services"
)

// Past this many unread reports of one word, more add nothing.
const mostOpenReports = 20

// Mistake is what a visitor says is wrong with a word.
type Mistake struct {
	Message string `json:"message"`
	// Website is hidden from people; only a robot fills it in.
	Website string `json:"website"`
}

// Rules says what a report must hold.
func (m *Mistake) Rules() validation.Rules {
	return validation.For(m,
		rule.Field(&m.Message,
			rule.Required.Message("Please say what is wrong."),
			rule.Max(500).Message("Please keep it under 500 characters.")),
	)
}

// Report keeps a visitor's note about a word. Nothing about the visitor is stored.
func Report(r *web.Request) *web.Response {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	id, ok := dictionary.Number(r.PathValue("id"))
	if !ok || words.Find(id) == nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[Mistake]()
	if err != nil {
		return web.Fail(err)
	}

	thanks := web.JSON(map[string]string{"message": "Thank you. An admin will check this word."}).
		WithStatus(http.StatusCreated)
	if form.Website != "" {
		return thanks
	}
	q := repository.Queries(r)
	open, err := q.CountOpenEntryReports(r, id)
	if err != nil {
		return web.Fail(err)
	}
	if open < mostOpenReports {
		report := queries.CreateReportParams{EntryID: id, Message: strings.TrimSpace(form.Message)}
		if err := q.CreateReport(r, report); err != nil {
			return web.Fail(err)
		}
	}
	return thanks
}
