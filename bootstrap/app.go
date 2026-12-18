// Package bootstrap wires the application together.
package bootstrap

import (
	"errors"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/jobs"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

// siteDescription is used by pages without one of their own.
const siteDescription = "Free online Arabic–Malay–English dictionary with more than 79,000 entries. " +
	"Search in three languages, with diacritics and pronunciation."

// Options describes the application to Laravel.
func Options() laravel.Options {
	return laravel.Options{
		Configure: configure,
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, _ *config.Config) {
			// The reverse proxy reaches the app over Docker's private networks.
			m.Proxies = []string{"127.0.0.0/8", "::1/128", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"}

			m.Replace(middleware.HandleCORS{
				ExposedHeaders: []string{"x-ratelimit-limit", "x-ratelimit-remaining", "retry-after"},
			})

			m.Web.Append(auth.Session[models.User]{})
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
		},
		Views: resources.Views,
		Head:  pageHead(),
		Errors: web.Errors{
			Render:  renderError,
			Respond: neverCacheErrors,
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands: commands.All,
		Jobs:     jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}

// configure lets every connection name a table without its PostgreSQL schema, and lets migrate:fresh and the test
// databases find the tables of every schema.
func configure(cfg *config.Config, _ *config.Env) {
	cfg.Database.Init = []string{"SET search_path TO public, language, identity, access, lexicon, translation, " +
		"semantics, morphology, corpus, knowledge, assistant, community, learning, progress, moderation"}
}

// pageHead is what every page's <head> says unless the page says otherwise.
func pageHead() head.Config {
	return head.Config{
		Defaults: head.Head{
			TitleTemplate: "%s — MyKamus",
			Description:   siteDescription,
			Canonical:     head.CurrentURL(),
			Type:          "website",
			SiteName:      "MyKamus",
			TwitterCard:   "summary_large_image",
			Meta:          map[string]string{"og:image:type": "image/png"},
			Images: []head.Image{{
				URL:    "/og",
				Alt:    "MyKamus: Arabic, Malay and English dictionary",
				Width:  1200,
				Height: 630,
			}},
		},
		Errors: func(int) head.Head {
			return head.Head{Robots: "noindex, follow"}
		},
	}
}

func share(r *web.Request) (inertia.Props, error) {
	props := inertia.Props{"name": config.From(r).App.Name, "community": services.From(r).Community,
		"wordLists": services.From(r).WordLists}
	// Public pages have no session.
	if r.HasSession() {
		props["status"] = r.Session().Get("status")
	}
	return props, nil
}

// renderError sends someone whose form expired back to it, instead of showing an error page.
func renderError(r *web.Request, err error) *web.Response {
	if errors.Is(err, middleware.ErrCSRFTokenMismatch) && r.Header.Get("X-Inertia") != "" {
		return web.Back().
			WithStatus(http.StatusSeeOther).
			With("status", "Halaman sudah tamat tempoh. Cuba sekali lagi.")
	}
	return nil
}

// neverCacheErrors matters during a deploy: a new page can ask for a file before the server that answers has it, and
// a cached "not found" would break that page for hours.
func neverCacheErrors(_ *web.Request, res *web.Response, _ error) *web.Response {
	return res.WithHeader("Cache-Control", "no-store")
}
