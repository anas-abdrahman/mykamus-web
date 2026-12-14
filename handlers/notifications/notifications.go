// Package notifications are what a member is told.
package notifications

import (
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community/content"
)

// Index lists them with how many are unread.
func Index(r *web.Request) *web.Response {
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	notices, unread, err := content.Notifications(r, viewer)
	return api.Answer(map[string]any{"notifications": notices, "unread": unread}, err)
}

// Update marks them all read.
func Update(r *web.Request) *web.Response {
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Done(content.ReadNotifications(r, viewer))
}
