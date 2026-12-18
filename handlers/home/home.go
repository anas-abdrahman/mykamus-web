// Package home shows the front page, which is also the search results.
package home

import (
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/modules/dictionary"
	"app/services"
)

const pageSize = 30

// examplesShown is how many phrases a result card shows under its word.
const examplesShown = 2

// Alternative is another language in which a fruitless search does match.
type alternative struct {
	Code  dictionary.Language `json:"code"`
	Label string              `json:"label"`
	Count int                 `json:"count"`
}

var languages = []alternative{
	{Code: dictionary.Arabic, Label: "Arabic"},
	{Code: dictionary.Malay, Label: "Melayu"},
	{Code: dictionary.English, Label: "English"},
}

// Show is the front page, with the results when a query is given.
func Show(r *web.Request) *web.Response {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}

	query := strings.TrimSpace(r.URL.Query().Get("query"))
	language := dictionary.Arabic
	if query != "" || r.URL.Query().Has("language") {
		language = dictionary.ChosenLanguage(query, r.URL.Query().Get("language"))
	}

	results, total := []*dictionary.Entry{}, 0
	alternatives, suggestions := []alternative{}, []string{}
	var nextOffset *int
	var today *dictionary.Entry

	if query == "" {
		today = words.OfTheDay(date.Now(r))
		head.Merge(r, frontPage(config.From(r).App.URL))
	} else {
		head.Merge(r, head.Head{Title: query, Robots: "noindex, follow"})

		results, total = words.Grouped(query, language, 0, pageSize)
		if total > pageSize {
			next := pageSize
			nextOffset = &next
		}
		if total == 0 {
			alternatives = otherLanguages(words, query, language)
			suggestions = words.DidYouMean(query, language, 3)
		}
	}

	return inertia.Render("Home", inertia.Props{
		"language":     language,
		"query":        query,
		"results":      results,
		"examples":     words.ExamplesOf(results, query, language, examplesShown),
		"relevance":    words.Relevance(results, query, language),
		"similar":      words.Synonyms(query, language),
		"result_count": total,
		"next_offset":  nextOffset,
		"alternatives": alternatives,
		"suggestions":  suggestions,
		"today":        today,
		"total":        words.Len(),
		"word_forms":   services.From(r).Tasrif,
	})
}

func otherLanguages(words *dictionary.Dictionary, query string, chosen dictionary.Language) []alternative {
	found := []alternative{}
	for _, other := range languages {
		if other.Code == chosen {
			continue
		}
		if _, count := words.Search(query, other.Code, 0, 0); count > 0 {
			other.Count = count
			found = append(found, other)
		}
	}
	return found
}

// frontPage lets Google show a search box for the site in its results.
func frontPage(url string) head.Head {
	return head.Head{
		Title:         "MyKamus — Arabic · Malay · English Dictionary",
		TitleTemplate: "%s",
		Schemas: []head.Schema{jsonld.Thing{
			"@type": "WebSite",
			"name":  "MyKamus",
			"url":   url + "/",
			"potentialAction": map[string]any{
				"@type":       "SearchAction",
				"target":      url + "/?query={search_term_string}",
				"query-input": "required name=search_term_string",
			},
		}},
	}
}
