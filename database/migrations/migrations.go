package migrations

import (
	"context"

	"go.laravel.com/db"
)

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_14_000001_set_database_search_path", Run: setDatabaseSearchPath},
	{Name: "2026_12_14_000002_create_search_functions", Run: createSearchFunctions},
	{Name: "2026_12_14_000003_create_language_languages_table", Run: createLanguageLanguagesTable},
	{Name: "2026_12_14_000004_create_language_scripts_table", Run: createLanguageScriptsTable},
	{Name: "2026_12_14_000005_create_language_parts_of_speech_table", Run: createLanguagePartsOfSpeechTable},
	{Name: "2026_12_14_000006_create_language_relation_types_table", Run: createLanguageRelationTypesTable},
	{Name: "2026_12_14_000007_create_access_roles_table", Run: createAccessRolesTable},
	{Name: "2026_12_14_000008_create_access_permissions_table", Run: createAccessPermissionsTable},
	{Name: "2026_12_14_000009_create_access_role_permissions_table", Run: createAccessRolePermissionsTable},
	{Name: "2026_12_14_000010_create_identity_users_table", Run: createIdentityUsersTable},
	{Name: "2026_12_14_000011_create_access_user_roles_table", Run: createAccessUserRolesTable},
	{Name: "2026_12_14_000012_create_moderation_suspensions_table", Run: createModerationSuspensionsTable},
	{Name: "2026_12_14_000013_create_moderation_audit_log_table", Run: createModerationAuditLogTable},
	{Name: "2026_12_14_000014_create_lexicon_entries_table", Run: createLexiconEntriesTable},
	{Name: "2026_12_14_000015_create_lexicon_forms_table", Run: createLexiconFormsTable},
	{Name: "2026_12_14_000016_create_lexicon_phrase_words_table", Run: createLexiconPhraseWordsTable},
	{Name: "2026_12_14_000017_create_translation_translations_table", Run: createTranslationTranslationsTable},
	{Name: "2026_12_14_000018_create_knowledge_unverify_on_change_function", Run: createKnowledgeUnverifyOnChangeFunction},
	{Name: "2026_12_14_000019_create_knowledge_revisions_table", Run: createKnowledgeRevisionsTable},
	{Name: "2026_12_14_000020_create_knowledge_reports_table", Run: createKnowledgeReportsTable},
	{Name: "2026_12_14_000021_create_semantics_relations_table", Run: createSemanticsRelationsTable},
	{Name: "2026_12_14_000022_create_morphology_roots_table", Run: createMorphologyRootsTable},
	{Name: "2026_12_14_000023_create_morphology_entry_morphology_table", Run: createMorphologyEntryMorphologyTable},
	{Name: "2026_12_14_000024_create_corpus_examples_table", Run: createCorpusExamplesTable},
	{Name: "2026_12_14_000025_create_corpus_example_texts_table", Run: createCorpusExampleTextsTable},
	{Name: "2026_12_14_000026_create_assistant_suggestions_table", Run: createAssistantSuggestionsTable},
	{Name: "2026_12_14_000027_create_learning_decks_table", Run: createLearningDecksTable},
	{Name: "2026_12_14_000028_create_learning_deck_entries_table", Run: createLearningDeckEntriesTable},
	{Name: "2026_12_14_000029_create_community_profiles_table", Run: createCommunityProfilesTable},
	{Name: "2026_12_14_000030_create_community_identities_table", Run: createCommunityIdentitiesTable},
	{Name: "2026_12_14_000031_create_community_terms_acceptances_table", Run: createCommunityTermsAcceptancesTable},
	{Name: "2026_12_14_000032_create_community_blocks_table", Run: createCommunityBlocksTable},
	{Name: "2026_12_14_000033_create_community_corrections_table", Run: createCommunityCorrectionsTable},
	{Name: "2026_12_14_000034_create_community_correction_votes_table", Run: createCommunityCorrectionVotesTable},
	{Name: "2026_12_14_000035_create_community_correction_reports_table", Run: createCommunityCorrectionReportsTable},
	{Name: "2026_12_14_000036_create_community_locked_entries_table", Run: createCommunityLockedEntriesTable},
	{Name: "2026_12_14_000037_create_community_deck_reports_table", Run: createCommunityDeckReportsTable},
	{Name: "2026_12_14_000038_create_progress_study_records_table", Run: createProgressStudyRecordsTable},
}

func createSchema(ctx context.Context, name string) error {
	_, err := db.Exec(ctx, "CREATE SCHEMA IF NOT EXISTS "+name)

	return err
}

func runStatements(ctx context.Context, statements ...string) error {
	for _, statement := range statements {
		if _, err := db.Unprepared(ctx, statement); err != nil {
			return err
		}
	}

	return nil
}
