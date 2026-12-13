package admin

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/dictionary"
	"app/models"
	"app/services"
)

const (
	mostResults = 40
	mostWaiting = 100
)

// result is one line of the search results.
type result struct {
	ID      int64  `json:"id"`
	Arabic  string `json:"arabic"`
	Malay   string `json:"malay"`
	English string `json:"english"`
}

// Entries searches the dictionary and lists the corrections waiting.
func Entries(r *web.Request) *web.Response {
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	language := dictionary.ChosenLanguage(query, r.URL.Query().Get("language"))

	results, err := find(r, query, language)
	if err != nil {
		return web.Fail(err)
	}
	waiting, err := model.Query[models.EntryRevision]().
		Where("status", "<>", models.Published).
		OrderByDesc("updated_at").
		Limit(mostWaiting).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	published, err := model.Query[models.EntryRevision]().WhereNotNull("version").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Admin"})

	return inertia.Render("admin/Entries", inertia.Props{
		"query":           query,
		"language":        language,
		"results":         results,
		"waiting":         waiting,
		"published_count": published,
	})
}

// find searches the dictionary. A number finds the entry with that id, including one hidden from visitors.
func find(ctx context.Context, query string, language dictionary.Language) ([]result, error) {
	results := []result{}
	if query == "" {
		return results, nil
	}

	if id, ok := dictionary.Number(query); ok {
		entries, err := model.Query[models.Entry]().WhereEq("id", id).Get(ctx)
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			results = append(results, result{entry.ID, entry.Arabic, entry.Malay, entry.English})
		}
		return results, nil
	}

	words, err := services.From(ctx).Dictionary.Current(ctx)
	if err != nil {
		return nil, err
	}
	entries, _ := words.Search(query, language, 0, mostResults)
	for _, entry := range entries {
		results = append(results, result{entry.ID, entry.Arabic, entry.Malay, entry.English})
	}
	return results, nil
}

// NewEntry is the empty form for a word the dictionary does not have yet.
func NewEntry(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditDictionary()); err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Perkataan baru"})

	return inertia.Render("admin/Entry", inertia.Props{
		"id":      nil,
		"entry":   nil,
		"open":    nil,
		"history": []models.EntryRevision{},
		"people":  map[string]string{},
	})
}

// Entry shows what the dictionary holds now, the open correction and the history.
func Entry(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	entry, err := model.Find[models.Entry](r, id)
	if err != nil {
		return web.Fail(err)
	}
	// Publications first, newest first; the copy of the original has no version and comes last.
	revisions, err := model.Query[models.EntryRevision]().
		WhereEq("entry_id", id).
		OrderByRaw("version desc nulls last, id desc").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	staff, err := model.Query[models.User]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var open *models.EntryRevision
	history := []models.EntryRevision{}
	for _, revision := range revisions {
		if revision.Status == models.Published {
			history = append(history, revision)
		} else {
			open = &revision
		}
	}
	people := map[string]string{}
	for _, person := range staff {
		people[strconv.FormatInt(person.ID, 10)] = person.Name
	}

	head.Merge(r, head.Head{Title: "Entri " + strconv.FormatInt(id, 10)})

	return inertia.Render("admin/Entry", inertia.Props{
		"id":      id,
		"entry":   entry,
		"open":    open,
		"history": history,
		"people":  people,
	})
}
