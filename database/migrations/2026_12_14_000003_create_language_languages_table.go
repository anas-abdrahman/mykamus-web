package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLanguageLanguagesTable(ctx context.Context) error {
	if err := createSchema(ctx, "language"); err != nil {
		return err
	}

	err := schema.Create(ctx, "language.languages", func(table *schema.Blueprint) {
		table.Text("code")
		table.Text("name")
		table.Text("native_name")
		table.Text("direction").Default("ltr")
		table.Text("parent_code").Nullable()
		table.Boolean("is_active").Default(true)

		table.Primary("code")
		table.Foreign("parent_code").References("language.languages", "code")
		table.Check("languages_code_check", `code ~ '^[a-z]{2,3}(-[A-Za-z0-9]+)*$'`)
		table.Check("languages_direction_check", "direction IN ('ltr', 'rtl')")
	})
	if err != nil {
		return err
	}

	return db.Table("language.languages").Insert(ctx,
		db.Values{"code": "ar", "name": "Arabic", "native_name": "العربية", "direction": "rtl"},
		db.Values{"code": "ms", "name": "Malay", "native_name": "Bahasa Melayu", "direction": "ltr"},
		db.Values{"code": "en", "name": "English", "native_name": "English", "direction": "ltr"},
	)
}
