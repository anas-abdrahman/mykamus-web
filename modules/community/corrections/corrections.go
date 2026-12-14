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
	"time"

	"go.laravel.com/db"

	"app/database/repository"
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

// The states of a suggestion.
const (
	Pending  = "pending"
	Approved = "approved"
	Rejected = "rejected"
	Outdated = "outdated"
	Undone   = "undone"
)

// Correction is one suggestion, as a list shows it to the viewer.
type Correction struct {
	ID       int64          `json:"id"`
	EntryID  int64          `json:"entry_id"`
	AuthorID int64          `json:"-"`
	Author   string         `json:"author"`
	Content  models.Content `json:"content"`
	Previous models.Content `json:"previous"`
	Note     string         `json:"note"`
	Status   string         `json:"status"`
	Score    int            `json:"score"`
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
	Status    string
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

const columns = `SELECT c.id, c.entry_id, c.author_id, coalesce(p.handle, 'admin') AS author, c.content, c.previous,
    c.note, c.status, c.created_at,
    EXISTS (SELECT 1 FROM community.locked_entries l WHERE l.entry_id = c.entry_id) AS locked, c.hidden,
    coalesce((SELECT string_agg(r.reason || CASE WHEN r.details = '' THEN '' ELSE ': ' || r.details END, '; ' ORDER BY r.id)
        FROM community.correction_reports r WHERE r.correction_id = c.id AND r.status = 'open'), '') AS reports,
    coalesce((SELECT sum(weight) FROM community.correction_votes v WHERE v.correction_id = c.id), 0) AS score,
    coalesce((SELECT sign(weight) FROM community.correction_votes v WHERE v.correction_id = c.id AND v.user_id = ?), 0)::int AS my_vote
FROM community.corrections c LEFT JOIN community.profiles p ON p.user_id = c.author_id `

// Reported is the list of suggestions with open reports, which only staff ask for.
const Reported = "reported"

// List returns the suggestions of one state, newest first; those still waiting are ordered by their votes. A member
// does not see what is hidden, what they reported or what people they blocked wrote; staff see everything, without the
// reasons being kept from them.
func List(ctx context.Context, viewer community.Viewer, status string, page int) ([]Correction, error) {
	staff := viewer.Can(community.Moderate)
	where, args := "WHERE c.status = ?", []any{viewer.ID, status}
	if status == Reported {
		if !staff {
			return nil, community.ErrForbidden
		}
		where, args = `WHERE EXISTS (SELECT 1 FROM community.correction_reports r WHERE r.correction_id = c.id AND r.status = 'open')`,
			[]any{viewer.ID}
	} else if !staff {
		where += ` AND NOT c.hidden
AND NOT EXISTS (SELECT 1 FROM community.correction_reports r WHERE r.correction_id = c.id AND r.reporter_id = ?)
AND NOT EXISTS (SELECT 1 FROM community.blocks b WHERE b.blocker_id = ? AND b.blocked_id = c.author_id)`
		args = append(args, viewer.ID, viewer.ID)
	}
	args = append(args, community.PageSize, community.Skip(page))
	order := " ORDER BY c.id DESC"
	if status == Pending {
		order = " ORDER BY score DESC, c.id DESC"
	}

	rows, err := db.Select[row](ctx, columns+where+order+" LIMIT ? OFFSET ?", args...)
	if err != nil {
		return nil, fmt.Errorf("list suggestions: %w", err)
	}
	found := make([]Correction, len(rows))
	for i, r := range rows {
		if found[i], err = r.correction(viewer.ID); err != nil {
			return nil, fmt.Errorf("suggestion %d: %w", r.ID, err)
		}
		// Who reported what is for staff.
		if !staff {
			found[i].Reports = ""
		}
	}
	return found, nil
}

// find reads one suggestion and holds it until the transaction ends.
func find(ctx context.Context, id int64) (Correction, error) {
	rows, err := db.Select[row](ctx, columns+"WHERE c.id = ? FOR UPDATE OF c", 0, id)
	if err != nil {
		return Correction{}, err
	}
	if len(rows) == 0 {
		return Correction{}, community.Missing("community.corrections")
	}
	return rows[0].correction(0)
}

// Current is how a word that visitors can see reads now.
func Current(ctx context.Context, entryID int64) (models.Content, error) {
	record, err := dictionary.Read(ctx, entryID)
	if err != nil {
		return models.Content{}, err
	}
	if record.Entry.Hidden {
		return models.Content{}, community.Missing("lexicon.entries")
	}
	return dictionary.Tidy(record.Content()), nil
}

// Locked reports whether members may no longer suggest changes to a word.
func Locked(ctx context.Context, entryID int64) (bool, error) {
	return count(ctx, "SELECT count(*) AS total FROM community.locked_entries WHERE entry_id = ?", entryID, func(n int) bool {
		return n > 0
	})
}

func count[T any](ctx context.Context, query string, arg any, then func(int) T) (T, error) {
	rows, err := db.Select[struct{ Total int }](ctx, query, arg)
	if err != nil {
		var zero T
		return zero, err
	}
	return then(rows[0].Total), nil
}

// Checked reports whether the community has agreed on how a word reads.
func Checked(ctx context.Context, entryID int64) (bool, error) {
	return count(ctx, "SELECT count(*) AS total FROM community.corrections WHERE entry_id = ? AND status = 'approved'", entryID,
		func(n int) bool { return n > 0 })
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
		if _, err := repository.Queries(ctx).LockEntry(ctx, entryID); err != nil {
			return repository.Found(err, "lexicon.entries")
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

		waiting, err := db.Select[struct{ EntryID int64 }](ctx,
			"SELECT entry_id FROM community.corrections WHERE author_id = ? AND status = 'pending'", viewer.ID)
		if err != nil {
			return err
		}
		for _, other := range waiting {
			if other.EntryID == entryID {
				return community.Invalid{Field: "entry", Message: "You already have a suggestion waiting for this word."}
			}
		}
		if len(waiting) >= mostPending {
			return community.Invalid{Field: "entry", Message: "You have 10 suggestions waiting. Please wait for some to be decided."}
		}

		encoded, err := json.Marshal(content)
		if err != nil {
			return err
		}
		before, err := json.Marshal(previous)
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx,
			"INSERT INTO community.corrections (entry_id, author_id, content, previous, note) VALUES (?, ?, ?, ?, ?)",
			entryID, viewer.ID, string(encoded), string(before), change.Note)
		return err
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
			return false, community.Missing("community.corrections")
		}
		if locked, err := Locked(ctx, suggestion.EntryID); err != nil || locked {
			if err != nil {
				return false, err
			}
			return false, errLocked
		}

		weight, err := count(ctx,
			"SELECT count(*) AS total FROM community.corrections WHERE author_id = ? AND status = 'approved'", viewer.ID,
			func(approved int) int {
				if approved >= trustedAfter {
					return 2
				}
				return 1
			})
		if err != nil {
			return false, err
		}
		if !agree {
			weight = -weight
		}
		if _, err := db.Exec(ctx, `INSERT INTO community.correction_votes (correction_id, user_id, weight) VALUES (?, ?, ?)
ON CONFLICT (correction_id, user_id) DO UPDATE SET weight = excluded.weight, created_at = now()`,
			id, viewer.ID, weight); err != nil {
			return false, err
		}

		return false, nil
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
		return false, settle(ctx, id, Rejected, &staff.ID)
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
		if suggestion.Status != Approved {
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
		return true, settle(ctx, id, Undone, &staff.ID)
	})
}

