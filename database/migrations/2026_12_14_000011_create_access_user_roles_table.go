package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAccessUserRolesTable(ctx context.Context) error {
	if err := createSchema(ctx, "access"); err != nil {
		return err
	}

	return schema.Create(ctx, "access.user_roles", func(table *schema.Blueprint) {
		table.ForeignID("user_id").References("identity.users").CascadeOnDelete()
		table.Text("role_code").References("access.roles", "code")
		table.ForeignID("granted_by").Nullable().References("identity.users").NullOnDelete()
		table.Timestamp("granted_at").UseCurrent()

		table.Primary("user_id", "role_code")
	})
}
