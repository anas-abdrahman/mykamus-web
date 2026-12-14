package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/acceptedanswers"
	"app/handlers/accounts"
	"app/handlers/answers"
	"app/handlers/api"
	"app/handlers/articles"
	"app/handlers/auditlog"
	"app/handlers/bookmarks"
	"app/handlers/cases"
	"app/handlers/citations"
	"app/handlers/comments"
	"app/handlers/contents"
	"app/handlers/follows"
	"app/handlers/groups"
	"app/handlers/knowledgearticles"
	"app/handlers/likes"
	"app/handlers/memberships"
	"app/handlers/notifications"
	"app/handlers/profiles"
	"app/handlers/proposals"
	"app/handlers/publications"
	"app/handlers/questions"
	"app/handlers/reports"
	"app/handlers/reviews"
	"app/handlers/roles"
	"app/handlers/shares"
	"app/handlers/suspensions"
	"app/handlers/tokens"
	"app/handlers/verifications"
	"app/handlers/votes"
	"app/handlers/words"
)

// API is the public, read-only dictionary API and the community API.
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

	// The community: reading needs no account; writing needs a bearer token.
	open := v1.Prefix("/community").Middleware(web.MiddlewareFunc(api.CommunityOpen))
	open.Post("/accounts", accounts.Store).Middleware(middleware.ThrottlePerMinute(5))
	open.Post("/tokens", tokens.Store)
	open.Post("/google", accounts.Google).Middleware(middleware.ThrottlePerMinute(10))
	open.Get("/questions", questions.Index)
	open.Get("/questions/{id}", questions.Show)
	open.Get("/articles", articles.Index)
	open.Get("/articles/{id}", articles.Show)
	open.Get("/contents/{id}/citations", citations.Index)
	open.Get("/knowledge", knowledgearticles.Index)
	open.Get("/knowledge/{id}", knowledgearticles.Show)
	open.Get("/groups/{slug}", groups.Show)
	open.Get("/members/{handle}", profiles.Show)
	open.Post("/contents/{id}/shares", shares.Store)

	member := open.Middleware(auth.Via(api.TokenGuard))
	member.Delete("/tokens", tokens.Destroy)
	member.Delete("/account", accounts.Destroy)
	member.Put("/profile", profiles.Update)
	member.Post("/questions", questions.Store)
	member.Post("/questions/{id}/answers", answers.Store)
	member.Post("/articles", articles.Store)
	member.Put("/contents/{id}", contents.Update)
	member.Delete("/contents/{id}", contents.Destroy)
	member.Post("/contents/{id}/publication", publications.Store)
	member.Post("/contents/{id}/comments", comments.Store)
	member.Post("/contents/{id}/accept", acceptedanswers.Store)
	member.Put("/contents/{id}/vote", votes.Update)
	member.Post("/contents/{id}/like", likes.Store)
	member.Delete("/contents/{id}/like", likes.Destroy)
	member.Post("/contents/{id}/bookmark", bookmarks.Store)
	member.Delete("/contents/{id}/bookmark", bookmarks.Destroy)
	member.Get("/bookmarks", bookmarks.Index)
	member.Post("/words/{id}/bookmark", bookmarks.StoreWord)
	member.Delete("/words/{id}/bookmark", bookmarks.DestroyWord)
	member.Post("/contents/{id}/reports", reports.Store)
	member.Post("/contents/{id}/citations", citations.Store)
	member.Post("/contents/{id}/verification", verifications.Store)
	member.Delete("/contents/{id}/verification", verifications.Destroy)
	member.Post("/groups", groups.Store)
	member.Post("/groups/{slug}/membership", memberships.Store)
	member.Delete("/groups/{slug}/membership", memberships.Destroy)
	member.Put("/groups/{slug}/members/{handle}", memberships.Update)
	member.Post("/members/{handle}/follow", follows.Store)
	member.Delete("/members/{handle}/follow", follows.Destroy)
	member.Get("/notifications", notifications.Index)
	member.Put("/notifications", notifications.Update)
	member.Post("/proposals", proposals.Store)
	member.Get("/proposals", proposals.Index)
	member.Put("/proposals/{id}", proposals.Update)
	member.Delete("/knowledge/{id}", knowledgearticles.Destroy)
	member.Post("/knowledge/{id}/citations", citations.StoreForKnowledge)
	member.Put("/reviews/{kind}/{id}", reviews.Update)
	member.Put("/members/{handle}/roles", roles.Update)
	member.Get("/moderation/cases", cases.Index)
	member.Put("/moderation/cases/{id}", cases.Update)
	member.Post("/members/{handle}/suspension", suspensions.Store)
	member.Delete("/members/{handle}/suspension", suspensions.Destroy)
	member.Get("/moderation/log", auditlog.Index)
}
