// Package corrections is how members correct the dictionary together: one suggests a change, others vote to say what
// to look at first, and an admin publishes or rejects it. Every change keeps what was there before, so that it can be
// undone.
package corrections

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"time"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
	"app/modules/community"
	"app/modules/community/access"
	"app/modules/dictionary"
	"app/modules/dictionary/editorial"
	"app/services"
)

const (
	// SupportedAt and DisputedAt are the scores (agreeing minus disagreeing) at which a suggestion is flagged for an
	// admin. Votes only rank and flag: they never change a suggestion's status or the dictionary.
	SupportedAt = 5
	DisputedAt  = -3
	// A member with this many approved suggestions is trusted, and their vote counts double.
	trustedAfter = 5
	// How many suggestions one member may have waiting.
	mostPending = 10
)

// Correction is one suggestion, as a list shows it to the viewer.
type Correction struct {
	ID       int64                   `json:"id"`
	EntryID  int64                   `json:"entry_id"`
	AuthorID int64                   `json:"-"`
	Author   string                  `json:"author"`
	Content  models.Content          `json:"content"`
	Previous models.Content          `json:"previous"`
	Note     string                  `json:"note"`
	Status   models.CorrectionStatus `json:"status"`
	Score    int                     `json:"score"`
	// MyVote is 1, -1 or 0 when the viewer has not voted.
	MyVote int  `json:"my_vote"`
	Mine   bool `json:"mine"`
	Locked bool `json:"locked"`
	Hidden bool `json:"hidden"`
	// Reports is the reasons of the open reports; staff see it.
	Reports   string    `json:"reports"`
	CreatedAt time.Time `json:"created_at"`
}

type row struct {
	ID        int64
	EntryID   int64
	AuthorID  int64
	Author    string
	Content   []byte
	Previous  []byte
	Note      string
	Status    models.CorrectionStatus
	Score     int
	MyVote    int
	Locked    bool
	Hidden    bool
	Reports   string
	CreatedAt time.Time
}

func (r row) correction(viewer int64) (Correction, error) {
	found := Correction{
		ID: r.ID, EntryID: r.EntryID, AuthorID: r.AuthorID, Author: r.Author, Note: r.Note, Status: r.Status,
		Score: r.Score, MyVote: r.MyVote, Locked: r.Locked, Hidden: r.Hidden, Reports: r.Reports, Mine: r.AuthorID == viewer, CreatedAt: r.CreatedAt,
	}
	err := errors.Join(json.Unmarshal(r.Content, &found.Content), json.Unmarshal(r.Previous, &found.Previous))
	return found, err
}

// suggestions starts a read of the suggestions as "c", with what the viewer is shown beside each: its author, whether
// the word is locked, the reasons of its open reports, its score and the viewer's own vote.
func suggestions(viewerID int64) *db.Query {
	locked := db.Table(tables.LockedEntries+" as locked").WhereColumn("locked.entry_id", "=", "suggestion.entry_id")
	reasons := openReports().SelectRaw(
		"coalesce(string_agg(report.reason || CASE WHEN report.details = '' THEN '' ELSE ': ' || report.details END, '; ' " +
			"ORDER BY report.id), '')")
	score := votes().SelectRaw("coalesce(sum(vote.weight), 0)")
	myVote := votes().SelectRaw("coalesce(max(sign(vote.weight)), 0)::int").WhereEq("vote.user_id", viewerID)

	return db.Table(tables.Corrections+" as suggestion").
		Select("suggestion.id", "suggestion.entry_id", "suggestion.author_id", "suggestion.content", "suggestion.previous", "suggestion.note", "suggestion.status", "suggestion.hidden", "suggestion.created_at").
		SelectSub(community.HandleOf("suggestion.author_id"), "author").
		SelectExists(locked, "locked").
		SelectSub(reasons, "reports").
		SelectSub(score, "score").
		SelectSub(myVote, "my_vote")
}

// reports is the reports of the suggestion that the outer query reads as "c", and openReports those not yet closed.
func reports() *db.Query {
	return db.Table(tables.CorrectionReports+" as report").WhereColumn("report.correction_id", "=", "suggestion.id")
}

func openReports() *db.Query { return reports().WhereEq("report.status", models.ReportOpen) }

// votes is the votes on the suggestion that the outer query reads as "c".
func votes() *db.Query {
	return db.Table(tables.CorrectionVotes+" as vote").WhereColumn("vote.correction_id", "=", "suggestion.id")
}

