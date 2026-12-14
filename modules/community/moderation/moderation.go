// Package moderation is what happens when something should not be there.
package moderation

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
	"app/modules/community"
	"app/modules/community/content"
)

// Report tells the moderators about a text. Its words at this moment are kept with the report.
func Report(ctx context.Context, viewer community.Viewer, id uuid.UUID, reason, details string) error {
	if err := viewer.May(community.CreateContent); err != nil {
		return err
	}
	row, err := content.Find(ctx, viewer, id)
	if err != nil {
		return err
	}
	if row.AuthorID == viewer.ID || row.Status != content.Published {
		return community.ErrForbidden
	}
	// A second report of the same text by the same member changes nothing.
	_, err = repository.Queries(ctx).AddContentReport(ctx, queries.AddContentReportParams{
		ContentID: row.ID, ReporterID: viewer.ID, Reason: reason, Details: details,
	})
	return err
}

// Case is a reported text waiting for a moderator.
type Case struct {
	ID            uuid.UUID `json:"id"`
	Kind          string    `json:"kind"`
	Title         string    `json:"title,omitempty"`
	Body          string    `json:"body"`
	ReportedText  string    `json:"reported_text"`
	Status        string    `json:"status"`
	Reports       int64     `json:"reports"`
	Reasons       []string  `json:"reasons"`
	FirstReported time.Time `json:"first_reported"`
}

// Queue lists what has been reported, the most reported first.
func Queue(ctx context.Context, viewer community.Viewer) ([]Case, error) {
	if err := viewer.May(community.Moderate); err != nil {
		return nil, err
	}
	rows, err := repository.Queries(ctx).ModerationQueue(ctx)
	if err != nil {
		return nil, err
	}
	cases := make([]Case, len(rows))
	for i, row := range rows {
		cases[i] = Case{
			ID: row.PublicID, Kind: row.Kind, Title: row.Title, Body: row.Body, Status: row.Status, ReportedText: row.ReportedText,
			Reports: row.Reports, Reasons: strings.Split(row.Reasons, ","), FirstReported: row.FirstReported,
		}
	}
	return cases, nil
}

// Actions a moderator can take on a text.
const (
	Remove  = "remove"
	Restore = "restore"
	Dismiss = "dismiss"
)

// Act removes a reported text, restores a removed one, or dismisses the reports about it.
func Act(ctx context.Context, viewer community.Viewer, id uuid.UUID, action, note string) error {
	if err := viewer.May(community.Moderate); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		row, err := content.Read(ctx, viewer, id)
		if err != nil {
			return err
		}
		if row.AuthorID == viewer.ID {
			return community.ErrForbidden
		}
		q := repository.Queries(ctx)
		closed := "actioned"
		switch action {
		case Remove:
			// What its author already deleted stays theirs to have deleted; removing it would let it be restored.
			if row.Status != content.Published {
				return community.ErrForbidden
			}
			err = q.SetContentStatus(ctx, queries.SetContentStatusParams{ID: row.ID, Status: content.Removed})
		case Restore:
			// Only what a moderator took down comes back; what its author deleted stays deleted.
			if row.Status != content.Removed {
				return community.ErrForbidden
			}
			err = q.SetContentStatus(ctx, queries.SetContentStatusParams{ID: row.ID, Status: content.Published})
		case Dismiss:
			closed = "dismissed"
		default:
			return community.Invalid{Field: "action", Message: "Unknown action."}
		}
		if err != nil {
			return err
		}
		if err := q.CloseReports(ctx, queries.CloseReportsParams{ContentID: row.ID, Status: closed}); err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, "moderation."+action, "content", row.ID, map[string]any{"note": note})
	})
}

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

// Entry is one line of the audit log.
type Entry struct {
	Actor   int64           `json:"actor_id"`
	Action  string          `json:"action"`
	Subject string          `json:"subject"`
	ID      int64           `json:"subject_id"`
	Details json.RawMessage `json:"details"`
	At      time.Time       `json:"at"`
}

// Log lists the latest acts that changed what others see or may do.
func Log(ctx context.Context, viewer community.Viewer) ([]Entry, error) {
	if err := viewer.May(community.Moderate); err != nil {
		return nil, err
	}
	rows, err := repository.Queries(ctx).ListAudit(ctx)
	if err != nil {
		return nil, err
	}
	entries := make([]Entry, len(rows))
	for i, row := range rows {
		entries[i] = Entry{
			Actor: row.ActorID, Action: row.Action, Subject: row.SubjectType, ID: row.SubjectID,
			Details: row.Details, At: row.CreatedAt,
		}
	}
	return entries, nil
}
