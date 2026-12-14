// Package groups are communities and classes.
package groups

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community/content"
)

// Group is a community or class to start.
type Group struct {
	Slug        string `json:"slug" transform:"lowercase"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Language    string `json:"language"`
	Kind        string `json:"kind"`
	Visibility  string `json:"visibility"`
}

// Rules says what the form must hold.
func (f *Group) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Slug, rule.Required, rule.Regex(`^[a-z0-9-]{3,60}$`)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Description, rule.Max(1000)),
		rule.Field(&f.Language, rule.Required, rule.Max(10)),
		rule.Field(&f.Kind, rule.Required, rule.In("community", "class")),
		rule.Field(&f.Visibility, rule.Required, rule.In("public", "private")),
	)
}

// Show describes a group.
func Show(r *web.Request) *web.Response {
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Answer(content.ShowGroup(r, viewer, r.PathValue("slug")))
}

// Store starts a group.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Group]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Done(content.StartGroup(r, viewer, content.NewGroup(form)))
}
