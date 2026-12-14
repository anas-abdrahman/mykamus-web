// Package roles is what admins let members do.
package roles

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/community/access"
	"app/handlers/api"
	"app/policies"
)

// Roles are the extra roles and fields of an account.
type Roles struct {
	Roles     []string `json:"roles"`
	Expertise []string `json:"expertise"`
}

// Rules says what the form must hold.
func (f *Roles) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Roles, rule.Each(rule.In("teacher", "expert", "editor", "moderator"))),
		rule.Field(&f.Expertise, rule.Each(rule.In("general", "lexicon", "morphology", "grammar", "balaghah", "translation", "learning"))),
	)
}

// Update gives an account exactly these.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ManageRoles()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Roles]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Done(access.SetRoles(r, viewer, r.PathValue("handle"), form.Roles, form.Expertise))
}
