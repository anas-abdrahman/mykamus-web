package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityIdentitiesTable(ctx context.Context) error {
	if err := createSchema(ctx, "community"); err != nil {
		return err
	}

	return schema.Create(ctx, "community.identities", func(table *schema.Blueprint) {
		table.Text("subject").Primary()
		table.ForeignID("user_id").Unique().References("identity.users").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()
	})
}
