package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/database/tables"
)

func createLearningTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaLearning); err != nil {
		return err
	}

	return runInOrder(ctx,
		createDecksTable,
		createDeckEntriesTable,
	)
}

func createDecksTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Decks, func(table *schema.Blueprint) {
		table.ID()
		table.UUID("public_id").Unique().Default(db.Raw("gen_random_uuid()"))
		table.ForeignID("owner_id").References(tables.Users).CascadeOnDelete()
		table.Text("title")
		table.Text("description").Default("")
		table.Boolean("is_shared").Default(false)
		table.Timestamp("created_at").UseCurrent()
		table.Boolean("hidden").Default(false)

		table.Index("owner_id").Name("decks_owner")
		table.Check("decks_title_check", "char_length(title) BETWEEN 1 AND 100")
		table.Check("decks_description_check", "char_length(description) <= 500")
	})
}

func createDeckEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, tables.DeckEntries, func(table *schema.Blueprint) {
		table.ForeignID("deck_id").References(tables.Decks).CascadeOnDelete()
		table.ForeignID("entry_id").References(tables.Entries).CascadeOnDelete()
		table.Integer("position")

		table.Primary("deck_id", "entry_id")
		table.Index("entry_id").Name("deck_entries_entry")
		table.Check("deck_entries_position_check", "position >= 0")
	})
}
