package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityProfilesTable(ctx context.Context) error {
	if err := createSchema(ctx, "community"); err != nil {
		return err
	}

	return schema.Create(ctx, "community.profiles", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Primary().References("identity.users").CascadeOnDelete()
		table.Text("handle").Unique()
		table.Text("display_name")
		table.Text("bio").Default("")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Check("profiles_handle_check", `handle ~ '^[a-z0-9_]{3,30}$'`)
	})
}
