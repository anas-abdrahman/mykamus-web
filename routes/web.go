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
	"app/handlers/check"
	"app/handlers/community"
	"app/handlers/home"
	"app/handlers/pages"
	"app/handlers/sentences"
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
	public.Get("/list/{code}", community.SharedList).WithHead(head.Head{Title: "Senarai perkataan", Robots: "noindex, follow"})
	public.Post("/list/{code}/report", community.ReportList).Middleware(middleware.ThrottlePerMinute(5))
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
	public.Get("/check", check.Page)
	// Reading a text runs every engine of its language, so the ceiling is lower than a search's.
	public.Post("/check", check.Read).Middleware(middleware.ThrottlePerMinute(30))
	public.Get("/nahwu", sentences.Index)
	public.Get("/nahwu/{id}", sentences.Show)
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

// members holds the pages that need an account. Suggestions and votes are closed until COMMUNITY_ENABLED is set,
// word lists until WORD_LISTS_ENABLED is; the account pages open with either.
func members(route *routing.Router) {
	group := func(gate web.MiddlewareFunc, title string) *routing.Router {
		return route.Prefix("/community").Middleware(gate).WithHead(head.Head{Title: title, Robots: "noindex, follow"})
	}

	accounts := group(community.AccountPages, "Account")
	accounts.Get("/login", community.LoginPage)
	accounts.Post("/login", community.SignIn).Middleware(middleware.ThrottlePerMinute(10))
	accounts.Post("/account/delete", community.DeleteAccount)
	accounts.Post("/logout", community.SignOut)
	accounts.Get("/terms", community.Terms).WithHead(head.Head{Title: "Terma penggunaan"})
	accounts.Post("/terms", community.AcceptTerms)

	area := group(community.Pages, "Community")
	area.Get("/", community.Index)
	area.Get("/words/{id}/suggest", community.SuggestPage)
	area.Post("/words/{id}/suggest", community.Suggest).Middleware(middleware.ThrottlePerMinute(10))
	area.Post("/words/{id}/lock", community.Lock)
	area.Post("/suggestions/{id}/vote", community.Vote).Middleware(middleware.ThrottlePerMinute(60))
	area.Post("/suggestions/{id}/approve", community.Approve)
	area.Post("/suggestions/{id}/reject", community.Reject)
	area.Post("/suggestions/{id}/undo", community.Undo)
	area.Post("/suggestions/{id}/report", community.Report).Middleware(middleware.ThrottlePerMinute(10))
	area.Post("/suggestions/{id}/block", community.Block)
	area.Post("/unblock", community.Unblock)
	area.Post("/suggestions/{id}/dismiss", community.Dismiss)
	area.Post("/suggestions/{id}/remove", community.Remove)
	area.Post("/suspend", community.Suspend)

	wordLists := group(community.ListPages, "Senarai perkataan")
	wordLists.Get("/lists", community.Lists).WithHead(head.Head{Title: "Senarai perkataan"})
	wordLists.Post("/lists", community.CreateList).Middleware(middleware.ThrottlePerMinute(10))
	wordLists.Get("/lists/{code}", community.EditList).WithHead(head.Head{Title: "Senarai perkataan"})
	wordLists.Post("/lists/{code}", community.RenameList).Middleware(middleware.ThrottlePerMinute(30))
	wordLists.Post("/lists/{code}/words", community.AddToList).Middleware(middleware.ThrottlePerMinute(120))
	wordLists.Post("/lists/{code}/words/{id}/delete", community.DropFromList)
	wordLists.Post("/lists/{code}/delete", community.DeleteList)
	wordLists.Post("/lists/{code}/keep", community.KeepList)
	wordLists.Post("/lists/{code}/remove", community.RemoveList)
	wordLists.Get("/study", community.Study).WithHead(head.Head{Title: "Simpan kemajuan"})
	wordLists.Post("/study", community.SyncStudy).Middleware(middleware.ThrottlePerMinute(10))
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
	signedIn.Get("/bab", admin.BabReview)
	signedIn.Post("/bab/{id}", admin.ChooseBab)
	signedIn.Get("/tasrif", admin.TasrifProblems)
	signedIn.Get("/senses", admin.Senses)
	signedIn.Post("/senses/{id}/keep", admin.KeepSenses)
	signedIn.Post("/senses/{id}/separate", admin.SeparateSense)
	signedIn.Post("/senses/{id}/merge", admin.MergeSense)
	signedIn.Get("/reports", admin.Reports)
	signedIn.Post("/reports/{id}/resolve", admin.ResolveReport)
	signedIn.Get("/grammar", admin.Grammar)
	signedIn.Post("/grammar", admin.AddSentence)
	signedIn.Get("/grammar/{id}", admin.GrammarSentence)
	signedIn.Post("/grammar/{id}/irab", admin.SaveSentenceIrab)
	signedIn.Post("/grammar/{id}/review", admin.ReviewSentence)
}
