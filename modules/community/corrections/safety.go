package corrections

import (
	"context"
	"slices"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
	"app/modules/community"
)

// This many open reports hide a suggestion until staff have looked.
const hideAt = 3

// Report tells staff that something is wrong with a suggestion. Enough reports hide it until they have looked.
func Report(ctx context.Context, viewer community.Viewer, id int64, reason models.ReportReason, details string) error {
	if err := viewer.May(models.PermissionCreateContent); err != nil {
		return err
	}
	if !slices.Contains(models.ReportReasons(), reason) {
		return community.Invalid{Field: "reason", Message: "Choose a reason."}
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		suggestion, err := find(ctx, id)
		if err != nil {
			return err
		}
		if suggestion.AuthorID == viewer.ID {
			return community.Invalid{Field: "report", Message: "You cannot report your own suggestion."}
		}
		_, err = db.Table(tables.CorrectionReports).InsertOrIgnore(ctx, db.Values{
			"correction_id": id, "reporter_id": viewer.ID, "reason": reason, "details": details,
		})
		if err != nil {
			return err
		}
		open, err := db.Table(tables.CorrectionReports).WhereEq("correction_id", id).
			WhereEq("status", models.ReportOpen).Count(ctx)
		if err != nil || open < hideAt {
			return err
		}
		_, err = correction(id).Update(ctx, db.Values{"hidden": true})
		return err
	})
}

// Dismiss closes the reports of a suggestion and shows it again.
func Dismiss(ctx context.Context, viewer community.Viewer, id int64) error {
	return closeReports(ctx, viewer, id, community.ActionModerationDismiss, func(ctx context.Context) error {
		_, err := correction(id).Update(ctx, db.Values{"hidden": false})
		return err
	})
}

// Remove takes a suggestion out of everyone's sight. One still waiting is rejected. A published change is not undone
// by this: that is what Undo is for.
func Remove(ctx context.Context, viewer community.Viewer, id int64) error {
	return closeReports(ctx, viewer, id, community.ActionModerationRemove, func(ctx context.Context) error {
		if _, err := correction(id).Update(ctx, db.Values{"hidden": true, "note": ""}); err != nil {
			return err
		}
		_, err := correction(id).WhereEq("status", models.CorrectionPending).
			Update(ctx, db.Values{"status": models.CorrectionRejected})
		return err
	})
}

// closeReports runs what staff decided about a suggestion and closes its reports, as one act in the audit log.
func closeReports(ctx context.Context, viewer community.Viewer, id int64, action community.AuditAction,
	decision func(context.Context) error) error {
	if err := viewer.May(models.PermissionModerate); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := decision(ctx); err != nil {
			return err
		}
		_, err := db.Table(tables.CorrectionReports).WhereEq("correction_id", id).
			Update(ctx, db.Values{"status": models.ReportClosed})
		if err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, action, community.SubjectCorrection, id, nil)
	})
}

// Block hides from a member everything the author of one suggestion writes.
func Block(ctx context.Context, viewer community.Viewer, id int64) error {
	if !viewer.SignedIn() {
		return community.ErrSignIn
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		suggestion, err := find(ctx, id)
		if err != nil {
			return err
		}
		if suggestion.AuthorID == viewer.ID {
			return community.Invalid{Field: "block", Message: "You cannot block yourself."}
		}
		_, err = db.Table(tables.Blocks).InsertOrIgnore(ctx, db.Values{"blocker_id": viewer.ID, "blocked_id": suggestion.AuthorID})
		return err
	})
}

// Blocked is one person a member has blocked.
type Blocked struct {
	Handle string `json:"handle"`
}

// Blocks lists who the member has blocked.
func Blocks(ctx context.Context, userID int64) ([]Blocked, error) {
	return db.Table(tables.Blocks+" as block").
		Join(tables.Profiles+" as profile", "profile.user_id", "=", "block.blocked_id").
		Select("profile.handle").
		WhereEq("block.blocker_id", userID).
		OrderBy("profile.handle").
		Get[Blocked](ctx)
}

// Unblock shows a person's suggestions again.
func Unblock(ctx context.Context, viewer community.Viewer, handle string) error {
	if !viewer.SignedIn() {
		return community.ErrSignIn
	}
	blocked := db.Table(tables.Profiles).Select("user_id").WhereEq("handle", handle)
	_, err := db.Table(tables.Blocks).WhereEq("blocker_id", viewer.ID).WhereIn("blocked_id", blocked).Delete(ctx)
	return err
}
