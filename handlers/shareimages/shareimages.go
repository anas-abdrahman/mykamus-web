// Package shareimages draws the pictures shown when a page is shared.
package shareimages

import (
	"net/http"

	"go.laravel.com/web"

	"app/services"
)

// Site is the picture of pages without a word of their own.
func Site(r *web.Request) *web.Response {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	drawer, err := services.From(r).Pictures()
	if err != nil {
		return web.Fail(err)
	}
	return png(drawer.ForSite(words.Len()))
}

// Show is the picture of one word.
func Show(r *web.Request) *web.Response {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	entry := words.BySlug(r.PathValue("slug"))
	if entry == nil {
		return web.Abort(http.StatusNotFound)
	}
	drawer, err := services.From(r).Pictures()
	if err != nil {
		return web.Fail(err)
	}
	return png(drawer.ForEntry(entry))
}

func png(picture []byte, err error) *web.Response {
	if err != nil {
		return web.Fail(err)
	}
	return web.Text(string(picture)).
		WithHeader("Content-Type", "image/png").
		WithHeader("Cache-Control", "public, max-age=86400")
}
