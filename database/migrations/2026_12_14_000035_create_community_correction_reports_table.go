package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityCorrectionReportsTable(ctx context.Context) error {
	if err := createSchema(ctx, "community"); err != nil {
		return err
	}

	err := schema.Create(ctx, "community.correction_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("correction_id").References("community.corrections").CascadeOnDelete()
		table.ForeignID("reporter_id").References("identity.users")
		table.Text("reason")
		table.Text("details").Default("")
		table.Text("status").Default("open")
		table.Timestamp("created_at").UseCurrent()

		table.Unique("correction_id", "reporter_id")
		table.Check("correction_reports_reason_check", "reason IN ('spam', 'abuse', 'wrong', 'copyright', 'other')")
		table.Check("correction_reports_details_check", "char_length(details) <= 500")
		table.Check("correction_reports_status_check", "status IN ('open', 'closed')")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE INDEX correction_reports_open ON community.correction_reports (correction_id) WHERE status = 'open'`,
	)
}
