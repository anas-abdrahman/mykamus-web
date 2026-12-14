// Package moderation keeps a person from writing for a while.
package moderation

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
	"app/modules/community"
)

// Suspend stops an account from writing for some days; zero days lifts it.
func Suspend(ctx context.Context, viewer community.Viewer, handle string, days int, reason string) error {
	if err := viewer.May(community.Moderate); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		profile, err := q.GetProfileByHandle(ctx, handle)
		if err != nil {
			return repository.Found(err, "community.profiles")
		}
		if profile.UserID == viewer.ID {
			return community.ErrForbidden
		}
		roles, err := q.UserRoles(ctx, profile.UserID)
		if err != nil {
			return err
		}
		for _, role := range roles {
			if role == "admin" {
				return community.ErrForbidden
			}
		}
		if days <= 0 {
			if err := q.LiftSuspensions(ctx, profile.UserID); err != nil {
				return err
			}
			return community.Audit(ctx, viewer.ID, "moderation.lift", "user", profile.UserID, nil)
		}
		if err := q.Suspend(ctx, queries.SuspendParams{
			UserID: profile.UserID, Reason: reason, CreatedBy: viewer.ID,
			Until: time.Now().AddDate(0, 0, days),
		}); err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, "moderation.suspend", "user", profile.UserID,
			map[string]any{"days": days, "reason": reason})
	})
}
