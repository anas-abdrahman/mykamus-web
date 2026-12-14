// Package lists is how a user puts words together and shares them by a link. Anyone with the link may
// read a list; only its owner changes it. Nothing is kept about who reads or practises.
package lists

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"

	"app/modules/community"
	"app/modules/community/access"
	"app/modules/community/corrections"
)

const (
	// MostWords is how many words one list holds, and MostLists how many lists one member keeps.
	MostWords = 200
	MostLists = 50
	// Past this many unread reports of one list, more add nothing.
	mostReports = 20
)

// Summary is a list as its owner, or staff, see it among others.
type Summary struct {
	Code   string `json:"code"`
	Title  string `json:"title"`
	Words  int    `json:"words"`
	Hidden bool   `json:"hidden"`
	// Reports is the reasons of the open reports; only the list for staff fills it.
	Reports string `json:"reports"`
}

// List is one word list with the ids of its words in order.
type List struct {
	ID          int64   `json:"-"`
	OwnerID     int64   `json:"-"`
	Code        string  `json:"code"`
	Owner       string  `json:"owner"`
	Title       string  `json:"title"`
	Description string  `json:"description"`
	Hidden      bool    `json:"hidden"`
	EntryIDs    []int64 `json:"-" db:"-"`
}

var codePattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// Find reads the list with this code.
func Find(ctx context.Context, code string) (List, error) {
	list, err := head(ctx, code, "")
	if err != nil {
		return List{}, err
	}
	entries, err := db.Select[struct{ EntryID int64 }](ctx,
		"SELECT entry_id FROM learning.deck_entries WHERE deck_id = ? ORDER BY position", list.ID)
	if err != nil {
		return List{}, err
	}
	list.EntryIDs = make([]int64, len(entries))
	for i, entry := range entries {
		list.EntryIDs[i] = entry.EntryID
	}
	return list, nil
}

func head(ctx context.Context, code, lock string) (List, error) {
	if !codePattern.MatchString(code) {
		return List{}, community.Missing("learning.decks")
	}
	found, err := db.Select[List](ctx, `SELECT d.id, d.owner_id, d.public_id::text AS code, coalesce(p.handle, 'admin') AS owner,
d.title, d.description, d.hidden FROM learning.decks d LEFT JOIN community.profiles p ON p.user_id = d.owner_id
WHERE d.public_id = ?::uuid `+lock, code)
	if err != nil {
		return List{}, err
	}
	if len(found) == 0 {
		return List{}, community.Missing("learning.decks")
	}
	return found[0], nil
}

const summaries = `SELECT d.public_id::text AS code, d.title, d.hidden,
(SELECT count(*) FROM learning.deck_entries e WHERE e.deck_id = d.id) AS words,
coalesce((SELECT string_agg(r.reason, ', ' ORDER BY r.id) FROM community.deck_reports r
    WHERE r.deck_id = d.id AND r.status = 'open'), '') AS reports
FROM learning.decks d `

// Mine returns the member's lists, newest first.
func Mine(ctx context.Context, userID int64) ([]Summary, error) {
	found, err := db.Select[Summary](ctx, summaries+"WHERE d.owner_id = ? ORDER BY d.id DESC", userID)
	for i := range found {
		// Who said what about a list is for staff.
		found[i].Reports = ""
	}
	return found, err
}

// Reported returns the lists with open reports, for staff.
func Reported(ctx context.Context, viewer community.Viewer) ([]Summary, error) {
	if err := viewer.May(community.Moderate); err != nil {
		return nil, err
	}
	return db.Select[Summary](ctx, summaries+`WHERE EXISTS (SELECT 1 FROM community.deck_reports r
    WHERE r.deck_id = d.id AND r.status = 'open') ORDER BY d.id DESC LIMIT ?`, community.PageSize)
}

// Create starts an empty list and returns its code.
func Create(ctx context.Context, viewer community.Viewer, title, description string) (string, error) {
	title, description, err := checked(title, description)
	if err != nil {
		return "", err
	}
	if err := access.MayTakePart(ctx, viewer); err != nil {
		return "", err
	}
	mine, err := Mine(ctx, viewer.ID)
	if err != nil {
		return "", err
	}
	if len(mine) >= MostLists {
		return "", community.Invalid{Field: "title", Message: "You have the most lists one account can keep."}
	}
	made, err := db.Select[struct{ Code string }](ctx, `INSERT INTO learning.decks (owner_id, title, description, is_shared)
VALUES (?, ?, ?, true) RETURNING public_id::text AS code`, viewer.ID, title, description)
	if err != nil {
		return "", err
	}
	return made[0].Code, nil
}

