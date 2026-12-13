// Package actions is the life of a change to the dictionary: written as a draft, reviewed, then published.
package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/dictionary"
	"app/models"
	"app/services"
)

// publishingLock is held until a transaction ends, so ids and versions are handed out one at a time and versions in
// the order they become visible.
const publishingLock = 7205190001

// Correction is one entry as someone wrote it, with a note about why.
type Correction struct {
	Content models.Content
	Note    string
}

// AddWord starts a new word under the next free id and returns that id. Visitors see nothing until it is published.
func AddWord(ctx context.Context, author models.User, correction Correction) (int64, error) {
	var id int64
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockPublishing(ctx); err != nil {
			return err
		}

		last, err := model.Query[models.Entry]().Max[*int64](ctx, "id")
		if err != nil {
			return err
		}
		id = 1
		if last != nil {
			id = *last + 1
		}

		entry := models.Entry{ID: id, Hidden: true}
		if err := model.Create(ctx, &entry); err != nil {
			return err
		}
		return saveDraft(ctx, author, id, correction)
	})
	return id, err
}

// SaveDraft writes the one unpublished correction of an entry.
func SaveDraft(ctx context.Context, author models.User, entryID int64, correction Correction) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// The lock on the entry keeps two people from each creating the draft.
		if _, err := model.Query[models.Entry]().LockForUpdate().Find(ctx, entryID); err != nil {
			return err
		}
		return saveDraft(ctx, author, entryID, correction)
	})
}

// saveDraft replaces the open draft. Changing a reviewed text makes it a draft again: the review was of the old words.
func saveDraft(ctx context.Context, author models.User, entryID int64, correction Correction) error {
	drafts, err := model.Query[models.EntryRevision]().
		WhereEq("entry_id", entryID).
		Where("status", "<>", models.Published).
		Get(ctx)
	if err != nil {
		return err
	}

	revision := models.EntryRevision{EntryID: entryID}
	if len(drafts) > 0 {
		revision = drafts[0]
	}
	revision.Content = db.NewJSON(dictionary.Tidy(correction.Content))
	revision.AuthorID = author.ID
	revision.Status, revision.ReviewerID = models.Draft, nil
	revision.Note = nil
	if correction.Note != "" {
		revision.Note = &correction.Note
	}

	if revision.ID == 0 {
		return model.Create(ctx, &revision)
	}
	return model.Save(ctx, &revision)
}

// Discard drops a draft, and the word itself if it was new and never published.
func Discard(ctx context.Context, revisionID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		revision, err := openRevision(ctx, revisionID)
		if err != nil {
			return err
		}
		if err := model.Delete(ctx, &revision); err != nil {
			return err
		}

		history, err := model.Query[models.EntryRevision]().WhereEq("entry_id", revision.EntryID).Count(ctx)
		if err != nil || history > 0 {
			return err
		}
		record, err := dictionary.Read(ctx, revision.EntryID)
		if err != nil || !record.Entry.Hidden || len(record.Terms) > 0 {
			return err
		}
		return model.Delete(ctx, &record.Entry)
	})
}

// Review records that someone checked the draft.
func Review(ctx context.Context, reviewer models.User, revisionID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		revision, err := openRevision(ctx, revisionID)
		if err != nil {
			return err
		}
		revision.Status, revision.ReviewerID = models.Reviewed, &reviewer.ID
		return model.Save(ctx, &revision)
	})
}

// Publish puts the correction in front of visitors and apps.
func Publish(ctx context.Context, publisher models.User, revisionID int64) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := lockPublishing(ctx); err != nil {
			return err
		}
		revision, err := openRevision(ctx, revisionID)
		if err != nil {
			return err
		}
		if err := apply(ctx, publisher, revision); err != nil {
			return err
		}

		last, err := model.Query[models.EntryRevision]().Max[*int64](ctx, "version")
		if err != nil {
			return err
		}
		version := int64(1)
		if last != nil {
			version = *last + 1
		}
		revision.Status, revision.PublisherID, revision.Version = models.Published, &publisher.ID, &version
		return model.Save(ctx, &revision)
	})
	if err != nil {
		return err
	}

	if err := services.From(ctx).Dictionary.Refresh(ctx); err != nil {
		return fmt.Errorf("published, but: %w", err)
	}
	return nil
}

// apply replaces what an entry holds with what the revision says.
func apply(ctx context.Context, publisher models.User, revision models.EntryRevision) error {
	if _, err := model.Query[models.Entry]().LockForUpdate().Find(ctx, revision.EntryID); err != nil {
		return err
	}
	record, err := dictionary.Read(ctx, revision.EntryID)
	if err != nil {
		return err
	}
	before, after := record.Content(), revision.Content.V
	if err := keepOriginal(ctx, publisher, record.Entry.ID, before); err != nil {
		return err
	}

	entry := record.Entry
	// The first spelling still finds the word as long as the Arabic itself is unchanged.
	if before.Arabic != after.Arabic {
		entry.ArabicSearch = after.Arabic
	}
	entry.WordType, entry.Root, entry.Plural, entry.Hidden = after.WordType, after.Root, after.Plural, after.Hidden
	if err := model.Save(ctx, &entry); err != nil {
		return err
	}
	return dictionary.Write(ctx, entry.ID, after)
}

// keepOriginal gives an entry's history a copy of how it was before it changes for the first time.
func keepOriginal(ctx context.Context, publisher models.User, entryID int64, content models.Content) error {
	changedBefore, err := model.Query[models.EntryRevision]().
		WhereEq("entry_id", entryID).
		WhereEq("status", models.Published).
		Exists(ctx)
	if err != nil || changedBefore || content.Arabic == "" {
		return err
	}

	note := "Asal"
	now := date.Now(ctx)
	original := models.EntryRevision{
		EntryID: entryID, Content: db.NewJSON(content),
		Note: &note, Status: models.Published, AuthorID: publisher.ID, PublisherID: &publisher.ID,
		CreatedAt: now, UpdatedAt: now,
	}
	return model.Create(ctx, &original)
}

// openRevision reads an unpublished revision and holds it until the transaction ends.
func openRevision(ctx context.Context, id int64) (models.EntryRevision, error) {
	return model.Query[models.EntryRevision]().Where("status", "<>", models.Published).LockForUpdate().Find(ctx, id)
}

func lockPublishing(ctx context.Context) error {
	_, err := db.Exec(ctx, "select pg_advisory_xact_lock($1)", publishingLock)
	return err
}
