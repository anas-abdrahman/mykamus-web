// Package editorial is the life of a change to the dictionary: written as a draft, reviewed, then published.
package editorial

import (
	"context"
	"encoding/json"
	"fmt"

	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
	"app/models"
	"app/modules/dictionary"
	"app/services"
)

// Correction is one entry as someone wrote it, with a note about why.
type Correction struct {
	Content models.Content
	Note    string
}

// AddWord starts a new word under the next free id and returns that id. Visitors see nothing until it is published.
func AddWord(ctx context.Context, author models.User, correction Correction) (int64, error) {
	var id int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if id, err = repository.Queries(ctx).CreateEntry(ctx); err != nil {
			return err
		}
		return saveDraft(ctx, author, id, correction)
	})
	return id, err
}

// SaveDraft writes the one unpublished correction of an entry. Changing a reviewed text makes it a draft again.
func SaveDraft(ctx context.Context, author models.User, entryID int64, correction Correction) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := repository.Queries(ctx).LockEntry(ctx, entryID); err != nil {
			return repository.Found(err, "lexicon.entries")
		}
		return saveDraft(ctx, author, entryID, correction)
	})
}

func saveDraft(ctx context.Context, author models.User, entryID int64, correction Correction) error {
	content, err := json.Marshal(dictionary.Tidy(correction.Content))
	if err != nil {
		return fmt.Errorf("encode the correction: %w", err)
	}
	note := repository.Text(correction.Note)
	// A changed text is a draft again: the review was of the old words. The caller holds the entry, so no other
	// draft of it can be written in between.
	updated, err := db.Exec(ctx, `UPDATE knowledge.revisions SET content = ?, note = ?, status = 'draft', author_id = ?,
    reviewer_id = NULL, updated_at = now()
WHERE entry_id = ? AND status <> 'published'`, string(content), note, author.ID, entryID)
	if err != nil {
		return err
	}
	if changed, err := updated.RowsAffected(); err != nil || changed > 0 {
		return err
	}
	_, err = db.Exec(ctx, "INSERT INTO knowledge.revisions (entry_id, content, note, status, author_id) VALUES (?, ?, ?, 'draft', ?)",
		entryID, string(content), note, author.ID)
	return err
}

// Discard drops a draft, and the word itself if it was new and never published.
func Discard(ctx context.Context, revisionID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		revision, err := openRevision(ctx, revisionID)
		if err != nil {
			return err
		}
		if err := q.DeleteRevision(ctx, revision.ID); err != nil {
			return err
		}

		history, err := q.CountEntryRevisions(ctx, revision.EntryID)
		if err != nil || history > 0 {
			return err
		}
		record, err := dictionary.Read(ctx, revision.EntryID)
		if err != nil || !record.Entry.Hidden || len(record.Terms) > 0 {
			return err
		}
		return q.DeleteEntry(ctx, record.Entry.ID)
	})
}

// Review records that someone checked the draft.
func Review(ctx context.Context, reviewer models.User, revisionID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		revision, err := openRevision(ctx, revisionID)
		if err != nil {
			return err
		}
		return repository.Queries(ctx).ReviewRevision(ctx, queries.ReviewRevisionParams{
			ID: revision.ID, ReviewerID: repository.ID(reviewer.ID),
		})
	})
}

// Publish puts the correction in front of visitors and apps.
func Publish(ctx context.Context, publisher models.User, revisionID int64) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		if err := q.LockPublishing(ctx); err != nil {
			return err
		}
		revision, err := openRevision(ctx, revisionID)
		if err != nil {
			return err
		}
		if err := apply(ctx, publisher, revision); err != nil {
			return err
		}
		return q.PublishRevision(ctx, queries.PublishRevisionParams{
			ID: revision.ID, PublisherID: repository.ID(publisher.ID),
		})
	})
	if err != nil {
		return err
	}

	if err := services.From(ctx).Dictionary.Refresh(ctx); err != nil {
		return fmt.Errorf("published, but: %w", err)
	}
	return nil
}

// PublishContent publishes a change that needed no draft, such as one the community agreed on. The caller runs it
// inside a transaction that holds LockPublishing and the entry, and refreshes the dictionary after it commits. A draft
// an admin has open for the entry is left alone.
func PublishContent(ctx context.Context, author, publisher models.User, entryID int64, correction Correction) error {
	q := repository.Queries(ctx)
	record, err := dictionary.Read(ctx, entryID)
	if err != nil {
		return err
	}
	if err := keepOriginal(ctx, publisher, entryID, record.Content()); err != nil {
		return err
	}
	content := dictionary.Tidy(correction.Content)
	if err := dictionary.Write(ctx, record, content); err != nil {
		return err
	}
	encoded, err := json.Marshal(content)
	if err != nil {
		return fmt.Errorf("encode the correction: %w", err)
	}
	id, err := q.CreateRevision(ctx, queries.CreateRevisionParams{
		EntryID: entryID, Content: encoded, Note: repository.Text(correction.Note), Status: string(models.Published),
		AuthorID: author.ID, PublisherID: repository.ID(publisher.ID),
	})
	if err != nil {
		return err
	}
	// Gives it the next version, which is how the apps learn of it.
	return q.PublishRevision(ctx, queries.PublishRevisionParams{ID: id, PublisherID: repository.ID(publisher.ID)})
}

// apply replaces what an entry holds with what the revision says.
func apply(ctx context.Context, publisher models.User, revision models.EntryRevision) error {
	if _, err := repository.Queries(ctx).LockEntry(ctx, revision.EntryID); err != nil {
		return err
	}
	record, err := dictionary.Read(ctx, revision.EntryID)
	if err != nil {
		return err
	}
	if err := keepOriginal(ctx, publisher, record.Entry.ID, record.Content()); err != nil {
		return err
	}
	return dictionary.Write(ctx, record, revision.Content)
}

// keepOriginal gives an entry's history a copy of how it was before it changes for the first time.
func keepOriginal(ctx context.Context, publisher models.User, entryID int64, content models.Content) error {
	q := repository.Queries(ctx)
	changedBefore, err := q.HasPublishedRevision(ctx, entryID)
	if err != nil || changedBefore || content.Arabic == "" {
		return err
	}

	encoded, err := json.Marshal(content)
	if err != nil {
		return fmt.Errorf("encode the original: %w", err)
	}
	_, err = q.CreateRevision(ctx, queries.CreateRevisionParams{
		EntryID: entryID, Content: encoded, Note: repository.Text("Asal"), Status: string(models.Published),
		AuthorID: publisher.ID, PublisherID: repository.ID(publisher.ID),
	})
	return err
}

// openRevision reads an unpublished revision and holds it until the transaction ends.
func openRevision(ctx context.Context, id int64) (models.EntryRevision, error) {
	row, err := repository.Queries(ctx).LockOpenRevision(ctx, id)
	if err != nil {
		return models.EntryRevision{}, repository.Found(err, "knowledge.revisions")
	}
	return repository.Revision(row)
}
