package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createMorphologyEntryMorphologyTable(ctx context.Context) error {
	if err := createSchema(ctx, "morphology"); err != nil {
		return err
	}

	err := schema.Create(ctx, "morphology.entry_morphology", func(table *schema.Blueprint) {
		table.ForeignID("entry_id").Primary().References("lexicon.entries").CascadeOnDelete()
		table.ForeignID("root_id").Nullable().References("morphology.roots")
		table.SmallInteger("verb_form").Nullable()

		table.Text("origin").Default("person")
		table.Text("review_status").Default("unverified")
		table.ForeignID("verified_by").Nullable().References("identity.users")
		table.Timestamp("verified_at").Nullable()

		table.Index("root_id").Name("entry_morphology_root")
		table.Check("entry_morphology_verb_form_check", "verb_form BETWEEN 1 AND 15")

		table.Check("entry_morphology_origin_check", "origin IN ('person', 'import', 'ai')")
		table.Check("entry_morphology_review_status_check", "review_status IN ('unverified', 'verified', 'rejected')")
		table.Check("entry_morphology_verified_by_check", "(review_status = 'unverified') = (verified_by IS NULL)")
		table.Check("entry_morphology_verified_at_check", "(verified_by IS NULL) = (verified_at IS NULL)")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE TRIGGER unverified_on_change BEFORE UPDATE ON morphology.entry_morphology
    FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change()`,
	)
}