// pendingOf is the suggestions of a member that still wait for a decision.
func pendingOf(authorID int64) *db.Query {
	return db.Table(tables.Corrections).WhereEq("author_id", authorID).WhereEq("status", models.CorrectionPending)
}

// approvedOf is the suggestions of a member that were published.
func approvedOf(authorID int64) *db.Query {
	return db.Table(tables.Corrections).WhereEq("author_id", authorID).WhereEq("status", models.CorrectionApproved)
}

// correction is one stored suggestion, to read or change by its id.
func correction(id int64) *db.Query { return db.Table(tables.Corrections).WhereEq("id", id) }

// Tab is a list of suggestions that a member opens: those in one state, or the ones staff must look at.
type Tab string

const (
	TabPending  = Tab(models.CorrectionPending)
	TabApproved = Tab(models.CorrectionApproved)
	TabRejected = Tab(models.CorrectionRejected)
	// TabReported is the suggestions with open reports, which only staff ask for.
	TabReported Tab = "reported"
)

// TabFor returns the tab that a request asked for, or the pending one when it asked for none or for one the viewer
// may not open.
func TabFor(viewer community.Viewer, requested string) Tab {
	allowed := []Tab{TabApproved, TabRejected}
	if viewer.Can(models.PermissionModerate) {
		allowed = append(allowed, TabReported)
	}
	if tab := Tab(requested); slices.Contains(allowed, tab) {
		return tab
	}
	return TabPending
}

// List returns the suggestions of one tab, newest first; those still waiting are ordered by their votes. A member does
// not see what is hidden, what they reported or what people they blocked wrote; staff see everything, without the
// reasons being kept from them.
func List(ctx context.Context, viewer community.Viewer, tab Tab, page int) ([]Correction, error) {
	staff := viewer.Can(models.PermissionModerate)
	query := suggestions(viewer.ID).Limit(community.PageSize).Offset(int(community.Skip(page)))
	switch {
	case tab == TabReported && !staff:
		return nil, community.ErrForbidden
	case tab == TabReported:
		query = query.WhereExists(openReports())
	default:
		query = query.WhereEq("suggestion.status", string(tab))
	}
	if tab != TabReported && !staff {
		query = query.WhereEq("suggestion.hidden", false).
			WhereNotExists(reports().WhereEq("report.reporter_id", viewer.ID)).
			WhereNotExists(db.Table(tables.Blocks+" as block").
				WhereEq("block.blocker_id", viewer.ID).WhereColumn("block.blocked_id", "=", "suggestion.author_id"))
	}
	if tab == TabPending {
		query = query.OrderByDesc("score")
	}

	rows, err := query.OrderByDesc("suggestion.id").Get[row](ctx)
	if err != nil {
		return nil, fmt.Errorf("list suggestions: %w", err)
	}
	found := make([]Correction, len(rows))
	for index, stored := range rows {
		if found[index], err = stored.correction(viewer.ID); err != nil {
			return nil, fmt.Errorf("suggestion %d: %w", stored.ID, err)
		}
		// Who reported what is for staff.
		if !staff {
			found[index].Reports = ""
		}
	}
	return found, nil
}

// find reads one suggestion and holds it until the transaction ends.
func find(ctx context.Context, id int64) (Correction, error) {
	stored, err := suggestions(0).WhereEq("suggestion.id", id).LockForUpdate().First[row](ctx)
	if err != nil {
		return Correction{}, err
	}
	return stored.correction(0)
}

// Current is how a word that visitors can see reads now.
func Current(ctx context.Context, entryID int64) (models.Content, error) {
	record, err := dictionary.Read(ctx, entryID)
	if err != nil {
		return models.Content{}, err
	}
	if record.Entry.Hidden {
		return models.Content{}, community.Missing(tables.Entries)
	}
	return dictionary.Tidy(record.Content()), nil
}

// Locked reports whether members may no longer suggest changes to a word.
func Locked(ctx context.Context, entryID int64) (bool, error) {
	return db.Table(tables.LockedEntries).WhereEq("entry_id", entryID).Exists(ctx)
}

// Checked reports whether the community has agreed on how a word reads.
func Checked(ctx context.Context, entryID int64) (bool, error) {
	return db.Table(tables.Corrections).WhereEq("entry_id", entryID).WhereEq("status", models.CorrectionApproved).Exists(ctx)
}

