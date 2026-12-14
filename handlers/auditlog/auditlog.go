// Package auditlog is the record of acts that changed what others see.
package auditlog

import (
	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community/moderation"
	"app/policies"
)

// Index lists the latest entries.
func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, policies.ModerateContent()); err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Answer(moderation.Log(r, viewer))
}
