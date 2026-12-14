// Package community is the open side of the platform: what members ask, write and share, and who may do what with
// it. None of it is reference knowledge until an editor accepts it (see package knowledge).
package community

import (
	"context"
	"encoding/json"
	"errors"
	"slices"

	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
)

// Permissions, as access.permissions lists them.
const (
	CreateContent = "content.create"
	CreateGroup   = "group.create"
	PublishCourse = "course.publish"
	Verify        = "knowledge.verify"
	Review        = "knowledge.review"
	Moderate      = "content.moderate"
	ManageRoles   = "roles.manage"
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

// Audit records an act that changes what others see or may do.
func Audit(ctx context.Context, actor int64, action, subject string, id int64, details map[string]any) error {
	if details == nil {
		details = map[string]any{}
	}
	encoded, err := json.Marshal(details)
	if err != nil {
		return err
	}
	return repository.Queries(ctx).WriteAudit(ctx, queries.WriteAuditParams{
		ActorID: actor, Action: action, SubjectType: subject, SubjectID: id, Details: encoded,
	})
}

// PageSize is how many items a list returns at once.
const PageSize = 20

// Skip is where the given page of a list starts. Pages count from 1.
func Skip(page int) int32 {
	const furthest = 10_000
	return int32((min(max(page, 1), furthest) - 1) * PageSize)
}
