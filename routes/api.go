package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/api"
	"app/handlers/words"
)

// API is the public, read-only dictionary API.
func API(route *routing.Router, _ *config.Config) {
	// The Android app searches here, and many people can share one address (a school's Wi-Fi, a proxy), so the
	// ceiling is high: it is there for runaway scripts.
	v1 := route.Prefix("/v1").Middleware(middleware.ThrottlePerMinute(600))

	v1.Get("/search", api.Search)
	v1.Get("/words", api.Words)
	v1.Get("/forms", api.WordForms)
	v1.Get("/words/{id}", api.Word)
	v1.Get("/words/{id}/related", api.Related)
	v1.Get("/words/{id}/tasrif", api.Tasrif)
	// The Android app's "something is wrong with this word": the same form as the web page's.
	v1.Post("/words/{id}/report", words.Report).Middleware(middleware.ThrottlePerMinute(5))
	v1.Get("/suggest", api.Suggest)
	v1.Get("/translate", api.Translate)
	v1.Get("/spellcheck", api.Spellcheck)
	v1.Get("/random", api.Random)
	v1.Get("/stats", api.Stats)
	v1.Get("/changes", api.Changes)
	v1.Get("/openapi.json", api.OpenAPI)
}
