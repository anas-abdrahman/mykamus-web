// Package likes are likes of texts.
package likes

import (
	"github.com/google/uuid"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community"
	"app/modules/community/content"
)

// Store likes a text.
func Store(r *web.Request) *web.Response {
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error { return content.Like(r, viewer, id, true) })
}

// Destroy takes the like back.
func Destroy(r *web.Request) *web.Response {
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error { return content.Like(r, viewer, id, false) })
}