// Lock stops, or allows again, suggestions for a word.
func Lock(ctx context.Context, staff models.User, entryID int64, locked bool) error {
	if !staff.CanEdit() {
		return community.ErrForbidden
	}
	query, args := "DELETE FROM community.locked_entries WHERE entry_id = ?", []any{entryID}
	if locked {
		query = "INSERT INTO community.locked_entries (entry_id, locked_by) VALUES (?, ?) ON CONFLICT (entry_id) DO NOTHING"
		args = append(args, staff.ID)
	}
	_, err := db.Exec(ctx, query, args...)
	return err
}

// change runs work that may publish, one at a time, and shows visitors the result.
func change(ctx context.Context, work func(context.Context) (published bool, err error)) error {
	var published bool
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := repository.Queries(ctx).LockPublishing(ctx); err != nil {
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
		if suggestion.Status != Pending {
			return false, community.Invalid{Field: "status", Message: "This suggestion has already been decided."}
		}
		return work(ctx, suggestion)
	})
}

// unchanged reports whether a word still reads as given.
func unchanged(ctx context.Context, entryID int64, content models.Content) (bool, error) {
	if _, err := repository.Queries(ctx).LockEntry(ctx, entryID); err != nil {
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
		return false, settle(ctx, suggestion.ID, Outdated, decidedBy)
	}
	author, publisher := models.User{ID: suggestion.AuthorID}, models.User{ID: publisherID}
	note := fmt.Sprintf("Community suggestion %d", suggestion.ID)
	if err := editorial.PublishContent(ctx, author, publisher, suggestion.EntryID,
		editorial.Correction{Content: suggestion.Content, Note: note}); err != nil {
		return false, err
	}
	return true, settle(ctx, suggestion.ID, Approved, decidedBy)
}

func settle(ctx context.Context, id int64, status string, decidedBy *int64) error {
	_, err := db.Exec(ctx, "UPDATE community.corrections SET status = ?, decided_by = ?, decided_at = now() WHERE id = ?",
		status, decidedBy, id)
	return err
}

// ViewerOf is what a signed-in account may do here; nil is a visitor.
func ViewerOf(ctx context.Context, user *models.User) (community.Viewer, error) {
	if user == nil {
		return community.Viewer{}, nil
	}
	return access.ViewerOf(ctx, user.ID)
}
