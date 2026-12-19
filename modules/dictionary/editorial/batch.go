package editorial

import (
	"context"
	"fmt"
	"maps"
	"slices"

	"go.laravel.com/db"

	"app/models"
	"app/services"
)

// PublishAll publishes many corrections at once, all or none, and reloads the dictionary once. Each keeps the same
// history as a correction made by hand. An entry with an unpublished draft stops the whole batch, so that nobody's
// work in progress is overwritten.
func PublishAll(ctx context.Context, publisher models.User, corrections map[int64]Correction) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		return PublishAllIn(ctx, publisher, corrections)
	})
	if err != nil {
		return err
	}
	return Reload(ctx)
}

// Reload makes the dictionary read what was published. Call it after the transaction that published has committed;
// a failure here means the change is saved but visitors do not see it yet.
func Reload(ctx context.Context) error {
	if err := services.From(ctx).Dictionary.Refresh(ctx); err != nil {
		return fmt.Errorf("published, but: %w", err)
	}
	return nil
}

// PublishAllIn is PublishAll for a caller that has a transaction of its own, so that what it changes besides stays
// with the publication, all or none. It takes the publishing lock first and does not reload the dictionary: the
// caller does that with Reload once its transaction has committed.
func PublishAllIn(ctx context.Context, publisher models.User, corrections map[int64]Correction) error {
	if err := LockPublishing(ctx); err != nil {
		return err
	}
	// In the order of the ids, so versions are handed out the same way every time.
	for _, id := range slices.Sorted(maps.Keys(corrections)) {
		correction := corrections[id]
		revisionID, err := createRevision(ctx, newRevision{
			EntryID: id, Content: correction.Content, Note: correction.Note, Status: models.Draft,
			AuthorID: publisher.ID,
		})
		if err != nil {
			return fmt.Errorf("entry %d (does it have an open draft?): %w", id, err)
		}
		if err := apply(ctx, publisher, models.EntryRevision{EntryID: id, Content: correction.Content}); err != nil {
			return fmt.Errorf("entry %d: %w", id, err)
		}
		if err := publishRevision(ctx, revisionID, publisher.ID); err != nil {
			return err
		}
	}
	return nil
}
