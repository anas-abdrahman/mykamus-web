// Package shares counts that texts were passed on.
package shares

import (
	"github.com/google/uuid"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community"
	"app/modules/community/content"
)

// Share says how a text was passed on.
type Share struct {
	Channel string `json:"channel"`
}

// Rules says what the form must hold.
func (f *Share) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Channel, rule.Required, rule.In("link", "whatsapp", "telegram", "facebook", "x", "email")))
}

// Store counts one.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Share]()
	if err != nil {
		return web.Fail(err)
	}
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error { return content.Share(r, viewer, id, form.Channel) })
}
