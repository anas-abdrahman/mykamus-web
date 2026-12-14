package admin

import (
	"encoding/json"
	"io"

	"go.laravel.com/auth"
	"go.laravel.com/web"

	"app/database/repository"
	"app/models"
)

// Export is every correction as one file, to keep a copy away from the server.
func Export(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditDictionary()); err != nil {
		return web.Fail(err)
	}
	rows, err := repository.Queries(r).ListRevisions(r)
	if err != nil {
		return web.Fail(err)
	}
	revisions, err := repository.Revisions(rows)
	if err != nil {
		return web.Fail(err)
	}

	return web.StreamDownload("mykamus-corrections.json", func(w io.Writer) error {
		encoder := json.NewEncoder(w)
		encoder.SetEscapeHTML(false)
		encoder.SetIndent("", "  ")
		return encoder.Encode(revisions)
	})
}
