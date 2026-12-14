// Package memberships are who belongs to a group.
package memberships

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community/content"
)

// Decision is the owner's answer about one person.
type Decision struct {
	Status string `json:"status"`
}

// Rules says what the form must hold.
func (f *Decision) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In("active", "banned")))
}

// Store joins a group, or asks to.
func Store(r *web.Request) *web.Response {
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	status, err := content.Join(r, viewer, r.PathValue("slug"))
	return api.Answer(map[string]string{"status": status}, err)
}

// Destroy leaves a group.
func Destroy(r *web.Request) *web.Response {
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Done(content.Leave(r, viewer, r.PathValue("slug")))
}

// Update lets the owner accept or ban a member.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Done(content.Decide(r, viewer, r.PathValue("slug"), r.PathValue("handle"), form.Status))
}
