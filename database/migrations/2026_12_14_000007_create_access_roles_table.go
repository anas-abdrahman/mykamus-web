package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAccessRolesTable(ctx context.Context) error {
	if err := createSchema(ctx, "access"); err != nil {
		return err
	}

	err := schema.Create(ctx, "access.roles", func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("name")
	})
	if err != nil {
		return err
	}

	return db.Table("access.roles").Insert(ctx,
		db.Values{"code": "admin", "name": "Admin"},
		db.Values{"code": "learner", "name": "Learner"},
		db.Values{"code": "moderator", "name": "Moderator"},
	)
}
