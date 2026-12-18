package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createKnowledgeRevisionsTable(ctx context.Context) error {
	if err := createSchema(ctx, "knowledge"); err != nil {
		return err
	}

	err := schema.Create(ctx, "knowledge.revisions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References("lexicon.entries").CascadeOnDelete()
		table.JSONB("content")
		table.Text("note").Nullable()
		table.Text("status")
		table.BigInteger("version").Nullable().Unique()
		table.ForeignID("author_id").References("identity.users")
		table.ForeignID("reviewer_id").Nullable().References("identity.users")
		table.ForeignID("publisher_id").Nullable().References("identity.users")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("entry_id").Name("revisions_entry")
		table.Check("revisions_content_check", "jsonb_typeof(content) = 'object'")
		table.Check("revisions_status_check", "status IN ('draft', 'reviewed', 'published')")
		table.Check("revisions_version_check", "version IS NULL OR status = 'published'")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE UNIQUE INDEX revisions_one_open ON knowledge.revisions (entry_id) WHERE status <> 'published'`,
	)
}
