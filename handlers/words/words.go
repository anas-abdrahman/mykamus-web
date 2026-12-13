// Package words shows the page of one word.
package words

import (
	"fmt"
	"math/rand/v2"
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/modules/dictionary"
	"app/services"
)

// Show is one word, at an address such as /word/41204-buku.
func Show(r *web.Request) *web.Response {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	entry := words.BySlug(r.PathValue("slug"))
	if entry == nil {
		return web.Abort(http.StatusNotFound)
	}

	head.Merge(r, describe(entry, config.From(r).App.URL))

	return inertia.Render("Word", inertia.Props{"entry": entry, "detail": words.Detail(entry)})
}

// Random goes to a different word every time.
func Random(r *web.Request) *web.Response {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	entry := words.At(rand.Uint64())
	if entry == nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.Redirect("/word/" + entry.Slug)
}

// describe tells search engines and chat apps what the page holds.
func describe(entry *dictionary.Entry, url string) head.Head {
	title := entry.Title()
	meanings := fmt.Sprintf("Malay: %s. English: %s.", entry.Malay, entry.English)

	return head.Head{
		Title:       title + " — " + entry.Malay,
		Description: title + " — " + meanings,
		Images: []head.Image{{
			URL:    "/og/" + entry.Slug,
			Alt:    fmt.Sprintf("%s: %s in Malay, %s in English", title, entry.Malay, entry.English),
			Width:  1200,
			Height: 630,
		}},
		Schemas: []head.Schema{jsonld.Thing{
			"@type":       "DefinedTerm",
			"name":        title,
			"description": meanings,
			"inLanguage":  "ar",
			"url":         url + "/word/" + entry.Slug,
			"inDefinedTermSet": map[string]any{
				"@type": "DefinedTermSet",
				"name":  "MyKamus Arabic–Malay–English dictionary",
				"url":   url + "/",
			},
		}},
	}
}
