package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSemanticsTables(ctx context.Context) error {
	if err := createSchema(ctx, "semantics"); err != nil {
		return err
	}

	return runInOrder(ctx,
		createRelationsTable,
	)
}

func createRelationsTable(ctx context.Context) error {
	err := schema.Create(ctx, "semantics.relations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("from_entry_id").References("lexicon.entries").CascadeOnDelete()
		table.ForeignID("to_entry_id").References("lexicon.entries").CascadeOnDelete()
		table.Text("type_code").References("language.relation_types", "code")
		table.Text("note").Default("")
		table.Timestamp("created_at").UseCurrent()

		table.Text("origin").Default("person")
		table.Text("review_status").Default("unverified")
		table.ForeignID("verified_by").Nullable().References("identity.users")
		table.Timestamp("verified_at").Nullable()

		table.Unique("from_entry_id", "to_entry_id", "type_code")
		table.Index("to_entry_id").Name("relations_to")
		table.Check("relations_entries_check", "from_entry_id <> to_entry_id")

		table.Check("relations_origin_check", "origin IN ('person', 'import', 'ai')")
		table.Check("relations_review_status_check", "review_status IN ('unverified', 'verified', 'rejected')")
		table.Check("relations_verified_by_check", "(review_status = 'unverified') = (verified_by IS NULL)")
		table.Check("relations_verified_at_check", "(verified_by IS NULL) = (verified_at IS NULL)")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE TRIGGER unverified_on_change BEFORE UPDATE ON semantics.relations
    FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change()`,
	)
}