// Change is what a member says a word should read. Forms, examples and visibility stay as they are.
type Change struct {
	Arabic, Malay, English, WordType, Root, Plural, Note string
}

func (c Change) on(content models.Content) models.Content {
	content.Arabic, content.Malay, content.English = c.Arabic, c.Malay, c.English
	content.WordType, content.Root, content.Plural = c.WordType, c.Root, c.Plural
	return dictionary.Tidy(content)
}

var errLocked = community.Invalid{Field: "entry", Message: "This word is locked and takes no suggestions."}

// Suggest keeps a member's correction for others to vote on and an admin to decide. The dictionary does not change.
func Suggest(ctx context.Context, viewer community.Viewer, entryID int64, change Change) error {
	if err := access.MayTakePart(ctx, viewer); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := dictionary.LockEntry(ctx, entryID); err != nil {
			return err
		}
		if locked, err := Locked(ctx, entryID); err != nil || locked {
			if err != nil {
				return err
			}
			return errLocked
		}
		previous, err := Current(ctx, entryID)
		if err != nil {
			return err
		}
		content := change.on(previous)
		switch {
		case content.Arabic == "":
			return community.Invalid{Field: "arabic", Message: "The Arabic word is required."}
		case reflect.DeepEqual(content, previous):
			return community.Invalid{Field: "entry", Message: "Nothing is different yet."}
		}

		waiting, err := pendingOf(viewer.ID).Pluck[int64](ctx, "entry_id")
		if err != nil {
			return err
		}
		if slices.Contains(waiting, entryID) {
			return community.Invalid{Field: "entry", Message: "You already have a suggestion waiting for this word."}
		}
		if len(waiting) >= mostPending {
			return community.Invalid{Field: "entry", Message: "You have 10 suggestions waiting. Please wait for some to be decided."}
		}

		return db.Table(tables.Corrections).Insert(ctx, db.Values{
			"entry_id": entryID, "author_id": viewer.ID, "content": db.NewJSON(content), "previous": db.NewJSON(previous),
			"note": change.Note,
		})
	})
}

// Vote records that a member agrees or disagrees. It decides nothing: the score only orders and flags what waits for
// an admin.
func Vote(ctx context.Context, viewer community.Viewer, id int64, agree bool) error {
	if err := access.MayTakePart(ctx, viewer); err != nil {
		return err
	}
	return decide(ctx, id, func(ctx context.Context, suggestion Correction) (bool, error) {
		if suggestion.AuthorID == viewer.ID {
			return false, community.Invalid{Field: "vote", Message: "You cannot vote on your own suggestion."}
		}
		if suggestion.Hidden {
			return false, community.Missing(tables.Corrections)
		}
		if locked, err := Locked(ctx, suggestion.EntryID); err != nil || locked {
			if err != nil {
				return false, err
			}
			return false, errLocked
		}

		approved, err := approvedOf(viewer.ID).Count(ctx)
		if err != nil {
			return false, err
		}
		weight := 1
		if approved >= trustedAfter {
			weight = 2
		}
		if !agree {
			weight = -weight
		}
		_, err = db.Table(tables.CorrectionVotes).UpsertSet(ctx,
			[]db.Values{{"correction_id": id, "user_id": viewer.ID, "weight": weight}},
			[]string{"correction_id", "user_id"},
			db.Values{"weight": db.Excluded("weight"), "created_at": time.Now()})
		return false, err
	})
}

// Approve publishes a suggestion without waiting for votes. Only those who may edit the dictionary can.
func Approve(ctx context.Context, staff models.User, id int64) error {
	if !staff.CanEdit() {
		return community.ErrForbidden
	}
	return decide(ctx, id, func(ctx context.Context, suggestion Correction) (bool, error) {
		return publish(ctx, suggestion, staff.ID, &staff.ID)
	})
}

// Reject turns a suggestion down.
func Reject(ctx context.Context, staff models.User, id int64) error {
	if !staff.CanEdit() {
		return community.ErrForbidden
	}
	return decide(ctx, id, func(ctx context.Context, _ Correction) (bool, error) {
		return false, settle(ctx, id, models.CorrectionRejected, &staff.ID)
	})
}

