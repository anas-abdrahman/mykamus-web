// Package publications puts drafts in front of others.
package publications

import (
	"github.com/google/uuid"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community"
	"app/modules/community/content"
)

// Store publishes a draft.
func Store(r *web.Request) *web.Response {
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error { return content.Publish(r, viewer, id) })
}
