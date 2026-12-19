package access

import (
	"context"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
	"app/modules/community"
)

// TermsVersion goes up when the terms of use change in a way members must agree to again.
const TermsVersion = 1

// Accepted reports whether a member agreed to the current terms of use.
func Accepted(ctx context.Context, userID int64) (bool, error) {
	return db.Table(tables.TermsAcceptances).WhereEq("user_id", userID).WhereEq("version", TermsVersion).Exists(ctx)
}

// Accept records that a member agrees to the current terms of use.
func Accept(ctx context.Context, viewer community.Viewer) error {
	if !viewer.SignedIn() {
		return community.ErrSignIn
	}
	_, err := db.Table(tables.TermsAcceptances).InsertOrIgnore(ctx, db.Values{"user_id": viewer.ID, "version": TermsVersion})
	return err
}

// MayTakePart checks that a member may write: signed in, not suspended and agreed to the terms. Staff write under
// their own rules.
func MayTakePart(ctx context.Context, viewer community.Viewer) error {
	if err := viewer.May(models.PermissionCreateContent); err != nil {
		return err
	}
	if viewer.Can(models.PermissionModerate) {
		return nil
	}
	accepted, err := Accepted(ctx, viewer.ID)
	if err != nil || accepted {
		return err
	}
	return community.Invalid{Field: "terms", Message: "Please agree to the terms of use first."}
}
