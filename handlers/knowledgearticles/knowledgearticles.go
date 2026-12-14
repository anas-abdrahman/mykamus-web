// Package knowledgearticles is the reference knowledge members' texts can become.
package knowledgearticles

import (
	"github.com/google/uuid"
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community"
	"app/modules/community/knowledge"
	"app/policies"
)

// Withdrawal says why an article is taken back.
type Withdrawal struct {
	Reason string `json:"reason"`
}

// Rules says what the form must hold.
func (f *Withdrawal) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required, rule.Max(1000)))
}

// Index lists the published articles.
func Index(r *web.Request) *web.Response {
	return api.Answer(knowledge.Articles(r, api.Page(r)))
}

// Show returns one with its sources.
func Show(r *web.Request) *web.Response {
	id, missing := api.ID(r)
	if missing != nil {
		return missing
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Answer(knowledge.ReadArticle(r, viewer, id))
}

// Destroy withdraws an article. It is kept, but no longer shown.
func Destroy(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ReviewKnowledge()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Withdrawal]()
	if err != nil {
		return web.Fail(err)
	}
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error {
		return knowledge.Withdraw(r, viewer, id, form.Reason)
	})
}
