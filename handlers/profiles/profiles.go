// Package profiles are members' public pages.
package profiles

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community/content"
)

// Profile is what a member says about themselves.
type Profile struct {
	Name string `json:"name"`
	Bio  string `json:"bio"`
}

// Rules says what the form must hold.
func (f *Profile) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Max(80)), rule.Field(&f.Bio, rule.Max(1000)))
}

// Show returns a member's page.
func Show(r *web.Request) *web.Response {
	return api.Answer(content.Profile(r, r.PathValue("handle")))
}

// Update changes the viewer's own page.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Profile]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Done(content.EditProfile(r, viewer, form.Name, form.Bio))
}
