package migrations

import "go.laravel.com/db"

// All lists the migrations in the order they run.
var All = []db.Migration{
	{Name: "0001_01_01_000000_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	file("001_foundation"),
	file("002_reference"),
	file("003_auth_media"),
	file("004_lexicon"),
	file("005_linguistics"),
	file("006_knowledge"),
	file("007_search_ai"),
	file("008_learning"),
	file("009_assessment"),
	file("010_skills"),
	file("011_progress_tutoring"),
	file("012_access"),
	file("013_community"),
	file("014_discussion_social_reputation"),
	file("015_knowledge_review"),
	file("016_moderation_notifications"),
	file("017_verified_knowledge"),
	file("018_account_deletion"),
	file("019_community_corrections"),
	file("020_relation_types"),
	file("021_sign_in_identities"),
	file("022_community_safety"),
	file("023_word_list_reports"),
	file("024_two_account_kinds"),
	file("025_study_sync"),
	file("026_phrases"),
	file("027_phrase_sense"),
	file("028_senses"),
}
