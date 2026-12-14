package migrations

import "go.laravel.com/db"

// All lists the migrations in the order they run.
var All = []db.Migration{
	{Name: "0001_01_01_000000_create_sessions_table", Run: createSessionsTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	file("001_foundation"),
	file("002_language"),
	file("003_accounts"),
	file("004_dictionary"),
	file("005_editing"),
	file("006_learning"),
}
