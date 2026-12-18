package feature_test

import (
	"context"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
)

// The database itself refuses a row that breaks one of these rules, whatever code writes it.
func TestTheDatabaseRefusesBrokenRows(t *testing.T) {
	client := open(t)
	owner := newAccount(client, models.Learner)
	entry := db.Table(tables.Entries).WhereEq("id", 1)

	for constraint, write := range map[string]func(context.Context) error{
		"entries_duplicate_of_check": func(ctx context.Context) error {
			_, err := entry.Update(ctx, db.Values{"duplicate_of": 1})
			return err
		},
		"entries_sense_check": func(ctx context.Context) error {
			_, err := entry.Update(ctx, db.Values{"main_entry_id": 2, "sense_position": nil})
			return err
		},
		"entries_main_entry_check": func(ctx context.Context) error {
			_, err := entry.Update(ctx, db.Values{"main_entry_id": 1, "sense_position": 2})
			return err
		},
		"users_email_check": func(ctx context.Context) error {
			return db.Table(tables.Users).Insert(ctx, db.Values{
				"name": "Mixed Case", "email": "Mixed@Example.com", "password": "unusable",
			})
		},
		"audit_log_details_check": func(ctx context.Context) error {
			return db.Table(tables.AuditLog).Insert(ctx, db.Values{
				"actor_id": owner.ID, "action": "test", "subject_type": "test", "subject_id": 1,
				"details": db.NewJSON([]int{1}),
			})
		},
		"decks_title_check": func(ctx context.Context) error {
			return db.Table(tables.Decks).Insert(ctx, db.Values{"owner_id": owner.ID, "title": ""})
		},
	} {
		err := db.Transaction(client.Context(), write)
		if err == nil || !strings.Contains(err.Error(), constraint) {
			t.Errorf("%s: got %v, want the row refused", constraint, err)
		}
	}
}
