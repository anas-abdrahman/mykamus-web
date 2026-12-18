package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityCorrectionsTable(ctx context.Context) error {
	if err := createSchema(ctx, "community"); err != nil {
		return err
	}

	err := schema.Create(ctx, "community.corrections", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References("lexicon.entries").CascadeOnDelete()
		table.ForeignID("author_id").References("identity.users")
		table.JSONB("content")
		table.JSONB("previous")
		table.Text("note").Default("")
		table.Text("status").Default("pending")
		table.ForeignID("decided_by").Nullable().References("identity.users")
		table.Timestamp("decided_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Boolean("hidden").Default(false)

		table.Index("status", "id").Name("corrections_listing")
		table.Index("author_id", "status").Name("corrections_author")
		table.Check("corrections_content_check", "jsonb_typeof(content) = 'object'")
		table.Check("corrections_previous_check", "jsonb_typeof(previous) = 'object'")
		table.Check("corrections_note_check", "char_length(note) <= 500")
		table.Check("corrections_status_check", "status IN ('pending', 'approved', 'rejected', 'outdated', 'undone')")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE UNIQUE INDEX corrections_one_pending ON community.corrections (entry_id, author_id) WHERE status = 'pending'`,
	)
}
