// Package proposals is what members put forward to become reference knowledge.
package proposals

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

// Proposal is an offer to improve the reference knowledge.
type Proposal struct {
	Kind      string     `json:"kind"`
	Language  string     `json:"language"`
	Body      string     `json:"body"`
	EntryID   int64      `json:"entry_id"`
	ContentID *uuid.UUID `json:"content_id"`
}

// Rules says what the form must hold.
func (f *Proposal) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Kind, rule.Required, rule.In("correction", "example", "translation", "source", "article")),
		rule.Field(&f.Language, rule.Required, rule.Max(10)),
		rule.Field(&f.Body, rule.Required, rule.Max(20000)),
	)
}

// Decision is the editor's answer.
type Decision struct {
	Accept bool   `json:"accept"`
	Note   string `json:"note"`
}

// Rules says what the form must hold.
func (f *Decision) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Note, rule.Max(1000)))
}

// Index lists what waits for an editor.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ReviewKnowledge()); err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Answer(knowledge.Pending(r, viewer))
}

// Store proposes something.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Proposal]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Made(knowledge.Propose(r, viewer, knowledge.NewProposal{
		Kind: form.Kind, Language: form.Language, Body: form.Body, Entry: form.EntryID, Content: form.ContentID,
	}))
}

// Update accepts or rejects a proposal.
func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ReviewKnowledge()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Decision]()
	if err != nil {
		return web.Fail(err)
	}
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error {
		return knowledge.Decide(r, viewer, id, form.Accept, form.Note)
	})
}
