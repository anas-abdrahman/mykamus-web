package corrections

import (
	"context"
	"slices"

	"go.laravel.com/db"

	"app/community"
)

const (
	// TermsVersion goes up when the terms of use change in a way members must agree to again.
	TermsVersion = 1
	// This many open reports hide a suggestion until staff have looked.
	hideAt = 3
)

// Reasons are why a suggestion may be reported.
var Reasons = []string{"spam", "abuse", "wrong", "copyright", "other"}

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

// mayTakePart checks that a member may write: signed in, not suspended and agreed to the terms. Staff write under
// their own rules.
func mayTakePart(ctx context.Context, viewer community.Viewer) error {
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

// Report tells staff that something is wrong with a suggestion. Enough reports hide it until they have looked.
func Report(ctx context.Context, viewer community.Viewer, id int64, reason, details string) error {
	if err := viewer.May(community.CreateContent); err != nil {
		return err
	}
	if !slices.Contains(Reasons, reason) {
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
		if _, err := db.Exec(ctx, `INSERT INTO community.correction_reports (correction_id, reporter_id, reason, details)
VALUES (?, ?, ?, ?) ON CONFLICT (correction_id, reporter_id) DO NOTHING`, id, viewer.ID, reason, details); err != nil {
			return err
		}
		_, err = db.Exec(ctx, `UPDATE community.corrections SET hidden = true WHERE id = ? AND
(SELECT count(*) FROM community.correction_reports WHERE correction_id = ? AND status = 'open') >= ?`, id, id, hideAt)
		return err
	})
}

// Dismiss closes the reports of a suggestion and shows it again.
func Dismiss(ctx context.Context, viewer community.Viewer, id int64) error {
	return closeReports(ctx, viewer, id, "moderation.dismiss", "UPDATE community.corrections SET hidden = false WHERE id = ?")
}

// Remove takes a suggestion out of everyone's sight. One still waiting is rejected. A published change is not undone
// by this: that is what Undo is for.
func Remove(ctx context.Context, viewer community.Viewer, id int64) error {
	return closeReports(ctx, viewer, id, "moderation.remove", `UPDATE community.corrections SET hidden = true, note = '',
status = CASE status WHEN 'pending' THEN 'rejected' ELSE status END WHERE id = ?`)
}

func closeReports(ctx context.Context, viewer community.Viewer, id int64, action, update string) error {
	if err := viewer.May(community.Moderate); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, update, id); err != nil {
			return err
		}
		if _, err := db.Exec(ctx,
			"UPDATE community.correction_reports SET status = 'closed' WHERE correction_id = ?", id); err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, action, "correction", id, nil)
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
		_, err = db.Exec(ctx, "INSERT INTO community.blocks (blocker_id, blocked_id) VALUES (?, ?) ON CONFLICT DO NOTHING",
			viewer.ID, suggestion.AuthorID)
		return err
	})
}

// Blocked is one person a member has blocked.
type Blocked struct {
	Handle string `json:"handle"`
}

// Blocks lists who the member has blocked.
func Blocks(ctx context.Context, userID int64) ([]Blocked, error) {
	return db.Select[Blocked](ctx, `SELECT p.handle FROM community.blocks b JOIN community.profiles p ON p.user_id = b.blocked_id
WHERE b.blocker_id = ? ORDER BY p.handle`, userID)
}

// Unblock shows a person's suggestions again.
func Unblock(ctx context.Context, viewer community.Viewer, handle string) error {
	if !viewer.SignedIn() {
		return community.ErrSignIn
	}
	_, err := db.Exec(ctx, `DELETE FROM community.blocks WHERE blocker_id = ? AND
blocked_id = (SELECT user_id FROM community.profiles WHERE handle = ?)`, viewer.ID, handle)
	return err
}
