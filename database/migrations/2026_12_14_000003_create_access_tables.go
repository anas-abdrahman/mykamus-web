package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/database/tables"
	"app/models"
)

// The permission codes the community module checks, which cannot be imported here: a migration must not depend on the
// modules. They must stay equal to community.CreateContent and community.Moderate.
const (
	permissionCreateContent = "content.create"
	permissionModerate      = "content.moderate"
)

func createAccessTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaAccess); err != nil {
		return err
	}

	return runInOrder(ctx,
		createRolesTable,
		createPermissionsTable,
		createRolePermissionsTable,
		addUsersRoleKey,
	)
}

func createRolesTable(ctx context.Context) error {
	err := schema.Create(ctx, tables.Roles, func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("name")
	})
	if err != nil {
		return err
	}

	return db.Table(tables.Roles).Insert(ctx,
		db.Values{"code": string(models.Admin), "name": "Admin"},
		db.Values{"code": string(models.Learner), "name": "Learner"},
		db.Values{"code": string(models.Moderator), "name": "Moderator"},
	)
}

func createPermissionsTable(ctx context.Context) error {
	err := schema.Create(ctx, tables.Permissions, func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("description")
	})
	if err != nil {
		return err
	}

	return db.Table(tables.Permissions).Insert(ctx,
		db.Values{"code": permissionCreateContent, "description": "Suggest corrections, vote and make word lists"},
		db.Values{"code": permissionModerate, "description": "Handle reports, hide what should not be there and suspend accounts"},
	)
}

func createRolePermissionsTable(ctx context.Context) error {
	err := schema.Create(ctx, tables.RolePermissions, func(table *schema.Blueprint) {
		table.Text("role_code").References(tables.Roles, "code").CascadeOnDelete()
		table.Text("permission_code").References(tables.Permissions, "code").CascadeOnDelete()

		table.Primary("role_code", "permission_code")
	})
	if err != nil {
		return err
	}

	return db.Table(tables.RolePermissions).Insert(ctx,
		db.Values{"role_code": string(models.Learner), "permission_code": permissionCreateContent},
		db.Values{"role_code": string(models.Moderator), "permission_code": permissionCreateContent},
		db.Values{"role_code": string(models.Moderator), "permission_code": permissionModerate},
		db.Values{"role_code": string(models.Admin), "permission_code": permissionCreateContent},
		db.Values{"role_code": string(models.Admin), "permission_code": permissionModerate},
	)
}

func addUsersRoleKey(ctx context.Context) error {
	return schema.Alter(ctx, tables.Users, func(table *schema.Blueprint) {
		table.Foreign("role").References(tables.Roles, "code")
	})
}
