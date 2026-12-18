package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLexiconTables(ctx context.Context) error {
	if err := createSchema(ctx, "lexicon"); err != nil {
		return err
	}

	return runInOrder(ctx,
		createEntriesTable,
		createFormsTable,
		createPhraseWordsTable,
	)
}

func createEntriesTable(ctx context.Context) error {
	err := schema.Create(ctx, "lexicon.entries", func(table *schema.Blueprint) {
		table.ID()
		table.UUID("public_id").Unique().Default(db.Raw("gen_random_uuid()"))
		table.Text("language_code").Default("ar").References("language.languages", "code")
		table.Text("part_of_speech_code").Nullable().References("language.parts_of_speech", "code")
		table.Text("entry_kind").Default("word")
		table.Text("entry_kind_origin").Default("rule")
		table.ForeignID("main_entry_id").Nullable().References("lexicon.entries").NullOnDelete()
		table.SmallInteger("sense_position").Nullable()
		table.ForeignID("duplicate_of").Nullable().References("lexicon.entries").NullOnDelete()
		table.Text("grouping_origin").Default("rule")
		table.Boolean("hidden").Default(false)
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("main_entry_id").Name("entries_main_entry")
		table.Check("entries_entry_kind_check", "entry_kind IN ('word', 'phrase')")
		table.Check("entries_entry_kind_origin_check", "entry_kind_origin IN ('rule', 'person')")
		table.Check("entries_sense_position_check", "sense_position >= 1")
		table.Check("entries_grouping_origin_check", "grouping_origin IN ('rule', 'person')")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE FUNCTION lexicon.keep_entry() RETURNS trigger
    LANGUAGE plpgsql AS $$
BEGIN
    IF NOT OLD.hidden OR EXISTS (SELECT 1 FROM knowledge.revisions WHERE entry_id = OLD.id) THEN
        RAISE EXCEPTION 'entry % is hidden, never erased', OLD.id USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN OLD;
END
$$`,
		`CREATE TRIGGER entries_kept BEFORE DELETE ON lexicon.entries FOR EACH ROW EXECUTE FUNCTION lexicon.keep_entry()`,
	)
}

func createFormsTable(ctx context.Context) error {
	return schema.Create(ctx, "lexicon.forms", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References("lexicon.entries").CascadeOnDelete()
		table.Text("language_code").References("language.languages", "code")
		table.Text("script_code").References("language.scripts", "code")
		table.Text("kind")
		table.SmallInteger("position").Default(0)
		table.Text("text")

		table.Unique("entry_id", "kind", "position")
		table.Check("forms_kind_check", "kind IN ('headword', 'related', 'plural', 'variant', 'spelling')")
		table.Check("forms_position_check", "position >= 0")
		table.Check("forms_text_check", "text <> ''")
	})
}

func createPhraseWordsTable(ctx context.Context) error {
	return schema.Create(ctx, "lexicon.phrase_words", func(table *schema.Blueprint) {
		table.ForeignID("phrase_entry_id").References("lexicon.entries").CascadeOnDelete()
		table.ForeignID("word_entry_id").References("lexicon.entries").CascadeOnDelete()
		table.SmallInteger("position").Default(0)
		table.Text("origin").Default("rule")
		table.Text("review_status").Default("unverified")
		table.Timestamp("created_at").UseCurrent()
		table.Text("basis").Default("spelling")

		table.Primary("phrase_entry_id", "word_entry_id")
		table.Index("word_entry_id").Name("phrase_words_word")
		table.Check("phrase_words_position_check", "position >= 0")
		table.Check("phrase_words_origin_check", "origin IN ('rule', 'person')")
		table.Check("phrase_words_review_status_check", "review_status IN ('unverified', 'verified', 'rejected')")
		table.Check("phrase_words_basis_check", "basis IN ('meaning', 'only', 'spelling')")
		table.Check("phrase_words_entries_check", "phrase_entry_id <> word_entry_id")
	})
}
