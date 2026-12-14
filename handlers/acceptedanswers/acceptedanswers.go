// Package acceptedanswers marks what solved a question.
package acceptedanswers

import (
	"github.com/google/uuid"
	"go.laravel.com/web"

	"app/community"
	"app/community/content"
	"app/handlers/api"
)

// Store accepts the answer named in the path.
func Store(r *web.Request) *web.Response {
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error { return content.Accept(r, viewer, id) })
}
