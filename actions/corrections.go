// Package actions is the life of a change to the dictionary: written as a draft, reviewed, then published.
package actions

import (
	"context"
	"fmt"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// publishingLock is held until a transaction ends, so ids and versions are handed out one at a time and versions in
// the order they become visible.
const publishingLock = 7205190001

// Words is one entry as an admin typed it.
type Words struct {
	Arabic  string
	Form    string
	Malay   string
	English string
	Hidden  bool
	Note    string
}

// AddWord starts a new word under the next free id and returns that id. Visitors see nothing until it is published.
func AddWord(ctx context.Context, author models.User, words Words) (int64, error) {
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
		return saveDraft(ctx, author, id, words)
	})
	return id, err
}

// SaveDraft writes the one unpublished correction of an entry.
func SaveDraft(ctx context.Context, author models.User, entryID int64, words Words) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		// The lock on the entry keeps two people from each creating the draft.
		if _, err := model.Query[models.Entry]().LockForUpdate().Find(ctx, entryID); err != nil {
			return err
		}
		return saveDraft(ctx, author, entryID, words)
	})
}

// saveDraft replaces the open draft. Changing a reviewed text makes it a draft again: the review was of the old words.
func saveDraft(ctx context.Context, author models.User, entryID int64, words Words) error {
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
	revision.Arabic, revision.Form, revision.Malay, revision.English = words.Arabic, words.Form, words.Malay, words.English
	revision.Hidden, revision.AuthorID = words.Hidden, author.ID
	revision.Status, revision.ReviewerID = models.Draft, nil
	revision.Note = nil
	if words.Note != "" {
		revision.Note = &words.Note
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
		entry, err := model.Find[models.Entry](ctx, revision.EntryID)
		if err != nil || !entry.Hidden || entry.Arabic != "" {
			return err
		}
		return model.Delete(ctx, &entry)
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
		entry, err := model.Query[models.Entry]().LockForUpdate().Find(ctx, revision.EntryID)
		if err != nil {
			return err
		}
		if err := keepOriginal(ctx, publisher, entry); err != nil {
			return err
		}

		// The shipped spelling still finds the word as long as the Arabic itself is unchanged.
		if entry.Arabic != revision.Arabic {
			entry.ArabicSearch = revision.Arabic
		}
		entry.Arabic, entry.Form, entry.Malay, entry.English = revision.Arabic, revision.Form, revision.Malay, revision.English
		entry.Hidden = revision.Hidden
		if err := model.Save(ctx, &entry); err != nil {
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

// keepOriginal gives an entry's history a copy of how it was before it changes for the first time.
func keepOriginal(ctx context.Context, publisher models.User, entry models.Entry) error {
	changedBefore, err := model.Query[models.EntryRevision]().
		WhereEq("entry_id", entry.ID).
		WhereEq("status", models.Published).
		Exists(ctx)
	if err != nil || changedBefore || entry.Arabic == "" {
		return err
	}

	note := "Asal"
	now := date.Now(ctx)
	original := models.EntryRevision{
		EntryID: entry.ID,
		Arabic:  entry.Arabic, Form: entry.Form, Malay: entry.Malay, English: entry.English, Hidden: entry.Hidden,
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
