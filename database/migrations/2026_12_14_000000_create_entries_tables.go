package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createEntriesTables lays out the dictionary: an entry, its terms and examples, the corrections made to it and the
// mistakes visitors report.
func createEntriesTables(ctx context.Context) error {
	for _, create := range []func(context.Context) error{createEntries, createTerms, createExamples, createRevisions, createReports} {
		if err := create(ctx); err != nil {
			return err
		}
	}
	return nil
}

func createEntries(ctx context.Context) error {
	return schema.Create(ctx, "entries", func(table *schema.Blueprint) {
		table.BigInteger("id").Primary()
		table.Text("arabic_search")
		table.Text("word_type").Default("")
		table.Text("root").Default("")
		table.Text("plural").Default("")
		table.Boolean("hidden").Default(false)
		table.Timestamps()

		table.Index("root")
	})
}

func createTerms(ctx context.Context) error {
	return schema.Create(ctx, "terms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").Constrained().CascadeOnDelete()
		table.String("language")
		table.String("kind")
		table.SmallInteger("sense")
		table.SmallInteger("position")
		table.Text("text")

		table.Index("entry_id", "language", "position")
		table.Index("language", "text")
	})
}

func createExamples(ctx context.Context) error {
	return schema.Create(ctx, "entry_examples", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").Constrained().CascadeOnDelete()
		table.Text("arabic")
		table.Text("malay").Default("")
		table.Text("english").Default("")
		table.SmallInteger("position")

		table.Index("entry_id")
	})
}

func createRevisions(ctx context.Context) error {
	err := schema.Create(ctx, "entry_revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").Constrained().CascadeOnDelete()
		table.JSONB("content")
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

func createReports(ctx context.Context) error {
	return schema.Create(ctx, "reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").Constrained().CascadeOnDelete()
		table.Text("message")
		table.Boolean("resolved").Default(false)
		table.Timestamps()

		table.Index("resolved", "created_at")
	})
}
