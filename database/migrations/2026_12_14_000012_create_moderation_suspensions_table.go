package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createModerationSuspensionsTable(ctx context.Context) error {
	if err := createSchema(ctx, "moderation"); err != nil {
		return err
	}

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
