package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCorpusTables(ctx context.Context) error {
	if err := createSchema(ctx, "corpus"); err != nil {
		return err
	}

	return runInOrder(ctx,
		createExamplesTable,
		createExampleTextsTable,
	)
}

func createExamplesTable(ctx context.Context) error {
	err := schema.Create(ctx, "corpus.examples", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").Nullable().References("lexicon.entries").CascadeOnDelete()
		table.SmallInteger("position").Default(0)

		table.Text("origin").Default("person")
		table.Text("review_status").Default("unverified")
		table.ForeignID("verified_by").Nullable().References("identity.users")
		table.Timestamp("verified_at").Nullable()

		table.Unique("entry_id", "position")
		table.Check("examples_position_check", "position >= 0")

		table.Check("examples_origin_check", "origin IN ('person', 'import', 'ai')")
		table.Check("examples_review_status_check", "review_status IN ('unverified', 'verified', 'rejected')")
		table.Check("examples_verified_by_check", "(review_status = 'unverified') = (verified_by IS NULL)")
		table.Check("examples_verified_at_check", "(verified_by IS NULL) = (verified_at IS NULL)")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE TRIGGER unverified_on_change BEFORE UPDATE ON corpus.examples
    FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change()`,
	)
}

func createExampleTextsTable(ctx context.Context) error {
	err := schema.Create(ctx, "corpus.example_texts", func(table *schema.Blueprint) {
		table.ForeignID("example_id").References("corpus.examples").CascadeOnDelete()
		table.Text("language_code").References("language.languages", "code")
		table.Text("text")

		table.Primary("example_id", "language_code")
		table.Check("example_texts_text_check", "text <> ''")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE FUNCTION corpus.unverify_example() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    UPDATE corpus.examples SET review_status = 'unverified', verified_by = NULL, verified_at = NULL
    WHERE id IN (NEW.example_id, OLD.example_id) AND review_status <> 'unverified';
    RETURN NULL;
END
$$`,
		`CREATE TRIGGER example_unverified AFTER INSERT OR UPDATE OR DELETE ON corpus.example_texts
    FOR EACH ROW EXECUTE FUNCTION corpus.unverify_example()`,
	)
}
