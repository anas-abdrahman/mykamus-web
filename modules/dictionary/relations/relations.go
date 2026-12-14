// Package relations is how words are related: synonym, feminine form, plural and the like. Only a relation that a
// person has verified is ever shown. Words that merely share a translation are not related.
package relations

import (
	"context"
	"fmt"
	"slices"

	"go.laravel.com/db"

	"app/models"
	"app/modules/community"
)

// Types are the relations someone can record, as "the first word is … the second".
var Types = []string{"synonym", "antonym", "related", "derived_from", "feminine_of", "plural_of", "broader", "collocation"}

// kinds says what the other word is to the one being looked at: first when that one is the first word of the relation,
// second when it is the second. A relation of a type not listed here is not shown.
var kinds = map[string]struct{ first, second string }{
	"synonym":      {"synonym", "synonym"},
	"antonym":      {"antonym", "antonym"},
	"related":      {"related", "related"},
	"derived_from": {"source", "derived"},
	"feminine_of":  {"masculine", "feminine"},
	"plural_of":    {"singular", "plural"},
	"broader":      {"narrower", "broader"},
	"collocation":  {"collocation", "collocation"},
}

// order is the order the kinds are listed in.
var order = []string{
	"synonym", "antonym", "masculine", "feminine", "singular", "plural", "source", "derived", "broader", "narrower",
	"collocation", "related",
}

// Link is another word and what it is to the one being looked at.
type Link struct {
	ID       int64  `json:"id"`
	Relation string `json:"relation"`
	EntryID  int64  `json:"entry_id"`
}

type row struct {
	ID          int64
	FromEntryID int64
	ToEntryID   int64
	TypeCode    string
}

// Of lists the verified relations of a word.
func Of(ctx context.Context, entryID int64) ([]Link, error) {
	rows, err := db.Select[row](ctx, `SELECT id, from_entry_id, to_entry_id, type_code FROM semantics.relations
WHERE review_status = 'verified' AND (from_entry_id = ? OR to_entry_id = ?) ORDER BY id`, entryID, entryID)
	if err != nil {
		return nil, fmt.Errorf("relations of entry %d: %w", entryID, err)
	}

	links := []Link{}
	for _, r := range rows {
		kind, known := kinds[r.TypeCode]
		if !known {
			continue
		}
		link := Link{ID: r.ID, Relation: kind.first, EntryID: r.ToEntryID}
		if r.ToEntryID == entryID {
			link.Relation, link.EntryID = kind.second, r.FromEntryID
		}
		// A symmetric relation recorded from both sides is still one.
		if !slices.ContainsFunc(links, func(other Link) bool {
			return other.EntryID == link.EntryID && other.Relation == link.Relation
		}) {
			links = append(links, link)
		}
	}
	slices.SortStableFunc(links, func(a, b Link) int {
		return slices.Index(order, a.Relation) - slices.Index(order, b.Relation)
	})
	return links, nil
}

// Add records that the first word is the given relation of the second. Whoever adds it has checked it.
func Add(ctx context.Context, staff models.User, from, to int64, typeCode string) error {
	if !staff.CanEdit() {
		return community.ErrForbidden
	}
	if _, known := kinds[typeCode]; !known {
		return community.Invalid{Field: "type", Message: "Jenis hubungan tidak dikenali."}
	}
	if from == to {
		return community.Invalid{Field: "to", Message: "Perkataan tidak boleh berhubung dengan dirinya."}
	}
	found, err := db.Select[struct{ ID int64 }](ctx, "SELECT id FROM lexicon.entries WHERE id = ?", to)
	if err != nil {
		return err
	}
	if len(found) == 0 {
		return community.Invalid{Field: "to", Message: "Tiada perkataan dengan nombor itu."}
	}
	_, err = db.Exec(ctx, `INSERT INTO semantics.relations
    (from_entry_id, to_entry_id, type_code, origin, review_status, verified_by, verified_at)
VALUES (?, ?, ?, 'person', 'verified', ?, now())
ON CONFLICT (from_entry_id, to_entry_id, type_code)
DO UPDATE SET review_status = 'verified', verified_by = excluded.verified_by, verified_at = now()`,
		from, to, typeCode, staff.ID)
	return err
}

// Remove forgets a relation. The words themselves stay.
func Remove(ctx context.Context, staff models.User, id int64) error {
	if !staff.CanEdit() {
		return community.ErrForbidden
	}
	_, err := db.Exec(ctx, "DELETE FROM semantics.relations WHERE id = ?", id)
	return err
}
