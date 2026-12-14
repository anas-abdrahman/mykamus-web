// Package routes lists the addresses the application answers.
package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	"app/handlers/analytics"
	"app/handlers/community"
	"app/handlers/home"
	"app/handlers/pages"
	"app/handlers/shareimages"
	"app/handlers/sitemaps"
	"app/handlers/words"
	"app/models"
)

// Web holds the pages of the site and of the admin.
func Web(route *routing.Router, _ *config.Config) {
	// The dictionary is public and read-only: these pages set no cookies.
	public := route.Without(
		middleware.EncryptCookies{},
		middleware.StartSession{},
		middleware.ValidateCSRFToken{},
		auth.Session[models.User]{},
	)

	public.Get("/", home.Show).Name("home")
	public.Get("/word/{slug}", words.Show)
	public.Post("/word/{id}/report", words.Report).Middleware(middleware.ThrottlePerMinute(5))
	public.Get("/random", words.Random)
	public.Get("/favorites", pages.Favorites).WithHead(head.Head{Title: "Favorites", Robots: "noindex, follow"})
	public.Inertia("/about", "About").WithHead(head.Head{Title: "About"})
	public.Inertia("/privacy", "Privacy").WithHead(head.Head{
		Title:       "Privacy Policy",
		Description: "What the MyKamus Android app and website collect, and why.",
	})
	public.Get("/developers", pages.Developers).WithHead(head.Head{
		Title:       "Free dictionary API",
		Description: "A free, key-less JSON API for the MyKamus Arabic–Malay–English dictionary: search, suggestions, translation and spell-check.",
	})
	public.Get("/sitemap.xml", sitemaps.Index)
	public.Get("/sitemap/{page}", sitemaps.Show)
	public.Get("/og", shareimages.Site)
	public.Get("/og/{slug}", shareimages.Show)
	public.Get("/analytics.js", analytics.Show)

	staff(route)
	members(route)

	public.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

// members is where people suggest corrections and vote on them. It is closed until COMMUNITY_ENABLED is set.
func members(route *routing.Router) {
	area := route.Prefix("/community").
		Middleware(web.MiddlewareFunc(community.Pages)).
		WithHead(head.Head{Title: "Community", Robots: "noindex, follow"})

	area.Get("/", community.Index)
	area.Get("/login", community.LoginPage)
	area.Post("/login", community.SignIn).Middleware(middleware.ThrottlePerMinute(10))
	area.Post("/account/delete", community.DeleteAccount)
	area.Post("/logout", community.SignOut)
	area.Get("/words/{id}/suggest", community.SuggestPage)
	area.Post("/words/{id}/suggest", community.Suggest).Middleware(middleware.ThrottlePerMinute(10))
	area.Post("/words/{id}/lock", community.Lock)
	area.Post("/suggestions/{id}/vote", community.Vote).Middleware(middleware.ThrottlePerMinute(60))
	area.Post("/suggestions/{id}/approve", community.Approve)
	area.Post("/suggestions/{id}/reject", community.Reject)
	area.Post("/suggestions/{id}/undo", community.Undo)
	area.Get("/terms", community.Terms).WithHead(head.Head{Title: "Community terms of use"})
	area.Post("/terms", community.AcceptTerms)
	area.Post("/suggestions/{id}/report", community.Report).Middleware(middleware.ThrottlePerMinute(10))
	area.Post("/suggestions/{id}/block", community.Block)
	area.Post("/unblock", community.Unblock)
	area.Post("/suggestions/{id}/dismiss", community.Dismiss)
	area.Post("/suggestions/{id}/remove", community.Remove)
	area.Post("/suspend", community.Suspend)
}

// staff is where the dictionary is corrected.
func staff(route *routing.Router) {
	area := route.Prefix("/admin").
		Middleware(web.MiddlewareFunc(admin.Pages)).
		WithHead(head.Head{Robots: "noindex, nofollow"})

	guests := area.Middleware(auth.RedirectIfAuthenticated{})
	guests.Get("/login", admin.LoginPage).Name("login").WithHead(head.Head{Title: "Admin"})
	guests.Post("/login", admin.SignIn)

	signedIn := area.Middleware(auth.Authenticate{})
	signedIn.Get("/", admin.Entries).Name("dashboard")
	signedIn.Post("/logout", admin.SignOut)
	signedIn.Get("/new", admin.NewEntry)
	signedIn.Get("/entries/{id}", admin.Entry)
	signedIn.Post("/entries", admin.AddWord)
	signedIn.Post("/entries/{id}/relations", admin.AddRelation)
	signedIn.Post("/relations/{id}/delete", admin.RemoveRelation)
	signedIn.Post("/assist", admin.Assist).Middleware(middleware.ThrottlePerMinute(10))
	signedIn.Post("/entries/{id}/revision", admin.SaveDraft)
	signedIn.Post("/revisions/{id}/review", admin.Review)
	signedIn.Post("/revisions/{id}/publish", admin.Publish)
	signedIn.Post("/revisions/{id}/discard", admin.Discard)
	signedIn.Get("/export", admin.Export)
	signedIn.Get("/check", admin.Quality)
	signedIn.Get("/reports", admin.Reports)
	signedIn.Post("/reports/{id}/resolve", admin.ResolveReport)
}
