package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createLexiconEntriesTable(ctx context.Context) error {
	if err := createSchema(ctx, "lexicon"); err != nil {
		return err
	}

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

		table.Check("entries_entry_kind_check", "entry_kind IN ('word', 'phrase')")
		table.Check("entries_entry_kind_origin_check", "entry_kind_origin IN ('rule', 'person')")
		table.Check("entries_sense_position_check", "sense_position >= 1")
		table.Check("entries_grouping_origin_check", "grouping_origin IN ('rule', 'person')")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE INDEX entries_main_entry ON lexicon.entries (main_entry_id) WHERE main_entry_id IS NOT NULL`,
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
