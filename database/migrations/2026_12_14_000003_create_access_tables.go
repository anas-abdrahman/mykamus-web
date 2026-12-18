package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAccessTables(ctx context.Context) error {
	if err := createSchema(ctx, "access"); err != nil {
		return err
	}

	return runInOrder(ctx,
		createRolesTable,
		createPermissionsTable,
		createRolePermissionsTable,
		createUserRolesTable,
		addUsersRoleKey,
	)
}

func createRolesTable(ctx context.Context) error {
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

func createPermissionsTable(ctx context.Context) error {
	err := schema.Create(ctx, "access.permissions", func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("description")
	})
	if err != nil {
		return err
	}

	return db.Table("access.permissions").Insert(ctx,
		db.Values{"code": "content.create", "description": "Suggest corrections, vote and make word lists"},
		db.Values{"code": "content.moderate", "description": "Handle reports, hide what should not be there and suspend accounts"},
	)
}

func createRolePermissionsTable(ctx context.Context) error {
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

func createUserRolesTable(ctx context.Context) error {
	return schema.Create(ctx, "access.user_roles", func(table *schema.Blueprint) {
		table.ForeignID("user_id").References("identity.users").CascadeOnDelete()
		table.Text("role_code").References("access.roles", "code")
		table.ForeignID("granted_by").Nullable().References("identity.users").NullOnDelete()
		table.Timestamp("granted_at").UseCurrent()

		table.Primary("user_id", "role_code")
	})
}

func addUsersRoleKey(ctx context.Context) error {
	return schema.Alter(ctx, "identity.users", func(table *schema.Blueprint) {
		table.Foreign("role").References("access.roles", "code")
	})
}
