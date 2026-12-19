// Package relations is how words are related: synonym, feminine form, plural and the like. Only a relation that a
// person has verified is ever shown. Words that merely share a translation are not related.
package relations

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
	"app/modules/community"
	"app/modules/dictionary"
)

// Role is what the other word is to the one being looked at.
type Role string

// The roles a related word may have.
const (
	RoleSynonym     Role = "synonym"
	RoleAntonym     Role = "antonym"
	RoleRelated     Role = "related"
	RoleMasculine   Role = "masculine"
	RoleFeminine    Role = "feminine"
	RoleSingular    Role = "singular"
	RolePlural      Role = "plural"
	RoleSource      Role = "source"
	RoleDerived     Role = "derived"
	RoleNarrower    Role = "narrower"
	RoleBroader     Role = "broader"
	RoleCollocation Role = "collocation"
)

// roles says what the other word is to the one being looked at: first when that one is the first word of the relation,
// second when it is the second. A relation of a type not listed here is not shown.
var roles = map[models.RelationType]struct{ first, second Role }{
	models.RelationSynonym:     {RoleSynonym, RoleSynonym},
	models.RelationAntonym:     {RoleAntonym, RoleAntonym},
	models.RelationRelated:     {RoleRelated, RoleRelated},
	models.RelationDerivedFrom: {RoleSource, RoleDerived},
	models.RelationFeminineOf:  {RoleMasculine, RoleFeminine},
	models.RelationPluralOf:    {RoleSingular, RolePlural},
	models.RelationBroader:     {RoleNarrower, RoleBroader},
	models.RelationCollocation: {RoleCollocation, RoleCollocation},
}

// order is the order the roles are listed in.
var order = []Role{
	RoleSynonym, RoleAntonym, RoleMasculine, RoleFeminine, RoleSingular, RolePlural, RoleSource, RoleDerived, RoleBroader,
	RoleNarrower, RoleCollocation, RoleRelated,
}

// Link is another word and what it is to the one being looked at.
type Link struct {
	ID       int64 `json:"id"`
	Relation Role  `json:"relation"`
	EntryID  int64 `json:"entry_id"`
}

type row struct {
	ID          int64
	FromEntryID int64
	ToEntryID   int64
	TypeCode    models.RelationType
}

func relations() *db.Query { return db.Table(tables.Relations) }

// Of lists the verified relations of a word.
func Of(ctx context.Context, entryID int64) ([]Link, error) {
	rows, err := relations().
		Select("id", "from_entry_id", "to_entry_id", "type_code").
		WhereEq("review_status", models.ReviewVerified).
		WhereGroup(func(touching *db.Query) *db.Query {
			return touching.WhereEq("from_entry_id", entryID).OrWhereEq("to_entry_id", entryID)
		}).
		OrderBy("id").
		Get[row](ctx)
	if err != nil {
		return nil, fmt.Errorf("relations of entry %d: %w", entryID, err)
	}

	links := []Link{}
	for _, found := range rows {
		role, known := roles[found.TypeCode]
		if !known {
			continue
		}
		link := Link{ID: found.ID, Relation: role.first, EntryID: found.ToEntryID}
		if found.ToEntryID == entryID {
			link.Relation, link.EntryID = role.second, found.FromEntryID
		}
		// A symmetric relation recorded from both sides is still one.
		if !slices.ContainsFunc(links, func(other Link) bool {
			return other.EntryID == link.EntryID && other.Relation == link.Relation
		}) {
			links = append(links, link)
		}
	}
	slices.SortStableFunc(links, func(first, second Link) int {
		return cmp.Compare(slices.Index(order, first.Relation), slices.Index(order, second.Relation))
	})
	return links, nil
}

// Add records that the first word is the given relation of the second. Whoever adds it has checked it.
func Add(ctx context.Context, staff models.User, from, to int64, relationType models.RelationType) error {
	if !staff.CanEdit() {
		return community.ErrForbidden
	}
	if _, known := roles[relationType]; !known {
		return community.Invalid{Field: "type", Message: "Unknown kind of relation."}
	}
	if from == to {
		return community.Invalid{Field: "to", Message: "A word cannot be related to itself."}
	}
	exists, err := dictionary.Entries().WhereEq("id", to).Exists(ctx)
	if err != nil {
		return err
	}
	if !exists {
		return community.Invalid{Field: "to", Message: "No word has that number."}
	}
	// Adding a relation that is recorded already verifies it.
	_, err = relations().UpsertSet(ctx,
		[]db.Values{{
			"from_entry_id": from, "to_entry_id": to, "type_code": relationType, "origin": models.OriginPerson,
			"review_status": models.ReviewVerified, "verified_by": staff.ID, "verified_at": time.Now(),
		}},
		[]string{"from_entry_id", "to_entry_id", "type_code"},
		db.Values{
			"review_status": models.ReviewVerified, "verified_by": db.Excluded("verified_by"),
			"verified_at": db.Excluded("verified_at"),
		})
	return err
}

// Remove forgets a relation. The words themselves stay.
func Remove(ctx context.Context, staff models.User, id int64) error {
	if !staff.CanEdit() {
		return community.ErrForbidden
	}
	_, err := relations().WhereEq("id", id).Delete(ctx)
	return err
}
