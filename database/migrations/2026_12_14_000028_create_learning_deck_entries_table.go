package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLearningDeckEntriesTable(ctx context.Context) error {
	if err := createSchema(ctx, "learning"); err != nil {
		return err
	}

	return schema.Create(ctx, "learning.deck_entries", func(table *schema.Blueprint) {
		table.ForeignID("deck_id").References("learning.decks").CascadeOnDelete()
		table.ForeignID("entry_id").References("lexicon.entries").CascadeOnDelete()
		table.Integer("position")

		table.Primary("deck_id", "entry_id")
		table.Check("deck_entries_position_check", "position >= 0")
	})
}
