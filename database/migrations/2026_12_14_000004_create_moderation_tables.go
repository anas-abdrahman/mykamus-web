package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/database/tables"
)

func createModerationTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaModeration); err != nil {
		return err
	}

	return runInOrder(ctx,
		createSuspensionsTable,
		createAuditLogTable,
	)
}

func createSuspensionsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Suspensions, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References(tables.Users).CascadeOnDelete()
		table.Text("reason")
		table.Timestamp("until")
		table.ForeignID("created_by").References(tables.Users)
		table.Timestamp("created_at").UseCurrent()

		table.Index("user_id", "until").Name("suspensions_user")
	})
}

func createAuditLogTable(ctx context.Context) error {
	return schema.Create(ctx, tables.AuditLog, func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("actor_id")
		table.Text("action")
		table.Text("subject_type")
		table.BigInteger("subject_id")
		table.JSONB("details").Default("{}")
		table.Timestamp("created_at").UseCurrent()

		table.Index("subject_type", "subject_id").Name("audit_log_subject")
		table.Check("audit_log_details_check", isJSONObject("details"))
	})
}
