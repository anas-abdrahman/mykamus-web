// Package bookmarks are what a member saved for later.
package bookmarks

import (
	"github.com/google/uuid"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community"
	"app/modules/community/content"
)

// Index lists the saved things.
func Index(r *web.Request) *web.Response {
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Answer(content.Bookmarks(r, viewer))
}

// Store saves a text.
func Store(r *web.Request) *web.Response { return text(r, true) }

// Destroy forgets a text.
func Destroy(r *web.Request) *web.Response { return text(r, false) }

// StoreWord saves a word of the dictionary.
func StoreWord(r *web.Request) *web.Response { return word(r, true) }

// DestroyWord forgets a word.
func DestroyWord(r *web.Request) *web.Response { return word(r, false) }

func text(r *web.Request, on bool) *web.Response {
	return api.Act(r, func(viewer community.Viewer, id uuid.UUID) error { return content.Bookmark(r, viewer, id, on) })
}

func word(r *web.Request, on bool) *web.Response {
	entry, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Done(content.BookmarkWord(r, viewer, entry, on))
}
