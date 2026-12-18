package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createModerationTables(ctx context.Context) error {
	if err := createSchema(ctx, "moderation"); err != nil {
		return err
	}

	return runInOrder(ctx,
		createSuspensionsTable,
		createAuditLogTable,
	)
}

func createSuspensionsTable(ctx context.Context) error {
	return schema.Create(ctx, "moderation.suspensions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").References("identity.users").CascadeOnDelete()
		table.Text("reason")
		table.Timestamp("until")
		table.ForeignID("created_by").References("identity.users")
		table.Timestamp("created_at").UseCurrent()

		table.Index("user_id", "until").Name("suspensions_user")
	})
}

func createAuditLogTable(ctx context.Context) error {
	return schema.Create(ctx, "moderation.audit_log", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("actor_id")
		table.Text("action")
		table.Text("subject_type")
		table.BigInteger("subject_id")
		table.JSONB("details").Default("{}")
		table.Timestamp("created_at").UseCurrent()

		table.Index("subject_type", "subject_id").Name("audit_log_subject")
	})
}
