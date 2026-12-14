// Package articles is what members publish.
package articles

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/modules/community/content"
)

// Article is a text a member publishes.
type Article struct {
	Title      string `json:"title"`
	Body       string `json:"body"`
	Language   string `json:"language"`
	Topic      string `json:"topic"`
	Visibility string `json:"visibility"`
	Group      string `json:"group"`
	Kind       string `json:"kind"`
	Summary    string `json:"summary"`
	Draft      bool   `json:"draft"`
}

// Rules says what the form must hold.
func (f *Article) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(200)),
		rule.Field(&f.Body, rule.Required, rule.Max(100000)),
		rule.Field(&f.Language, rule.Required, rule.Max(10)),
		rule.Field(&f.Topic, rule.In("general", "lexicon", "morphology", "grammar", "balaghah", "translation", "learning")),
		rule.Field(&f.Visibility, rule.In("public", "unlisted", "private")),
		rule.Field(&f.Kind, rule.In("article", "note", "tutorial", "material")),
		rule.Field(&f.Summary, rule.Max(500)),
	)
}

// Index lists public articles, a group's, or the viewer's own.
func Index(r *web.Request) *web.Response {
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	query := r.URL.Query()
	return api.Answer(content.List(r, viewer, content.Listing{
		Kind: content.Article, Search: query.Get("query"), Topic: query.Get("topic"), Group: query.Get("group"),
		Mine: query.Get("mine") == "1", Page: api.Page(r),
	}))
}

// Show returns one article with its comments.
func Show(r *web.Request) *web.Response {
	id, missing := api.ID(r)
	if missing != nil {
		return missing
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	return api.Answer(content.Show(r, viewer, content.Article, id))
}

// Store writes an article.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Article]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := api.Viewer(r)
	if err != nil {
		return api.Refuse(err)
	}
	post := content.Post{
		Title: form.Title, Body: form.Body, Language: form.Language, Topic: form.Topic, Visibility: form.Visibility,
		Group: form.Group, ArticleKind: form.Kind, Summary: form.Summary, Draft: form.Draft,
	}
	if post.Topic == "" {
		post.Topic = "general"
	}
	if post.Visibility == "" {
		post.Visibility = content.Public
	}
	if post.ArticleKind == "" {
		post.ArticleKind = "article"
	}
	return api.Made(content.Write(r, viewer, post))
}
