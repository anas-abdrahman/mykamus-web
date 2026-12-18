package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createAccessPermissionsTable(ctx context.Context) error {
	if err := createSchema(ctx, "access"); err != nil {
		return err
	}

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
