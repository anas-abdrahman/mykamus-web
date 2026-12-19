package admin

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

// Pages prepares every admin page: who is signed in, drawn in the browser only (rendering on the server would gain
// nothing), and never kept by a browser or proxy because it holds staff data. Someone signed in without the admin role
// may still sign out here, so they can sign in again as an admin.
func Pages(r *web.Request, next web.Next) *web.Response {
	user := models.CurrentUser(r)
	signingOut := r.Method == http.MethodPost && r.URL.Path == "/admin/logout"
	if user != nil && !user.IsStaff() && !signingOut {
		return web.Abort(http.StatusForbidden)
	}
	if user != nil {
		inertia.Share(r, "staff", map[string]any{"name": user.Name, "role": user.Role, "can_edit": user.CanEdit()})
		inertia.Share(r, "assistant", services.From(r).Assistant.Enabled())
	}
	inertia.WithoutSSR(r)

	return next(r).WithHeader("Cache-Control", "no-store")
}
