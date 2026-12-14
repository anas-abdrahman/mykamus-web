package editorial

import (
	"context"
	"encoding/json"
	"fmt"

	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
	"app/models"
	"app/services"
)

// PublishAll publishes many corrections at once, all or none, and reloads the dictionary once. Each keeps the same
// history as a correction made by hand. An entry with an unpublished draft stops the whole batch, so that nobody's
// work in progress is overwritten.
func PublishAll(ctx context.Context, publisher models.User, corrections map[int64]Correction) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		if err := q.LockPublishing(ctx); err != nil {
			return err
		}
		for id, correction := range corrections {
			content, err := json.Marshal(correction.Content)
			if err != nil {
				return fmt.Errorf("encode the correction of entry %d: %w", id, err)
			}
			revisionID, err := q.CreateRevision(ctx, queries.CreateRevisionParams{
				EntryID: id, Content: content, Note: repository.Text(correction.Note),
				Status: string(models.Draft), AuthorID: publisher.ID,
			})
			if err != nil {
				return fmt.Errorf("entry %d (does it have an open draft?): %w", id, err)
			}
			if err := apply(ctx, publisher, models.EntryRevision{EntryID: id, Content: correction.Content}); err != nil {
				return fmt.Errorf("entry %d: %w", id, err)
			}
			if err := q.PublishRevision(ctx, queries.PublishRevisionParams{
				ID: revisionID, PublisherID: repository.ID(publisher.ID),
			}); err != nil {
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
