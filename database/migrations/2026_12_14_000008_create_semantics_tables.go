package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/database/tables"
)

func createSemanticsTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaSemantics); err != nil {
		return err
	}

	return runInOrder(ctx,
		createRelationsTable,
	)
}

func createRelationsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Relations, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("from_entry_id").References(tables.Entries).CascadeOnDelete()
		table.ForeignID("to_entry_id").References(tables.Entries).CascadeOnDelete()
		table.Text("type_code").References(tables.RelationTypes, "code")
		table.Text("note").Default("")
		table.Timestamp("created_at").UseCurrent()
		checkedKnowledge(table, "relations")

		table.Unique("from_entry_id", "to_entry_id", "type_code")
		table.Index("to_entry_id").Name("relations_to")
		table.Check("relations_entries_check", "from_entry_id <> to_entry_id")
	})
}
