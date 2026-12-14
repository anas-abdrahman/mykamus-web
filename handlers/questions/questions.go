// Package questions is the forum: what members ask.
package questions

import (
	"github.com/google/uuid"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community/content"
)

// Question is what a member asks.
type Question struct {
	Title      string `json:"title"`
	Body       string `json:"body"`
	Language   string `json:"language"`
	Topic      string `json:"topic"`
	Visibility string `json:"visibility"`
	Group      string `json:"group"`
	Draft      bool   `json:"draft"`
}

// Rules says what the form must hold.
func (f *Question) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(20000)),
		rule.Field(&f.Language, rule.Required, rule.Max(10)),
		rule.Field(&f.Topic, rule.In("general", "lexicon", "morphology", "grammar", "balaghah", "translation", "learning")),
		rule.Field(&f.Visibility, rule.In("public", "unlisted", "private")),
	)
}

// Index lists public questions, a group's, or the viewer's own.
func Index(r *web.Request) *web.Response {
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	query := r.URL.Query()
	return api.Answer(content.List(r, viewer, content.Listing{
		Kind: content.Question, Search: query.Get("query"), Topic: query.Get("topic"), Group: query.Get("group"),
		Mine: query.Get("mine") == "1", Page: api.Page(r),
	}))
}

// Show returns one question with its answers and comments.
func Show(r *web.Request) *web.Response {
	id, missing := api.ID(r)
	if missing != nil {
		return missing
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Answer(content.Show(r, viewer, content.Question, id))
}

// Store asks a question.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Question]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	var id uuid.UUID
	id, err = content.Ask(r, viewer, content.Post{
		Title: form.Title, Body: form.Body, Language: form.Language, Topic: orElse(form.Topic, "general"),
		Visibility: orElse(form.Visibility, content.Public), Group: form.Group, Draft: form.Draft,
	})
	return api.Made(id, err)
}

func orElse(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}
