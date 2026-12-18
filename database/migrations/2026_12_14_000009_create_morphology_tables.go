package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/database/tables"
	"app/models"
)

func createMorphologyTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaMorphology); err != nil {
		return err
	}

	return runInOrder(ctx,
		createRootsTable,
		createEntryMorphologyTable,
	)
}

func createRootsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Roots, func(table *schema.Blueprint) {
		table.ID()
		table.Text("language_code").Default(string(models.LanguageArabic)).References(tables.Languages, "code")
		table.Text("letters")
		table.Text("meaning").Default("")
		checkedKnowledge(table, "roots")

		table.Unique("language_code", "letters")
		table.Check("roots_letters_check", isNotEmpty("letters"))
	})
}

func createEntryMorphologyTable(ctx context.Context) error {
	return schema.Create(ctx, tables.EntryMorphology, func(table *schema.Blueprint) {
		table.ForeignID("entry_id").Primary().References(tables.Entries).CascadeOnDelete()
		table.ForeignID("root_id").Nullable().References(tables.Roots)
		table.SmallInteger("verb_form").Nullable()
		checkedKnowledge(table, "entry_morphology")

		table.Index("root_id").Name("entry_morphology_root")
		table.Check("entry_morphology_verb_form_check", "verb_form BETWEEN 1 AND 15")
	})
}
