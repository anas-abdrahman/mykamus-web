// Package follows are who follows whom.
package follows

import (
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community/content"
)

// Store follows a member.
func Store(r *web.Request) *web.Response { return set(r, true) }

// Destroy stops following.
func Destroy(r *web.Request) *web.Response { return set(r, false) }

func set(r *web.Request, on bool) *web.Response {
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Done(content.FollowMember(r, viewer, r.PathValue("handle"), on))
}
