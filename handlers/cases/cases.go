// Package cases is the moderators' queue of reported texts.
package cases

import (
	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community"
	"app/modules/community/moderation"
	"app/policies"
)

// Verdict is what the moderator does.
type Verdict struct {
	Action string `json:"action"`
	Note   string `json:"note"`
}

// Rules says what the form must hold.
func (f *Verdict) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Action, rule.Required, rule.In(moderation.Remove, moderation.Restore, moderation.Dismiss)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

// Index lists the reported texts.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ModerateContent()); err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Answer(moderation.Queue(r, viewer))
}

// Update decides about one.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ModerateContent()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Verdict]()
	if err != nil {
		return web.Fail(err)
	}
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error {
		return moderation.Act(r, viewer, id, form.Action, form.Note)
	})
}
