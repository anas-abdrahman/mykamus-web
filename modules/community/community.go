// Package community is the open side of the platform: what members ask, write and share, and who may do what with
// it. None of it changes the dictionary until an editor accepts it.
package community

import (
	"context"
	"errors"
	"slices"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
)

// Viewer is who is asking. The zero value is a visitor who has not signed in.
type Viewer struct {
	ID          int64
	Permissions []models.Permission
	Suspended   bool
}

// SignedIn reports whether the viewer has an account.
func (viewer Viewer) SignedIn() bool { return viewer.ID != 0 }

// Can reports whether one of the viewer's roles gives the permission.
func (viewer Viewer) Can(permission models.Permission) bool {
	return slices.Contains(viewer.Permissions, permission)
}

// May checks that the viewer is signed in, not suspended and holds the permission.
func (viewer Viewer) May(permission models.Permission) error {
	switch {
	case !viewer.SignedIn():
		return ErrSignIn
	case viewer.Suspended:
		return ErrSuspended
	case !viewer.Can(permission):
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

func (invalid Invalid) Error() string { return invalid.Field + ": " + invalid.Message }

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
	ActionSensesKeep        AuditAction = "senses.keep"
	ActionSensesSeparate    AuditAction = "senses.separate"
	ActionSensesMerge       AuditAction = "senses.merge"

	SubjectUser       AuditSubject = "user"
	SubjectDeck       AuditSubject = "deck"
	SubjectCorrection AuditSubject = "correction"
	SubjectEntry      AuditSubject = "entry"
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

// unknownHandle is shown for the owner or author of something when the account has no profile, such as one that
// staff created.
const unknownHandle = "admin"

// HandleOf is a subquery for the handle of the member whose id is in the given column of the outer query, for a
// query to select as a column. It aggregates so that a missing profile gives unknownHandle instead of nothing.
func HandleOf(userColumn string) *db.Query {
	return db.Table(tables.Profiles+" as owner").
		SelectRaw("coalesce(max(owner.handle), ?)", unknownHandle).
		WhereColumn("owner.user_id", "=", userColumn)
}

// ReasonStyle says how the open reports of something are joined into one text for staff to read.
type ReasonStyle struct {
	// expression is what each report adds, and separator what goes between them.
	expression, separator string
}

// The two ways reports are read: a word list's by their reasons, a suggestion's with what the reporter wrote.
var (
	ReasonsOnly        = ReasonStyle{expression: "report.reason", separator: ", "}
	ReasonsWithDetails = ReasonStyle{
		expression: "report.reason || CASE WHEN report.details = '' THEN '' ELSE ': ' || report.details END",
		separator:  "; ",
	}
)

// ReasonsOf is a subquery that joins the reports it is given, which the query must name "report", in the order they
// were made, for a query to select as a column. It aggregates so that no reports give an empty text.
func ReasonsOf(reports *db.Query, style ReasonStyle) *db.Query {
	// Raw: the builder has no string aggregate.
	return reports.SelectRaw("coalesce(string_agg("+style.expression+", ?::text ORDER BY report.id), '')", style.separator)
}

// Decide runs what staff decided about something that was reported, closes its reports and records the act in the
// audit log, all or none. The reports are a plain query over the table of the subject's reports, narrowed to them.
func Decide(ctx context.Context, viewer Viewer, reports *db.Query, action AuditAction, subject AuditSubject, subjectID int64,
	decision func(context.Context) error) error {
	if err := viewer.May(models.PermissionModerate); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := decision(ctx); err != nil {
			return err
		}
		if _, err := reports.Update(ctx, db.Values{"status": models.ReportClosed}); err != nil {
			return err
		}
		return Audit(ctx, viewer.ID, action, subject, subjectID, nil)
	})
}

// PageSize is how many items a list returns at once.
const PageSize = 20

// Skip is where the given page of a list starts. Pages count from 1.
func Skip(page int) int32 {
	const furthest = 10_000
	return int32((min(max(page, 1), furthest) - 1) * PageSize)
}
