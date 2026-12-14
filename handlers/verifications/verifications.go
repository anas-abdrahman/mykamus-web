// Package verifications are qualified people vouching for texts.
package verifications

import (
	"github.com/google/uuid"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community"
	"app/modules/community/knowledge"
)

// Verification may carry a note on what was checked.
type Verification struct {
	Note string `json:"note"`
}

// Rules says what the form must hold.
func (f *Verification) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Note, rule.Max(1000)))
}

// Store vouches for a text.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Verification]()
	if err != nil {
		return web.Fail(err)
	}
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error { return knowledge.Verify(r, viewer, id, form.Note) })
}

// Destroy withdraws the viewer's verification.
func Destroy(r *web.Request) *web.Response {
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error { return knowledge.Unverify(r, viewer, id) })
}
