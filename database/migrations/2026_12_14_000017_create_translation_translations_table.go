package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTranslationTranslationsTable(ctx context.Context) error {
	if err := createSchema(ctx, "translation"); err != nil {
		return err
	}

	err := schema.Create(ctx, "translation.translations", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References("lexicon.entries").CascadeOnDelete()
		table.Text("language_code").References("language.languages", "code")
		table.SmallInteger("sense_group").Default(0)
		table.SmallInteger("position")
		table.Text("text")
		table.Text("normalized").Nullable().StoredAs("search.normalize(text, language_code)")

		table.Unique("entry_id", "language_code", "position")
		table.Index("language_code", "normalized").Name("translations_normalized")
		table.Check("translations_sense_group_check", "sense_group >= 0")
		table.Check("translations_position_check", "position >= 0")
		table.Check("translations_text_check", "text <> ''")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE INDEX translations_normalized_trgm ON translation.translations USING gin (normalized public.gin_trgm_ops)`,
	)
}
