package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAccessRolePermissionsTable(ctx context.Context) error {
	if err := createSchema(ctx, "access"); err != nil {
		return err
	}

	err := schema.Create(ctx, "access.role_permissions", func(table *schema.Blueprint) {
		table.Text("role_code").References("access.roles", "code").CascadeOnDelete()
		table.Text("permission_code").References("access.permissions", "code").CascadeOnDelete()

		table.Primary("role_code", "permission_code")
	})
	if err != nil {
		return err
	}

	return db.Table("access.role_permissions").Insert(ctx,
		db.Values{"role_code": "learner", "permission_code": "content.create"},
		db.Values{"role_code": "moderator", "permission_code": "content.create"},
		db.Values{"role_code": "moderator", "permission_code": "content.moderate"},
		db.Values{"role_code": "admin", "permission_code": "content.create"},
		db.Values{"role_code": "admin", "permission_code": "content.moderate"},
	)
}
