// Package suspensions stops accounts from writing.
package suspensions

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community/moderation"
	"app/policies"
)

// Suspension is how long and why.
type Suspension struct {
	Days   int    `json:"days"`
	Reason string `json:"reason"`
}

// Rules says what the form must hold.
func (f *Suspension) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Days, rule.Required, rule.Min(1), rule.Max(365)), rule.Field(&f.Reason, rule.Required, rule.Max(500)))
}

// Store suspends a member.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Suspension]()
	if err != nil {
		return web.Fail(err)
	}
	return set(r, form.Days, form.Reason)
}

// Destroy lifts the suspension.
func Destroy(r *web.Request) *web.Response { return set(r, 0, "") }

func set(r *web.Request, days int, reason string) *web.Response {
	if err := auth.Authorize(r, policies.ModerateContent()); err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Done(moderation.Suspend(r, viewer, r.PathValue("handle"), days, reason))
}
