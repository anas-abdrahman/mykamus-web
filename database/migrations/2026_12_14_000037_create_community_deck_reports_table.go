package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityDeckReportsTable(ctx context.Context) error {
	if err := createSchema(ctx, "community"); err != nil {
		return err
	}

	err := schema.Create(ctx, "community.deck_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deck_id").References("learning.decks").CascadeOnDelete()
		table.Text("reason")
		table.Text("status").Default("open")
		table.Timestamp("created_at").UseCurrent()

		table.Check("deck_reports_reason_check", "reason IN ('spam', 'abuse', 'wrong', 'copyright', 'other')")
		table.Check("deck_reports_status_check", "status IN ('open', 'closed')")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE INDEX deck_reports_open ON community.deck_reports (deck_id) WHERE status = 'open'`,
	)
}
