// Package lists is how a user puts words together and shares them by a link. Anyone with the link may
// read a list; only its owner changes it. Nothing is kept about who reads or practises.
package lists

import (
	"context"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
	"app/modules/community"
	"app/modules/community/access"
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

// decks starts a read of the lists as "deck", with the code that the public link carries in place of the private id.
func decks() *db.Query {
	return db.Table(tables.Decks + " as deck").SelectRaw("deck.public_id::text as code")
}

// openReports is the open reports of the list that the outer query reads as "deck".
func openReports() *db.Query {
	return db.Table(tables.DeckReports+" as report").
		WhereColumn("report.deck_id", "=", "deck.id").
		WhereEq("report.status", models.ReportOpen)
}

// Find reads the list with this code.
func Find(ctx context.Context, code string) (List, error) {
	list, err := head(ctx, code, false)
	if err != nil {
		return List{}, err
	}
	list.EntryIDs, err = db.Table(tables.DeckEntries).WhereEq("deck_id", list.ID).OrderBy("position").
		Pluck[int64](ctx, "entry_id")
	if err != nil {
		return List{}, err
	}
	return list, nil
}

// head reads a list without its words. Locked, it is held until the transaction ends.
func head(ctx context.Context, code string, locked bool) (List, error) {
	if !codePattern.MatchString(code) {
		return List{}, community.Missing(tables.Decks)
	}
	query := decks().
		Select("deck.id", "deck.owner_id", "deck.title", "deck.description", "deck.hidden").
		SelectSub(community.HandleOf("deck.owner_id"), "owner").
		WhereEq("deck.public_id", code)
	if locked {
		query = query.LockForUpdate()
	}
	return query.First[List](ctx)
}

// summaries starts a read of lists for a summary, newest first.
func summaries() *db.Query {
	words := db.Table(tables.DeckEntries+" as entry").SelectRaw("count(*)").WhereColumn("entry.deck_id", "=", "deck.id")
	return decks().Select("deck.title", "deck.hidden").SelectSub(words, "words").OrderByDesc("deck.id")
}

// withReasons adds the reasons of the open reports to a summary, for staff.
func withReasons(query *db.Query) *db.Query {
	return query.SelectSub(community.ReasonsOf(openReports(), community.ReasonsOnly), "reports")
}

// Mine returns the member's lists, newest first. Who said what about a list is for staff, so no reasons come with it.
func Mine(ctx context.Context, userID int64) ([]Summary, error) {
	return summaries().WhereEq("deck.owner_id", userID).Get[Summary](ctx)
}

// Reported returns the lists with open reports, for staff.
func Reported(ctx context.Context, viewer community.Viewer) ([]Summary, error) {
	if err := viewer.May(models.PermissionModerate); err != nil {
		return nil, err
	}
	return withReasons(summaries()).WhereExists(openReports()).Limit(community.PageSize).Get[Summary](ctx)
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
	return db.TransactionValue(ctx, func(ctx context.Context) (string, error) {
		// The member is held while their lists are counted, so two requests at once cannot both pass the limit.
		if _, err := db.Table(tables.Users).WhereEq("id", viewer.ID).LockForUpdate().Value[int64](ctx, "id"); err != nil {
			return "", err
		}
		kept, err := db.Table(tables.Decks).WhereEq("owner_id", viewer.ID).Count(ctx)
		if err != nil {
			return "", err
		}
		if kept >= MostLists {
			return "", community.Invalid{Field: "title", Message: "You have the most lists one account can keep."}
		}
		id, err := db.Table(tables.Decks).InsertGetID(ctx, db.Values{
			"owner_id": viewer.ID, "title": title, "description": description, "is_shared": true,
		})
		if err != nil {
			return "", err
		}
		created, err := decks().WhereEq("deck.id", id).First[struct{ Code string }](ctx)
		return created.Code, err
	})
}

func checked(title, description string) (string, string, error) {
	title, description = strings.TrimSpace(title), strings.TrimSpace(description)
	if title == "" {
		return "", "", community.Invalid{Field: "title", Message: "Give the list a name."}
	}
	return title, description, nil
}

// deck is one list for a change, whatever the change is.
func deck(listID int64) *db.Query { return db.Table(tables.Decks).WhereEq("id", listID) }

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
		_, err := deck(list.ID).Update(ctx, db.Values{"title": title, "description": description})
		return err
	})
}

