package editorial

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	"app/models"
	"app/services"
)

// PublishAll publishes many corrections at once, all or none, and reloads the dictionary once. Each keeps the same
// history as a correction made by hand. An entry with an unpublished draft stops the whole batch, so that nobody's
// work in progress is overwritten.
func PublishAll(ctx context.Context, publisher models.User, corrections map[int64]Correction) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := LockPublishing(ctx); err != nil {
			return err
		}
		for id, correction := range corrections {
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
	})
	if err != nil {
		return err
	}
	if err := services.From(ctx).Dictionary.Refresh(ctx); err != nil {
		return fmt.Errorf("published, but: %w", err)
	}
	return nil
}
