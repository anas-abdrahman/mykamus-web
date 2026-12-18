package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createIdentityUsersTable(ctx context.Context) error {
	if err := createSchema(ctx, "identity"); err != nil {
		return err
	}

	return schema.Create(ctx, "identity.users", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("public_id").Unique().Default(db.Raw("gen_random_uuid()"))
		table.Text("name")
		table.Text("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.Text("password")
		table.Text("role").References("access.roles", "code")
		table.Text("remember_token").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()
		table.Timestamp("anonymised_at").Nullable()
	})
}
