package migrations

import (
	"context"

	"go.laravel.com/db"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_14_000001_create_language_tables", Run: createLanguageTables},
	{Name: "2026_12_14_000002_create_identity_tables", Run: createIdentityTables},
	{Name: "2026_12_14_000003_create_access_tables", Run: createAccessTables},
	{Name: "2026_12_14_000004_create_moderation_tables", Run: createModerationTables},
	{Name: "2026_12_14_000005_create_lexicon_tables", Run: createLexiconTables},
	{Name: "2026_12_14_000006_create_translation_tables", Run: createTranslationTables},
	{Name: "2026_12_14_000007_create_knowledge_tables", Run: createKnowledgeTables},
	{Name: "2026_12_14_000008_create_semantics_tables", Run: createSemanticsTables},
	{Name: "2026_12_14_000009_create_morphology_tables", Run: createMorphologyTables},
	{Name: "2026_12_14_000010_create_corpus_tables", Run: createCorpusTables},
	{Name: "2026_12_14_000011_create_assistant_tables", Run: createAssistantTables},
	{Name: "2026_12_14_000012_create_learning_tables", Run: createLearningTables},
	{Name: "2026_12_14_000013_create_community_tables", Run: createCommunityTables},
	{Name: "2026_12_14_000014_create_progress_tables", Run: createProgressTables},
	{Name: "2026_12_19_000001_add_day_checks_to_study_records_table", Run: addDayChecksToStudyRecordsTable},
	{Name: "2026_12_19_000002_add_resolved_check_to_reports_table", Run: addResolvedCheckToReportsTable},
	{Name: "2026_12_19_000003_add_transitivity_to_entries_table", Run: addTransitivityToEntriesTable},
	{Name: "2026_12_19_000004_set_search_path_of_database", Run: setSearchPathOfDatabase},
	{Name: "2026_12_19_000005_create_grammar_tables", Run: createGrammarTables},
}

// The Postgres schemas the tables live in, one for each part of the system.
const (
	schemaLanguage    = "language"
	schemaIdentity    = "identity"
	schemaAccess      = "access"
	schemaModeration  = "moderation"
	schemaLexicon     = "lexicon"
	schemaTranslation = "translation"
	schemaKnowledge   = "knowledge"
	schemaSemantics   = "semantics"
	schemaMorphology  = "morphology"
	schemaCorpus      = "corpus"
	schemaAssistant   = "assistant"
	schemaLearning    = "learning"
	schemaCommunity   = "community"
	schemaProgress    = "progress"
	schemaGrammar     = "grammar"
)

func createSchema(ctx context.Context, name string) error {
	_, err := db.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+name)

	return err
}

func runInOrder(ctx context.Context, steps ...func(context.Context) error) error {
	for _, step := range steps {
		if err := step(ctx); err != nil {
			return err
		}
	}

	return nil
}
