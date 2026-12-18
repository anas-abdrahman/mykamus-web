package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityBlocksTable(ctx context.Context) error {
	if err := createSchema(ctx, "community"); err != nil {
		return err
	}

	return schema.Create(ctx, "community.blocks", func(table *schema.Blueprint) {
		table.ForeignID("blocker_id").References("identity.users").CascadeOnDelete()
		table.ForeignID("blocked_id").References("identity.users").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Primary("blocker_id", "blocked_id")
		table.Check("blocks_users_check", "blocker_id <> blocked_id")
	})
}
