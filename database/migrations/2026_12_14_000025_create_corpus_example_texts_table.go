package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCorpusExampleTextsTable(ctx context.Context) error {
	if err := createSchema(ctx, "corpus"); err != nil {
		return err
	}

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
