package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/handlers/api"
)

// API is the public, read-only JSON API.
func API(route *routing.Router, cfg *config.Config) {
	// Generous for a person typing (one suggestion request per pause), a ceiling for scripts.
	v1 := route.Prefix("/v1").Middleware(middleware.ThrottlePerMinute(120))

	v1.Get("/search", api.Search)
	v1.Get("/words", api.Words)
	v1.Get("/words/{id}", api.Word)
	v1.Get("/suggest", api.Suggest)
	v1.Get("/translate", api.Translate)
	v1.Get("/spellcheck", api.Spellcheck)
	v1.Get("/random", api.Random)
	v1.Get("/stats", api.Stats)
	v1.Get("/changes", api.Changes)
	v1.Get("/openapi.json", api.OpenAPI)
}
