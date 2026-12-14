// Package contents is an author's own changes to what they wrote.
package contents

import (
	"github.com/google/uuid"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community"
	"app/modules/community/content"
)

// Change is the new form of a text.
type Change struct {
	Title      string `json:"title"`
	Body       string `json:"body"`
	Visibility string `json:"visibility"`
	Topic      string `json:"topic"`
	Summary    string `json:"summary"`
}

// Rules says what the form must hold.
func (f *Change) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(100000)),
		rule.Field(&f.Topic, rule.Required, rule.In("general", "lexicon", "morphology", "grammar", "balaghah", "translation", "learning")),
		rule.Field(&f.Visibility, rule.Required, rule.In("public", "unlisted", "private")),
		rule.Field(&f.Summary, rule.Max(500)),
	)
}

// Update rewrites a text.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Change]()
	if err != nil {
		return web.Fail(err)
	}
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error {
		return content.Edit(r, viewer, id, content.Change(form))
	})
}

// Destroy takes a text away from others.
func Destroy(r *web.Request) *web.Response {
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error { return content.Delete(r, viewer, id) })
}
