// Package comments are replies under a text.
package comments

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community/content"
)

// Reply is what is written under a text.
type Reply struct {
	Body     string `json:"body"`
	Language string `json:"language"`
}

// Rules says what the form must hold.
func (f *Reply) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Max(20000)), rule.Field(&f.Language, rule.Max(10)))
}

// Store adds one under the text named in the path.
func Store(r *web.Request) *web.Response {
	id, missing := api.ID(r)
	if missing != nil {
		return missing
	}
	form, err := r.Validate[Reply]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Made(content.Reply(r, viewer, id, content.Comment, form.Body, form.Language))
}
