// Package citations are the sources of texts.
package citations

import (
	"github.com/google/uuid"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community"
	"app/modules/community/knowledge"
)

// Citation is a source and where in it.
type Citation struct {
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Author  string `json:"author"`
	URL     string `json:"url"`
	Locator string `json:"locator"`
	Quote   string `json:"quote"`
}

// Rules says what the form must hold.
func (f *Citation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("book", "article", "website", "dictionary", "person")),
		rule.Field(&f.Title, rule.Required, rule.Max(300)),
		rule.Field(&f.Author, rule.Max(200)),
		rule.Field(&f.URL, rule.URL, rule.URLSchemes("http", "https"), rule.Max(1000)),
		rule.Field(&f.Locator, rule.Max(200)),
		rule.Field(&f.Quote, rule.Max(1000)),
	)
}

// Index lists the sources of a text.
func Index(r *web.Request) *web.Response {
	id, missing := api.ID(r)
	if missing != nil {
		return missing
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Answer(knowledge.Citations(r, viewer, id))
}

// StoreForKnowledge adds a source to a reference article.
func StoreForKnowledge(r *web.Request) *web.Response {
	form, err := r.Validate[Citation]()
	if err != nil {
		return web.Fail(err)
	}
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error {
		return knowledge.CiteArticle(r, viewer, id, knowledge.Source(form))
	})
}

// Store adds a source.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Citation]()
	if err != nil {
		return web.Fail(err)
	}
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error {
		return knowledge.Cite(r, viewer, id, knowledge.Source(form))
	})
}
