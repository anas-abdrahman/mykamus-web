package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createLexiconPhraseWordsTable(ctx context.Context) error {
	if err := createSchema(ctx, "lexicon"); err != nil {
		return err
	}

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
