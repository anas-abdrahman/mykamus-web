// Package reports is how members tell the moderators.
package reports

import (
	"github.com/google/uuid"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community"
	"app/modules/community/moderation"
)

// Report says what is wrong with a text.
type Report struct {
	Reason  string `json:"reason"`
	Details string `json:"details"`
}

// Rules says what the form must hold.
func (f *Report) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required, rule.In("spam", "abuse", "wrong", "copyright", "other")),
		rule.Field(&f.Details, rule.Max(1000)),
	)
}

// Store reports a text.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Report]()
	if err != nil {
		return web.Fail(err)
	}
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error {
		return moderation.Report(r, viewer, id, form.Reason, form.Details)
	})
}
