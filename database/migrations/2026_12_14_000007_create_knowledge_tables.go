package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/database/tables"
	"app/models"
)

func createKnowledgeTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaKnowledge); err != nil {
		return err
	}

	return runInOrder(ctx,
		createRevisionsTable,
		createReportsTable,
	)
}

func createRevisionsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Revisions, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References(tables.Entries).CascadeOnDelete()
		table.JSONB("content")
		table.Text("note").Nullable()
		table.Text("status")
		table.BigInteger("version").Nullable().Unique()
		table.ForeignID("author_id").References(tables.Users)
		table.ForeignID("reviewer_id").Nullable().References(tables.Users)
		table.ForeignID("publisher_id").Nullable().References(tables.Users)
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("entry_id").Name("revisions_entry")
		table.Check("revisions_content_check", isJSONObject("content"))
		table.Check("revisions_status_check", oneOf("status", models.RevisionStatuses()...))
		table.Check("revisions_version_check", "version IS NULL OR "+equalTo("status", models.Published))
	})
}

func createReportsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Reports, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References(tables.Entries).CascadeOnDelete()
		table.Text("message")
		table.Timestamp("resolved_at").Nullable()
		table.ForeignID("resolved_by").Nullable().References(tables.Users).NullOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Index("entry_id").Name("reports_entry")
		table.Index("resolved_at", "created_at").Name("reports_open")
		table.Check("reports_message_check", "char_length(message) BETWEEN 1 AND 500")
	})
}