func checked(title, description string) (string, string, error) {
	title, description = strings.TrimSpace(title), strings.TrimSpace(description)
	if title == "" {
		return "", "", community.Invalid{Field: "title", Message: "Give the list a name."}
	}
	return title, description, nil
}

// Rename changes what a list is called.
func Rename(ctx context.Context, viewer community.Viewer, code, title, description string) error {
	title, description, err := checked(title, description)
	if err != nil {
		return err
	}
	if err := access.MayTakePart(ctx, viewer); err != nil {
		return err
	}
	return own(ctx, viewer, code, func(ctx context.Context, list List) error {
		_, err := db.Exec(ctx, "UPDATE learning.decks SET title = ?, description = ? WHERE id = ?", title, description, list.ID)
		return err
	})
}

// Add puts a word at the end of a list. Adding a word it already has does nothing.
func Add(ctx context.Context, viewer community.Viewer, code string, entryID int64) error {
	if err := access.MayTakePart(ctx, viewer); err != nil {
		return err
	}
	return own(ctx, viewer, code, func(ctx context.Context, list List) error {
		current, err := Find(ctx, code)
		if err != nil {
			return err
		}
		if slices.Contains(current.EntryIDs, entryID) {
			return nil
		}
		if len(current.EntryIDs) >= MostWords {
			return community.Invalid{Field: "entry_id", Message: "This list is full."}
		}
		_, err = db.Exec(ctx, `INSERT INTO learning.deck_entries (deck_id, entry_id, position)
SELECT ?, ?, coalesce(max(position) + 1, 0) FROM learning.deck_entries WHERE deck_id = ?`, list.ID, entryID, list.ID)
		return err
	})
}

// Drop takes a word off a list.
func Drop(ctx context.Context, viewer community.Viewer, code string, entryID int64) error {
	return own(ctx, viewer, code, func(ctx context.Context, list List) error {
		_, err := db.Exec(ctx, "DELETE FROM learning.deck_entries WHERE deck_id = ? AND entry_id = ?", list.ID, entryID)
		return err
	})
}

// Delete removes a list and its link for good.
func Delete(ctx context.Context, viewer community.Viewer, code string) error {
	return own(ctx, viewer, code, func(ctx context.Context, list List) error {
		_, err := db.Exec(ctx, "DELETE FROM learning.decks WHERE id = ?", list.ID)
		return err
	})
}

// own runs a change for the list's owner and holds the list until it is done. To anyone else the list is not there.
func own(ctx context.Context, viewer community.Viewer, code string, change func(context.Context, List) error) error {
	if !viewer.SignedIn() {
		return community.ErrSignIn
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		list, err := head(ctx, code, "FOR UPDATE OF d")
		if err != nil {
			return err
		}
		if list.OwnerID != viewer.ID {
			return community.Missing("learning.decks")
		}
		return change(ctx, list)
	})
}

// Report tells staff that something is wrong with a list. Nothing about the visitor is stored, so reports alone never
// hide a list: a person decides.
func Report(ctx context.Context, code, reason string) error {
	if !slices.Contains(corrections.Reasons, reason) {
		return community.Invalid{Field: "reason", Message: "Choose a reason."}
	}
	list, err := head(ctx, code, "")
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `INSERT INTO community.deck_reports (deck_id, reason) SELECT ?, ?
WHERE (SELECT count(*) FROM community.deck_reports WHERE deck_id = ? AND status = 'open') < ?`, list.ID, reason, list.ID, mostReports)
	return err
}

// Keep closes the reports of a list and shows it; Remove closes them and hides it from everyone but its owner.
func Keep(ctx context.Context, viewer community.Viewer, code string) error {
	return decide(ctx, viewer, code, false, "moderation.dismiss")
}

// Remove hides a list.
func Remove(ctx context.Context, viewer community.Viewer, code string) error {
	return decide(ctx, viewer, code, true, "moderation.remove")
}

func decide(ctx context.Context, viewer community.Viewer, code string, hidden bool, action string) error {
	if err := viewer.May(community.Moderate); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		list, err := head(ctx, code, "FOR UPDATE OF d")
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "UPDATE learning.decks SET hidden = ? WHERE id = ?", hidden, list.ID); err != nil {
			return err
		}
		if _, err := db.Exec(ctx, "UPDATE community.deck_reports SET status = 'closed' WHERE deck_id = ?", list.ID); err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, action, "deck", list.ID, nil)
	})
}
