// Package moderation keeps a person from writing for a while.
package moderation

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/tables"
	"app/models"
	"app/modules/community"
)

// Suspend stops an account from writing for some days; zero days lifts it. Nobody suspends themselves or an admin.
func Suspend(ctx context.Context, viewer community.Viewer, handle string, days int, reason string) error {
	if err := viewer.May(models.PermissionModerate); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		userID, err := db.Table(tables.Profiles).WhereEq("handle", handle).Value[int64](ctx, "user_id")
		if err != nil {
			return err
		}
		if userID == viewer.ID {
			return community.ErrForbidden
		}
		admin, err := model.Query[models.User]().WhereEq("id", userID).WhereEq("role", string(models.Admin)).Exists(ctx)
		if err != nil {
			return err
		}
		if admin {
			return community.ErrForbidden
		}

		suspensions := db.Table(tables.Suspensions)
		if days <= 0 {
			if _, err := suspensions.WhereEq("user_id", userID).WhereFuture("until").Update(ctx, db.Values{"until": time.Now()}); err != nil {
				return err
			}
			return community.Audit(ctx, viewer.ID, community.ActionModerationLift, community.SubjectUser, userID, nil)
		}
		err = suspensions.Insert(ctx, db.Values{
			"user_id": userID, "reason": reason, "until": time.Now().AddDate(0, 0, days), "created_by": viewer.ID,
		})
		if err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, community.ActionModerationSuspend, community.SubjectUser, userID,
			map[string]any{"days": days, "reason": reason})
	})
}
