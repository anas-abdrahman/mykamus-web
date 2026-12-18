// Package editorial is the life of a change to the dictionary: written as a draft, reviewed, then published.
package editorial

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"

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
		if id, err = dictionary.CreateHiddenEntry(ctx); err != nil {
			return err
		}
		return saveDraft(ctx, author, id, correction)
	})
	return id, err
}

// SaveDraft writes the one unpublished correction of an entry. Changing a reviewed text makes it a draft again.
func SaveDraft(ctx context.Context, author models.User, entryID int64, correction Correction) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := dictionary.LockEntry(ctx, entryID); err != nil {
			return err
		}
		return saveDraft(ctx, author, entryID, correction)
	})
}

func saveDraft(ctx context.Context, author models.User, entryID int64, correction Correction) error {
	content := dictionary.Tidy(correction.Content)
	// A changed text is a draft again: the review was of the old words. The caller holds the entry, so no other
	// draft of it can be written in between.
	updated, err := revisions().WhereEq("entry_id", entryID).WhereNe("status", string(models.Published)).
		Update(ctx, db.Values{
			"content": db.NewJSON(content), "note": nullable(correction.Note), "status": string(models.Draft),
			"author_id": author.ID, "reviewer_id": nil, "updated_at": time.Now(),
		})
	if err != nil || updated > 0 {
		return err
	}
	_, err = createRevision(ctx, newRevision{
		EntryID: entryID, Content: content, Note: correction.Note, Status: models.Draft, AuthorID: author.ID,
	})
	return err
}

// Discard drops a draft, and the word itself if it was new and never published.
func Discard(ctx context.Context, revisionID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		revision, err := openRevision(ctx, revisionID)
		if err != nil {
			return err
		}
		if _, err := revisions().WhereEq("id", revision.ID).Delete(ctx); err != nil {
			return err
		}

		history, err := revisions().WhereEq("entry_id", revision.EntryID).Exists(ctx)
		if err != nil || history {
			return err
		}
		record, err := dictionary.Read(ctx, revision.EntryID)
		if err != nil || !record.Entry.Hidden || len(record.Terms) > 0 {
			return err
		}
		return dictionary.DeleteEntry(ctx, record.Entry.ID)
	})
}

// Review records that someone checked the draft.
func Review(ctx context.Context, reviewer models.User, revisionID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		revision, err := openRevision(ctx, revisionID)
		if err != nil {
			return err
		}
		_, err = revisions().WhereEq("id", revision.ID).Update(ctx, db.Values{
			"status": string(models.Reviewed), "reviewer_id": reviewer.ID, "updated_at": time.Now(),
		})
		return err
	})
}

// Publish puts the correction in front of visitors and apps.
func Publish(ctx context.Context, publisher models.User, revisionID int64) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := LockPublishing(ctx); err != nil {
			return err
		}
		revision, err := openRevision(ctx, revisionID)
		if err != nil {
			return err
		}
		if err := apply(ctx, publisher, revision); err != nil {
			return err
		}
		return publishRevision(ctx, revision.ID, publisher.ID)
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
	id, err := createRevision(ctx, newRevision{
		EntryID: entryID, Content: content, Note: correction.Note, Status: models.Published,
		AuthorID: author.ID, PublisherID: publisher.ID,
	})
	if err != nil {
		return err
	}
	return publishRevision(ctx, id, publisher.ID)
}

// apply replaces what an entry holds with what the revision says.
func apply(ctx context.Context, publisher models.User, revision models.EntryRevision) error {
	if err := dictionary.LockEntry(ctx, revision.EntryID); err != nil {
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
	changedBefore, err := revisions().WhereEq("entry_id", entryID).WhereEq("status", string(models.Published)).Exists(ctx)
	if err != nil || changedBefore || content.Arabic == "" {
		return err
	}
	_, err = createRevision(ctx, newRevision{
		EntryID: entryID, Content: content, Note: "Asal", Status: models.Published,
		AuthorID: publisher.ID, PublisherID: publisher.ID,
	})
	return err
}
