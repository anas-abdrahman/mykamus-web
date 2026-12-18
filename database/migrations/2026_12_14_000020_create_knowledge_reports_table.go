package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createKnowledgeReportsTable(ctx context.Context) error {
	if err := createSchema(ctx, "knowledge"); err != nil {
		return err
	}

	err := schema.Create(ctx, "knowledge.reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References("lexicon.entries").CascadeOnDelete()
		table.Text("message")
		table.Timestamp("resolved_at").Nullable()
		table.ForeignID("resolved_by").Nullable().References("identity.users").NullOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Index("entry_id").Name("reports_entry")
		table.Check("reports_message_check", "char_length(message) BETWEEN 1 AND 500")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE INDEX reports_open ON knowledge.reports (created_at) WHERE resolved_at IS NULL`,
	)
}
