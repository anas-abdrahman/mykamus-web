// Package votes are members' judgements of texts.
package votes

import (
	"github.com/google/uuid"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community"
	"app/modules/community/content"
)

// Vote is 1 for useful, -1 for not, 0 to take the vote back.
type Vote struct {
	Value int `json:"value"`
}

// Rules says what the form must hold.
func (f *Vote) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Value, rule.In(-1, 0, 1)))
}

// Update sets the member's vote.
func Update(r *web.Request) *web.Response {
	form, err := r.Validate[Vote]()
	if err != nil {
		return web.Fail(err)
	}
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error { return content.Vote(r, viewer, id, form.Value) })
}
