package admin

import (
	"context"
	"database/sql"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/database/repository"
	"app/models"
	"app/modules/dictionary"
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
	rows, err := repository.Queries(r).ListOpenRevisions(r, mostWaiting)
	if err != nil {
		return web.Fail(err)
	}
	waiting, err := repository.Revisions(rows)
	if err != nil {
		return web.Fail(err)
	}
	published, err := repository.Queries(r).CountPublications(r)
	if err != nil {
		return web.Fail(err)
	}

	overview, err := overviewOf(r)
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
		"overview":        overview,
	})
}

// find searches the dictionary. A number finds the entry with that id, including one hidden from visitors.
func find(ctx context.Context, query string, language dictionary.Language) ([]result, error) {
	results := []result{}
	if query == "" {
		return results, nil
	}

	if id, ok := dictionary.Number(query); ok {
		record, err := dictionary.Read(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			return results, nil
		}
		if err != nil {
			return nil, err
		}
		content := record.Content()
		return append(results, result{id, content.Arabic, content.Malay, content.English}), nil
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
		"id":         nil,
		"entry":      nil,
		"reports":    []models.Report{},
		"suggestion": nil,
		"open":       nil,
		"history":    []models.EntryRevision{},
		"people":     map[string]string{},
		"relations":  []relation{},
	})
}

// Entry shows what the dictionary holds now, the open correction and the history.
func Entry(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	record, err := dictionary.Read(r, id)
	if err != nil {
		return web.Fail(err)
	}
	// Publications first, newest first; the copy of the original has no version and comes last.
	rows, err := repository.Queries(r).ListEntryRevisions(r, id)
	if err != nil {
		return web.Fail(err)
	}
	revisions, err := repository.Revisions(rows)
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

	reports, err := repository.Queries(r).ListOpenEntryReports(r, id)
	if err != nil {
		return web.Fail(err)
	}

	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	var suggestion *dictionary.Split
	if visible := words.Find(id); visible != nil {
		if split, ok := words.Suggestion(visible); ok {
			suggestion = &split
		}
	}

	related, err := relationsOf(r, words, id)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Entri " + strconv.FormatInt(id, 10)})

	return inertia.Render("admin/Entry", inertia.Props{
		"id":         id,
		"entry":      record.Content(),
		"reports":    repository.Reports(reports),
		"suggestion": suggestion,
		"open":       open,
		"history":    history,
		"people":     people,
		"relations":  related,
	})
}
