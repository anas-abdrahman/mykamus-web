package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLanguageScriptsTable(ctx context.Context) error {
	if err := createSchema(ctx, "language"); err != nil {
		return err
	}

	err := schema.Create(ctx, "language.scripts", func(table *schema.Blueprint) {
		table.Text("code").Primary()
		table.Text("name")
		table.Text("direction").Default("ltr")

		table.Check("scripts_code_check", `code ~ '^[A-Z][a-z]{3}$'`)
		table.Check("scripts_direction_check", "direction IN ('ltr', 'rtl')")
	})
	if err != nil {
		return err
	}

	return db.Table("language.scripts").Insert(ctx,
		db.Values{"code": "Arab", "name": "Arabic", "direction": "rtl"},
		db.Values{"code": "Latn", "name": "Latin", "direction": "ltr"},
	)
}
