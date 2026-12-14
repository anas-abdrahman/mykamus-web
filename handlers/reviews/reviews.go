// Package reviews marks linguistic data as checked.
package reviews

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community/knowledge"
)

// Review says whether a row is right, and what it was checked against.
type Review struct {
	Status string  `json:"status"`
	Source *Source `json:"source"`
}

// Source is the book or site it was checked against.
type Source struct {
	Kind   string `json:"kind"`
	Title  string `json:"title"`
	Author string `json:"author"`
	URL    string `json:"url"`
}

// Rules says what the form must hold.
func (f *Review) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In("verified", "rejected")))
}

// Rules says what a source must hold.
func (f *Source) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("book", "article", "website", "dictionary", "person")),
		rule.Field(&f.Title, rule.Required, rule.Max(300)),
	)
}

// Update reviews the row named by kind and id.
func Update(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Review]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	var source *knowledge.Source
	if form.Source != nil {
		source = &knowledge.Source{Kind: form.Source.Kind, Title: form.Source.Title, Author: form.Source.Author, URL: form.Source.URL}
	}
	return api.Done(knowledge.ReviewData(r, viewer, r.PathValue("kind"), id, form.Status, source))
}
