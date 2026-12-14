// Package words shows the page of one word.
package words

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/modules/community/corrections"
	"app/modules/dictionary"
	"app/modules/dictionary/relations"
	"app/modules/linguistics/arabic/sarf"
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

	related, err := Related(r, words, entry.ID)
	if err != nil {
		return web.Fail(err)
	}

	checked := false
	if services.From(r).Community {
		if checked, err = corrections.Checked(r, entry.ID); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Word", inertia.Props{
		"entry": entry, "detail": words.Detail(entry), "related": related, "checked": checked,
		"tasrif": Tasrif(r, entry),
	})
}

// Tasrif conjugates the word when it is a verb the rules cover and tasrif is switched on; otherwise nil.
func Tasrif(ctx context.Context, entry *dictionary.Entry) *sarf.Table {
	if !services.From(ctx).Tasrif {
		return nil
	}
	verb, verbText, err := sarf.ParsePhrase(entry.Arabic)
	if err != nil {
		return nil
	}
	table, err := sarf.Conjugate(verb)
	if err != nil {
		return nil
	}
	if verbText != entry.Arabic {
		table.PhraseVerb = verbText
	}
	return &table
}

// RelatedWord is a word with a verified relation to another.
type RelatedWord struct {
	Relation string            `json:"relation"`
	Word     *dictionary.Entry `json:"word"`
}

// Related lists the words a person has verified as related. Words hidden from visitors are left out.
func Related(ctx context.Context, words *dictionary.Dictionary, id int64) ([]RelatedWord, error) {
	links, err := relations.Of(ctx, id)
	if err != nil {
		return nil, err
	}
	related := []RelatedWord{}
	for _, link := range links {
		if word := words.Find(link.EntryID); word != nil {
			related = append(related, RelatedWord{link.Relation, word})
		}
	}
	return related, nil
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
