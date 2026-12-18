package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"

	"app/database/tables"
	"app/models"
)

func createLexiconTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaLexicon); err != nil {
		return err
	}

	return runInOrder(ctx,
		createEntriesTable,
		createFormsTable,
		createPhraseWordsTable,
	)
}

func createEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Entries, func(table *schema.Blueprint) {
		table.ID()
		table.UUID("public_id").Unique().Default(db.Raw("gen_random_uuid()"))
		table.Text("language_code").Default(string(models.LanguageArabic)).References(tables.Languages, "code")
		table.Text("part_of_speech_code").Nullable().References(tables.PartsOfSpeech, "code")
		table.Text("entry_kind").Default(string(models.EntryWord))
		table.Text("entry_kind_origin").Default(string(models.OriginRule))
		table.ForeignID("main_entry_id").Nullable().References(tables.Entries).NullOnDelete()
		table.SmallInteger("sense_position").Nullable()
		table.ForeignID("duplicate_of").Nullable().References(tables.Entries).NullOnDelete()
		table.Text("grouping_origin").Default(string(models.OriginRule))
		table.Boolean("hidden").Default(false)
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("main_entry_id").Name("entries_main_entry")
		table.Check("entries_entry_kind_check", oneOf("entry_kind", models.EntryKinds()...))
		table.Check("entries_entry_kind_origin_check", oneOf("entry_kind_origin", models.Deciders()...))
		table.Check("entries_sense_position_check", "sense_position >= 1")
		table.Check("entries_sense_check", "(main_entry_id IS NULL) = (sense_position IS NULL)")
		table.Check("entries_main_entry_check", "(main_entry_id = id) = (sense_position = 1)")
		table.Check("entries_duplicate_of_check", "duplicate_of <> id")
		table.Check("entries_grouping_origin_check", oneOf("grouping_origin", models.Deciders()...))
	})
}

func createFormsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Forms, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References(tables.Entries).CascadeOnDelete()
		table.Text("language_code").References(tables.Languages, "code")
		table.Text("script_code").References(tables.Scripts, "code")
		table.Text("kind")
		table.SmallInteger("position").Default(0)
		table.Text("text")

		table.Unique("entry_id", "kind", "position")
		table.Check("forms_kind_check", oneOf("kind", models.FormKinds()...))
		table.Check("forms_position_check", "position >= 0")
		table.Check("forms_text_check", isNotEmpty("text"))
	})
}

func createPhraseWordsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.PhraseWords, func(table *schema.Blueprint) {
		table.ForeignID("phrase_entry_id").References(tables.Entries).CascadeOnDelete()
		table.ForeignID("word_entry_id").References(tables.Entries).CascadeOnDelete()
		table.SmallInteger("position").Default(0)
		table.Text("origin").Default(string(models.OriginRule))
		table.Text("review_status").Default(string(models.ReviewUnverified))
		table.Timestamp("created_at").UseCurrent()
		table.Text("basis").Default(string(models.BasisSpelling))

		table.Primary("phrase_entry_id", "word_entry_id")
		table.Index("word_entry_id").Name("phrase_words_word")
		table.Check("phrase_words_position_check", "position >= 0")
		table.Check("phrase_words_origin_check", oneOf("origin", models.Deciders()...))
		table.Check("phrase_words_review_status_check", oneOf("review_status", models.ReviewStatuses()...))
		table.Check("phrase_words_basis_check", oneOf("basis", models.PhraseBases()...))
		table.Check("phrase_words_entries_check", "phrase_entry_id <> word_entry_id")
	})
}
