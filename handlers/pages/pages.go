// Package pages shows the pages whose content lives in the frontend.
package pages

import (
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/api"
)

// Favorites shows the words saved or seen in this browser.
func Favorites(r *web.Request) *web.Response {
	tab := "favorites"
	if r.URL.Query().Get("tab") == "history" {
		tab = "history"
	}
	return inertia.Render("Favorites", inertia.Props{"tab": tab})
}

// Developers documents the public API.
func Developers(r *web.Request) *web.Response {
	url := config.From(r).App.URL

	spec, err := api.Specification(url)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Developers", inertia.Props{"spec": spec, "base_url": url})
}
