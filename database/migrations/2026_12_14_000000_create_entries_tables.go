package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createEntriesTables(ctx context.Context) error {
	err := schema.Create(ctx, "entries", func(table *schema.Blueprint) {
		table.BigInteger("id").Primary()
		table.Text("arabic")
		table.Text("arabic_search")
		table.Text("form")
		table.Text("malay")
		table.Text("english")
		table.Boolean("hidden").Default(false)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "entry_revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").Constrained().CascadeOnDelete()
		table.Text("arabic")
		table.Text("form")
		table.Text("malay")
		table.Text("english")
		table.Boolean("hidden").Default(false)
		table.Text("note").Nullable()
		table.String("status")
		table.BigInteger("version").Nullable().Unique()
		table.ForeignID("author_id").References("users")
		table.ForeignID("reviewer_id").Nullable().References("users")
		table.ForeignID("publisher_id").Nullable().References("users")
		table.Timestamps()

		table.Index("entry_id")
	})
	if err != nil {
		return err
	}

	// An entry has at most one correction that is not published yet.
	_, err = db.Exec(ctx, "create unique index entry_revisions_one_open_index on entry_revisions (entry_id) where status <> 'published'")
	return err
}
