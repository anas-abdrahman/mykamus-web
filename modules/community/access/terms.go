package access

import (
	"context"

	"go.laravel.com/db"

	"app/modules/community"
)

// TermsVersion goes up when the terms of use change in a way members must agree to again.
const TermsVersion = 1

// Accepted reports whether a member agreed to the current terms of use.
func Accepted(ctx context.Context, userID int64) (bool, error) {
	rows, err := db.Select[struct{ Total int }](ctx,
		"SELECT count(*) AS total FROM community.terms_acceptances WHERE user_id = ? AND version = ?", userID, TermsVersion)
	if err != nil {
		return false, err
	}
	return rows[0].Total > 0, nil
}

// Accept records that a member agrees to the current terms of use.
func Accept(ctx context.Context, viewer community.Viewer) error {
	if !viewer.SignedIn() {
		return community.ErrSignIn
	}
	_, err := db.Exec(ctx,
		"INSERT INTO community.terms_acceptances (user_id, version) VALUES (?, ?) ON CONFLICT DO NOTHING",
		viewer.ID, TermsVersion)
	return err
}

// MayTakePart checks that a member may write: signed in, not suspended and agreed to the terms. Staff write under
// their own rules.
func MayTakePart(ctx context.Context, viewer community.Viewer) error {
	if err := viewer.May(community.CreateContent); err != nil {
		return err
	}
	if viewer.Can(community.Moderate) {
		return nil
	}
	accepted, err := Accepted(ctx, viewer.ID)
	if err != nil || accepted {
		return err
	}
	return community.Invalid{Field: "terms", Message: "Please agree to the terms of use first."}
}
