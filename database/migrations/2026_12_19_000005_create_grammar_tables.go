package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/schema"

	"app/database/tables"
	"app/models"
)

// createGrammarTables holds the sentences of nahwu: each sentence fully voweled with its translation, each of its
// words with the i'rab a teacher confirms, and the teachers' reviews. The database's own search path is set again so
// that it names the new schema too.
func createGrammarTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaGrammar); err != nil {
		return err
	}

	return runInOrder(ctx,
		createSentencesTable,
		createSentenceWordsTable,
		createIrabReviewsTable,
		setSearchPathOfDatabase,
	)
}

func createSentencesTable(ctx context.Context) error {
	return schema.Create(ctx, tables.Sentences, func(table *schema.Blueprint) {
		table.ID()
		table.Text("text")
		table.Text("text_plain")
		table.Text("translation_ms")
		table.Text("translation_en").Nullable()
		table.SmallInteger("level").Default(models.FirstGrammarLevel)
		table.Text("source").Default(string(models.SourceTeacher))
		checkedKnowledge(table, "sentences")
		table.ForeignID("created_by").Nullable().References(tables.Users).NullOnDelete()
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Index("review_status", "level").Name("sentences_review_level")
		table.Check("sentences_text_check", isNotEmpty("text"))
		table.Check("sentences_translation_ms_check", isNotEmpty("translation_ms"))
		table.Check("sentences_level_check",
			fmt.Sprintf("level BETWEEN %d AND %d", models.FirstGrammarLevel, models.LastGrammarLevel))
		table.Check("sentences_source_check", oneOf("source", models.SentenceSources()...))
	})
}

func createSentenceWordsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.SentenceWords, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sentence_id").References(tables.Sentences).CascadeOnDelete()
		table.SmallInteger("position")
		table.Text("text")
		table.ForeignID("entry_id").Nullable().References(tables.Entries).NullOnDelete()
		table.Text("word_type")
		table.Text("role").Nullable()
		table.Text("state").Nullable()
		table.Text("sign").Nullable()
		table.Text("sign_kind").Nullable()
		table.SmallInteger("governor_position").Nullable()
		table.Text("irab_text").Default("")
		table.Text("origin").Default(string(models.OriginRule))

		table.Unique("sentence_id", "position")
		table.Check("sentence_words_position_check", "position >= 1")
		table.Check("sentence_words_text_check", isNotEmpty("text"))
		table.Check("sentence_words_word_type_check", oneOf("word_type", models.GrammarWordTypes()...))
		table.Check("sentence_words_role_check", oneOf("role", models.GrammarRoles()...))
		table.Check("sentence_words_state_check", oneOf("state", models.CaseStates()...))
		table.Check("sentence_words_sign_check", oneOf("sign", models.CaseSigns()...))
		table.Check("sentence_words_sign_kind_check", oneOf("sign_kind", models.SignKinds()...))
		table.Check("sentence_words_governor_check", "governor_position IS NULL OR governor_position >= 1")
		table.Check("sentence_words_origin_check", oneOf("origin", models.Deciders()...))
	})
}

func createIrabReviewsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.IrabReviews, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("sentence_id").References(tables.Sentences).CascadeOnDelete()
		table.ForeignID("reviewer_id").References(tables.Users).CascadeOnDelete()
		table.Text("decision")
		table.Text("note").Default("")
		table.Timestamp("created_at").UseCurrent()

		table.Unique("sentence_id", "reviewer_id")
		table.Check("irab_reviews_decision_check", oneOf("decision", models.ReviewDecisions()...))
	})
}
