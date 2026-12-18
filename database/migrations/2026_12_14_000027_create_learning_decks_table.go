package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLearningDecksTable(ctx context.Context) error {
	if err := createSchema(ctx, "learning"); err != nil {
		return err
	}

	return schema.Create(ctx, "learning.decks", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("public_id").Unique().Default(db.Raw("gen_random_uuid()"))
		table.ForeignID("owner_id").References("identity.users").CascadeOnDelete()
		table.Text("title")
		table.Text("description").Default("")
		table.Boolean("is_shared").Default(false)
		table.Timestamp("created_at").UseCurrent()
		table.Boolean("hidden").Default(false)

		table.Index("owner_id").Name("decks_owner")
	})
}
