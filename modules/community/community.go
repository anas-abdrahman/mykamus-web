// Package community is the open side of the platform: what members ask, write and share, and who may do what with
// it. None of it is reference knowledge until an editor accepts it (see package knowledge).
package community

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/db"

	"app/database/tables"
)

// Permissions, as access.permissions lists them: to take part (suggest, vote, make word lists), and to moderate.
const (
	CreateContent = "content.create"
	Moderate      = "content.moderate"
)

// Viewer is who is asking. The zero value is a visitor who has not signed in.
type Viewer struct {
	ID          int64
	Permissions []string
	Suspended   bool
}

// SignedIn reports whether the viewer has an account.
func (v Viewer) SignedIn() bool { return v.ID != 0 }

// Can reports whether one of the viewer's roles gives the permission.
func (v Viewer) Can(permission string) bool { return slices.Contains(v.Permissions, permission) }

// May checks that the viewer is signed in, not suspended and holds the permission.
func (v Viewer) May(permission string) error {
	switch {
	case !v.SignedIn():
		return ErrSignIn
	case v.Suspended:
		return ErrSuspended
	case !v.Can(permission):
		return ErrForbidden
	}
	return nil
}

var (
	// ErrSignIn says the request needs an account.
	ErrSignIn = errors.New("sign in first")
	// ErrForbidden says the account may not do this.
	ErrForbidden = errors.New("this is not allowed for your account")
	// ErrSuspended says a moderator has stopped the account from writing.
	ErrSuspended = errors.New("this account is suspended")
)

// Invalid is an input that the rules of the community refuse.
type Invalid struct{ Field, Message string }

func (e Invalid) Error() string { return e.Field + ": " + e.Message }

// Missing is the answer for something that is not there, or that the viewer may not know is there.
func Missing(table string) error { return &db.NotFoundError{Table: table} }

// AuditAction names an act that the audit log records, and AuditSubject the kind of thing it was done to. Callers may
// pass an untyped constant of their own, so that a module can record the acts it adds.
type (
	AuditAction  string
	AuditSubject string
)

// The acts and subjects that the community records.
const (
	ActionAccountDelete     AuditAction = "account.delete"
	ActionModerationLift    AuditAction = "moderation.lift"
	ActionModerationSuspend AuditAction = "moderation.suspend"
	ActionModerationDismiss AuditAction = "moderation.dismiss"
	ActionModerationRemove  AuditAction = "moderation.remove"

	SubjectUser       AuditSubject = "user"
	SubjectDeck       AuditSubject = "deck"
	SubjectCorrection AuditSubject = "correction"
)

// Audit records an act that changes what others see or may do.
func Audit(ctx context.Context, actor int64, action AuditAction, subject AuditSubject, id int64, details map[string]any) error {
	if details == nil {
		details = map[string]any{}
	}
	return db.Table(tables.AuditLog).Insert(ctx, db.Values{
		"actor_id": actor, "action": action, "subject_type": subject, "subject_id": id, "details": db.NewJSON(details),
	})
}

// UnknownHandle is shown for the owner or author of something when the account has no profile, such as one that
// staff created.
const UnknownHandle = "admin"

// HandleOf is a subquery for the handle of the member whose id is in the given column of the outer query, for a
// query to select as a column. It aggregates so that a missing profile gives UnknownHandle instead of nothing.
func HandleOf(userColumn string) *db.Query {
	return db.Table(tables.Profiles+" as owner").
		SelectRaw("coalesce(max(owner.handle), ?)", UnknownHandle).
		WhereColumn("owner.user_id", "=", userColumn)
}

// PageSize is how many items a list returns at once.
const PageSize = 20

// Skip is where the given page of a list starts. Pages count from 1.
func Skip(page int) int32 {
	const furthest = 10_000
	return int32((min(max(page, 1), furthest) - 1) * PageSize)
}