// Add puts a word at the end of a list. Adding a word it already has does nothing.
func Add(ctx context.Context, viewer community.Viewer, code string, entryID int64) error {
	if err := access.MayTakePart(ctx, viewer); err != nil {
		return err
	}
	return own(ctx, viewer, code, func(ctx context.Context, list List) error {
		words := db.Table(tables.DeckEntries).WhereEq("deck_id", list.ID)
		if has, err := words.WhereEq("entry_id", entryID).Exists(ctx); err != nil || has {
			return err
		}
		if count, err := words.Count(ctx); err != nil {
			return err
		} else if count >= MostWords {
			return community.Invalid{Field: "entry_id", Message: "This list is full."}
		}
		last, err := words.Max[*int64](ctx, "position")
		if err != nil {
			return err
		}
		next := int64(0)
		if last != nil {
			next = *last + 1
		}
		return db.Table(tables.DeckEntries).Insert(ctx, db.Values{"deck_id": list.ID, "entry_id": entryID, "position": next})
	})
}

// Drop takes a word off a list.
func Drop(ctx context.Context, viewer community.Viewer, code string, entryID int64) error {
	return own(ctx, viewer, code, func(ctx context.Context, list List) error {
		_, err := db.Table(tables.DeckEntries).WhereEq("deck_id", list.ID).WhereEq("entry_id", entryID).Delete(ctx)
		return err
	})
}

// Delete removes a list and its link for good.
func Delete(ctx context.Context, viewer community.Viewer, code string) error {
	return own(ctx, viewer, code, func(ctx context.Context, list List) error {
		_, err := deck(list.ID).Delete(ctx)
		return err
	})
}

// own runs a change for the list's owner and holds the list until it is done. To anyone else the list is not there.
func own(ctx context.Context, viewer community.Viewer, code string, change func(context.Context, List) error) error {
	if !viewer.SignedIn() {
		return community.ErrSignIn
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		list, err := head(ctx, code, true)
		if err != nil {
			return err
		}
		if list.OwnerID != viewer.ID {
			return community.Missing(tables.Decks)
		}
		return change(ctx, list)
	})
}

// Report tells staff that something is wrong with a list. Nothing about the visitor is stored, so reports alone never
// hide a list: a person decides.
func Report(ctx context.Context, code string, reason models.ReportReason) error {
	if !slices.Contains(models.ReportReasons(), reason) {
		return community.Invalid{Field: "reason", Message: "Choose a reason."}
	}
	list, err := head(ctx, code, false)
	if err != nil {
		return err
	}
	// The list is held while its reports are counted, so two reports at once cannot both pass the limit.
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Table(tables.Decks).WhereEq("id", list.ID).LockForUpdate().Value[int64](ctx, "id"); err != nil {
			return err
		}
		open, err := db.Table(tables.DeckReports).WhereEq("deck_id", list.ID).WhereEq("status", models.ReportOpen).Count(ctx)
		if err != nil || open >= mostReports {
			return err
		}
		return db.Table(tables.DeckReports).Insert(ctx, db.Values{"deck_id": list.ID, "reason": reason})
	})
}

// Keep closes the reports of a list and shows it.
func Keep(ctx context.Context, viewer community.Viewer, code string) error {
	return decide(ctx, viewer, code, false, community.ActionModerationDismiss)
}

// Remove closes the reports of a list and hides it from everyone but its owner.
func Remove(ctx context.Context, viewer community.Viewer, code string) error {
	return decide(ctx, viewer, code, true, community.ActionModerationRemove)
}

// decide shows or hides a reported list, closes its reports and records the act.
func decide(ctx context.Context, viewer community.Viewer, code string, hidden bool, action community.AuditAction) error {
	// Checked before the list is looked for, so that nobody else learns which lists exist.
	if err := viewer.May(models.PermissionModerate); err != nil {
		return err
	}
	list, err := head(ctx, code, false)
	if err != nil {
		return err
	}
	reports := db.Table(tables.DeckReports).WhereEq("deck_id", list.ID)
	return community.Decide(ctx, viewer, reports, action, community.SubjectDeck, list.ID, func(ctx context.Context) error {
		// Held while it changes, so that a change by its owner waits.
		if _, err := db.Table(tables.Decks).WhereEq("id", list.ID).LockForUpdate().Value[int64](ctx, "id"); err != nil {
			return err
		}
		_, err := deck(list.ID).Update(ctx, db.Values{"hidden": hidden})
		return err
	})
}
