package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLexiconFormsTable(ctx context.Context) error {
	if err := createSchema(ctx, "lexicon"); err != nil {
		return err
	}

	err := schema.Create(ctx, "lexicon.forms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References("lexicon.entries").CascadeOnDelete()
		table.Text("language_code").References("language.languages", "code")
		table.Text("script_code").References("language.scripts", "code")
		table.Text("kind")
		table.SmallInteger("position").Default(0)
		table.Text("text")
		table.Text("normalized").Nullable().StoredAs("search.normalize(text, language_code)")

		table.Unique("entry_id", "kind", "position")
		table.Index("language_code", "normalized").Name("forms_normalized")
		table.Check("forms_kind_check", "kind IN ('headword', 'related', 'plural', 'variant', 'spelling')")
		table.Check("forms_position_check", "position >= 0")
		table.Check("forms_text_check", "text <> ''")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE INDEX forms_normalized_trgm ON lexicon.forms USING gin (normalized public.gin_trgm_ops)`,
	)
}
