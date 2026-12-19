package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/database/tables"
)

func createTranslationTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaTranslation); err != nil {
		return err
	}

	return runInOrder(ctx,
		createTranslationsTable,
	)
}

func createTranslationsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Translations, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References(tables.Entries).CascadeOnDelete()
		table.Text("language_code").References(tables.Languages, "code")
		table.SmallInteger("sense_group").Default(0)
		table.SmallInteger("position")
		table.Text("text")

		table.Unique("entry_id", "language_code", "position")
		table.Check("translations_sense_group_check", "sense_group >= 0")
		table.Check("translations_position_check", "position >= 0")
		table.Check("translations_text_check", isNotEmpty("text"))
	})
}
