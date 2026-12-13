// Package repository is the way to the database: the queries sqlc generates from database/sql, and the conversion of
// their rows into the application's models.
package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"go.laravel.com/db"

	"app/database/queries"
	"app/models"
)

// Queries runs against the connection of the context, joining its transaction when there is one.
func Queries(ctx context.Context) *queries.Queries {
	return queries.New(db.From(ctx))
}

// Found names the table of a missing row, so that a request for it is answered with 404.
func Found(err error, table string) error {
	if errors.Is(err, sql.ErrNoRows) {
		return &db.NotFoundError{Table: table}
	}
	return err
}

// Text is a string that may be absent in the database when empty.
func Text(value string) sql.NullString {
	return sql.NullString{String: value, Valid: value != ""}
}

// ID is a reference that may be absent in the database when zero.
func ID(value int64) sql.NullInt64 {
	return sql.NullInt64{Int64: value, Valid: value != 0}
}

// Revision turns a row into the model.
func Revision(row queries.KnowledgeRevision) (models.EntryRevision, error) {
	revision := models.EntryRevision{
		ID: row.ID, EntryID: row.EntryID, Status: models.RevisionStatus(row.Status), AuthorID: row.AuthorID,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
		Version: number(row.Version), ReviewerID: number(row.ReviewerID), PublisherID: number(row.PublisherID),
	}
	if row.Note.Valid {
		revision.Note = &row.Note.String
	}
	if err := json.Unmarshal(row.Content, &revision.Content); err != nil {
		return revision, fmt.Errorf("read the content of revision %d: %w", row.ID, err)
	}
	if revision.Content.Examples == nil {
		revision.Content.Examples = []models.Example{}
	}
	return revision, nil
}

// Revisions turns rows into models.
func Revisions(rows []queries.KnowledgeRevision) ([]models.EntryRevision, error) {
	revisions := make([]models.EntryRevision, len(rows))
	for i, row := range rows {
		revision, err := Revision(row)
		if err != nil {
			return nil, err
		}
		revisions[i] = revision
	}
	return revisions, nil
}

// Reports turns rows into models.
func Reports(rows []queries.KnowledgeReport) []models.Report {
	reports := make([]models.Report, len(rows))
	for i, row := range rows {
		reports[i] = models.Report{ID: row.ID, EntryID: row.EntryID, Message: row.Message, CreatedAt: row.CreatedAt}
	}
	return reports
}

func number(value sql.NullInt64) *int64 {
	if !value.Valid {
		return nil
	}
	return &value.Int64
}
