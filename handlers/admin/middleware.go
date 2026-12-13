package admin

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

// Pages prepares every admin page: who is signed in, drawn in the browser only (rendering on the server would gain
// nothing), and never kept by a browser or proxy because it holds staff data.
func Pages(r *web.Request, next web.Next) *web.Response {
	var staff map[string]any
	if user := models.CurrentUser(r); user != nil {
		staff = map[string]any{"name": user.Name, "role": user.Role, "can_edit": user.CanEdit()}
	}
	inertia.Share(r, "staff", staff)
	inertia.WithoutSSR(r)

	return next(r).WithHeader("Cache-Control", "no-store")
}
