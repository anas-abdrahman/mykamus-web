package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createKnowledgeTables(ctx context.Context) error {
	if err := createSchema(ctx, "knowledge"); err != nil {
		return err
	}

	return runInOrder(ctx,
		createRevisionsTable,
		createReportsTable,
	)
}

func createRevisionsTable(ctx context.Context) error {
	return schema.Create(ctx, "knowledge.revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References("lexicon.entries").CascadeOnDelete()
		table.JSONB("content")
		table.Text("note").Nullable()
		table.Text("status")
		table.BigInteger("version").Nullable().Unique()
		table.ForeignID("author_id").References("identity.users")
		table.ForeignID("reviewer_id").Nullable().References("identity.users")
		table.ForeignID("publisher_id").Nullable().References("identity.users")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("entry_id").Name("revisions_entry")
		table.Check("revisions_content_check", "jsonb_typeof(content) = 'object'")
		table.Check("revisions_status_check", "status IN ('draft', 'reviewed', 'published')")
		table.Check("revisions_version_check", "version IS NULL OR status = 'published'")
	})
}

func createReportsTable(ctx context.Context) error {
	return schema.Create(ctx, "knowledge.reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References("lexicon.entries").CascadeOnDelete()
		table.Text("message")
		table.Timestamp("resolved_at").Nullable()
		table.ForeignID("resolved_by").Nullable().References("identity.users").NullOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Index("entry_id").Name("reports_entry")
		table.Index("resolved_at", "created_at").Name("reports_open")
		table.Check("reports_message_check", "char_length(message) BETWEEN 1 AND 500")
	})
}