// Undo puts a word back to how it was before an approved suggestion, unless it has changed again since.
func Undo(ctx context.Context, staff models.User, id int64) error {
	if !staff.CanEdit() {
		return community.ErrForbidden
	}
	return change(ctx, func(ctx context.Context) (bool, error) {
		suggestion, err := find(ctx, id)
		if err != nil {
			return false, err
		}
		if suggestion.Status != models.CorrectionApproved {
			return false, community.Invalid{Field: "status", Message: "Only an approved change can be undone."}
		}
		if same, err := unchanged(ctx, suggestion.EntryID, suggestion.Content); err != nil || !same {
			if err != nil {
				return false, err
			}
			return false, community.Invalid{Field: "status", Message: "The word has changed again since. Edit it in the admin."}
		}
		note := fmt.Sprintf("Undo community suggestion %d", id)
		if err := editorial.PublishContent(ctx, staff, staff, suggestion.EntryID,
			editorial.Correction{Content: suggestion.Previous, Note: note}); err != nil {
			return false, err
		}
		return true, settle(ctx, id, models.CorrectionUndone, &staff.ID)
	})
}

// Lock stops, or allows again, suggestions for a word.
func Lock(ctx context.Context, staff models.User, entryID int64, locked bool) error {
	if !staff.CanEdit() {
		return community.ErrForbidden
	}
	entry := db.Table(tables.LockedEntries)
	if locked {
		_, err := entry.InsertOrIgnore(ctx, db.Values{"entry_id": entryID, "locked_by": staff.ID})
		return err
	}
	_, err := entry.WhereEq("entry_id", entryID).Delete(ctx)
	return err
}

// change runs work that may publish, one at a time, and shows visitors the result.
func change(ctx context.Context, work func(context.Context) (published bool, err error)) error {
	var published bool
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := editorial.LockPublishing(ctx); err != nil {
			return err
		}
		var err error
		published, err = work(ctx)
		return err
	})
	if err != nil || !published {
		return err
	}
	if err := services.From(ctx).Dictionary.Refresh(ctx); err != nil {
		return fmt.Errorf("published, but: %w", err)
	}
	return nil
}

// decide runs work on a suggestion that is still waiting.
func decide(ctx context.Context, id int64, work func(context.Context, Correction) (bool, error)) error {
	return change(ctx, func(ctx context.Context) (bool, error) {
		suggestion, err := find(ctx, id)
		if err != nil {
			return false, err
		}
		if suggestion.Status != models.CorrectionPending {
			return false, community.Invalid{Field: "status", Message: "This suggestion has already been decided."}
		}
		return work(ctx, suggestion)
	})
}

// unchanged reports whether a word still reads as given.
func unchanged(ctx context.Context, entryID int64, content models.Content) (bool, error) {
	if err := dictionary.LockEntry(ctx, entryID); err != nil {
		return false, err
	}
	record, err := dictionary.Read(ctx, entryID)
	if err != nil {
		return false, err
	}
	return reflect.DeepEqual(dictionary.Tidy(record.Content()), dictionary.Tidy(content)), nil
}

// publish puts a suggestion into the dictionary, or marks it outdated when the word changed after it was written.
func publish(ctx context.Context, suggestion Correction, publisherID int64, decidedBy *int64) (bool, error) {
	same, err := unchanged(ctx, suggestion.EntryID, suggestion.Previous)
	if err != nil {
		return false, err
	}
	if !same {
		return false, settle(ctx, suggestion.ID, models.CorrectionOutdated, decidedBy)
	}
	author, publisher := models.User{ID: suggestion.AuthorID}, models.User{ID: publisherID}
	note := fmt.Sprintf("Community suggestion %d", suggestion.ID)
	if err := editorial.PublishContent(ctx, author, publisher, suggestion.EntryID,
		editorial.Correction{Content: suggestion.Content, Note: note}); err != nil {
		return false, err
	}
	return true, settle(ctx, suggestion.ID, models.CorrectionApproved, decidedBy)
}

func settle(ctx context.Context, id int64, status models.CorrectionStatus, decidedBy *int64) error {
	_, err := correction(id).Update(ctx, db.Values{"status": status, "decided_by": decidedBy, "decided_at": time.Now()})
	return err
}

// ViewerOf is what a signed-in account may do here; nil is a visitor.
func ViewerOf(ctx context.Context, user *models.User) (community.Viewer, error) {
	if user == nil {
		return community.Viewer{}, nil
	}
	return access.ViewerOf(ctx, user.ID)
}
