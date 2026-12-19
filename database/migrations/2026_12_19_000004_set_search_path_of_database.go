package migrations

import (
	"context"

	"go.laravel.com/db"

	"app/database/tables"
)

// setSearchPathOfDatabase gives the database itself the search path every connection of the app sets, so that a
// connection opened without the app's settings finds every schema too: the test databases are rebuilt that way, and
// without it migrate:fresh there drops only the tables of public and the migrations then fail.
func setSearchPathOfDatabase(ctx context.Context) error {
	_, err := db.Exec(ctx, "DO $$ BEGIN EXECUTE format('ALTER DATABASE %I SET search_path TO "+tables.SearchPath()+
		"', current_database()); END $$")

	return err
}
