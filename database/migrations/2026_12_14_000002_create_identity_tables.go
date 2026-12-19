package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/database/tables"
	"app/models"
)

func createIdentityTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaIdentity); err != nil {
		return err
	}

	return runInOrder(ctx,
		createUsersTable,
	)
}

func createUsersTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Users, func(table *schema.Blueprint) {
		table.ID()
		table.UUID("public_id").Unique().Default(db.Raw("gen_random_uuid()"))
		table.Text("name")
		table.Text("email").Unique()
		table.Timestamp("email_verified_at").Nullable()
		table.Text("password")
		table.Text("role").Default(string(models.Learner))
		table.Text("remember_token").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()
		table.Timestamp("anonymised_at").Nullable()

		table.Check("users_email_check", "email = lower(email)")
	})
}
