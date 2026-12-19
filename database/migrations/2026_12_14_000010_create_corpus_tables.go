package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/database/tables"
)

func createCorpusTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaCorpus); err != nil {
		return err
	}

	return runInOrder(ctx,
		createExamplesTable,
		createExampleTextsTable,
	)
}

func createExamplesTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Examples, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").Nullable().References(tables.Entries).CascadeOnDelete()
		table.SmallInteger("position").Default(0)
		checkedKnowledge(table, "examples")

		table.Unique("entry_id", "position")
		table.Check("examples_position_check", "position >= 0")
	})
}

func createExampleTextsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.ExampleTexts, func(table *schema.Blueprint) {
		table.ForeignID("example_id").References(tables.Examples).CascadeOnDelete()
		table.Text("language_code").References(tables.Languages, "code")
		table.Text("text")

		table.Primary("example_id", "language_code")
		table.Check("example_texts_text_check", isNotEmpty("text"))
	})
}
