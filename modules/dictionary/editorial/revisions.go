package editorial

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"

	"app/models"
)

// publishingLock is the key of the advisory lock that makes publications take turns.
const publishingLock = 7205190001

// revisionRow is a revision as it is stored; its content is JSON.
type revisionRow struct {
	ID          int64
	EntryID     int64
	Content     db.JSON[models.Content]
	Note        *string
	Status      string
	Version     *int64
	AuthorID    int64
	ReviewerID  *int64
	PublisherID *int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// newRevision is what a revision is written with.
type newRevision struct {
	EntryID     int64
	Content     models.Content
	Note        string
	Status      models.RevisionStatus
	AuthorID    int64
	PublisherID int64
}

func revisions() *db.Query { return db.Table("knowledge.revisions") }

// LockPublishing makes publications take turns until the transaction ends, so versions are handed out in the order
// they become visible.
func LockPublishing(ctx context.Context) error {
	_, err := db.Exec(ctx, "SELECT pg_advisory_xact_lock(?)", publishingLock)
	return err
}

// OpenRevisions are the drafts and reviewed corrections not yet published, the last changed first.
func OpenRevisions(ctx context.Context, most int) ([]models.EntryRevision, error) {
	return read(revisions().WhereNe("status", string(models.Published)).OrderByDesc("updated_at").OrderByDesc("id").
		Limit(most).Get[revisionRow](ctx))
}

// EntryRevisions is the history of one entry, the latest publication first.
func EntryRevisions(ctx context.Context, entryID int64) ([]models.EntryRevision, error) {
	return read(revisions().WhereEq("entry_id", entryID).OrderByRaw("version DESC NULLS LAST").OrderByDesc("id").
		Get[revisionRow](ctx))
}

// AllRevisions is every revision, in the order they were written.
func AllRevisions(ctx context.Context) ([]models.EntryRevision, error) {
	return read(revisions().OrderBy("id").Get[revisionRow](ctx))
}

// Changes are the publications after the given version, oldest first.
func Changes(ctx context.Context, after int64, most int) ([]models.EntryRevision, error) {
	return read(revisions().WhereGt("version", after).OrderBy("version").Limit(most).Get[revisionRow](ctx))
}

// CountPublications is how many corrections have been published.
func CountPublications(ctx context.Context) (int, error) {
	return revisions().WhereNotNull("version").Count(ctx)
}

// read turns stored rows into revisions.
func read(rows []revisionRow, err error) ([]models.EntryRevision, error) {
	if err != nil {
		return nil, err
	}
	result := make([]models.EntryRevision, len(rows))
	for index, row := range rows {
		result[index] = row.revision()
	}
	return result, nil
}

func (row revisionRow) revision() models.EntryRevision {
	content := row.Content.V
	if content.Examples == nil {
		content.Examples = []models.Example{}
	}
	return models.EntryRevision{
		ID: row.ID, EntryID: row.EntryID, Content: content, Note: row.Note, Status: models.RevisionStatus(row.Status),
		Version: row.Version, AuthorID: row.AuthorID, ReviewerID: row.ReviewerID, PublisherID: row.PublisherID,
		CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

// createRevision writes a revision and returns its id.
func createRevision(ctx context.Context, revision newRevision) (int64, error) {
	return revisions().InsertGetID(ctx, db.Values{
		"entry_id": revision.EntryID, "content": db.NewJSON(revision.Content), "note": nullable(revision.Note),
		"status": string(revision.Status), "author_id": revision.AuthorID, "publisher_id": nullableID(revision.PublisherID),
	})
}

// openRevision reads an unpublished revision and holds it until the transaction ends.
func openRevision(ctx context.Context, id int64) (models.EntryRevision, error) {
	row, err := revisions().WhereEq("id", id).WhereNe("status", string(models.Published)).LockForUpdate().
		First[revisionRow](ctx)
	if err != nil {
		return models.EntryRevision{}, err
	}
	return row.revision(), nil
}

// publishRevision gives a revision the next version, which is how the apps learn of it.
func publishRevision(ctx context.Context, id, publisherID int64) error {
	_, err := revisions().WhereEq("id", id).Update(ctx, db.Values{
		"status":       string(models.Published),
		"publisher_id": publisherID,
		"version":      db.Raw("(SELECT coalesce(max(version), 0) + 1 FROM knowledge.revisions)"),
		"updated_at":   time.Now(),
	})
	if err != nil {
		return fmt.Errorf("publish revision %d: %w", id, err)
	}
	return nil
}

// nullable is a text to write to a column that holds NULL rather than an empty text.
func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// nullableID is a reference to write to a column that holds NULL rather than zero.
func nullableID(value int64) any {
	if value == 0 {
		return nil
	}
	return value
}
