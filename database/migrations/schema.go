package migrations

import (
	"context"
	"fmt"

	"go.laravel.com/db"

	sqlfiles "app/database/sql"
)

// file is a migration that runs one SQL file of database/sql/schema. To change the schema, add a new file and list it
// in All; a file that has run somewhere is never edited.
func file(name string) db.Migration {
	return db.Migration{Name: name, Run: func(ctx context.Context) error {
		statements, err := sqlfiles.Schema.ReadFile("schema/" + name + ".sql")
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		if _, err := db.Unprepared(ctx, string(statements)); err != nil {
			return fmt.Errorf("run migration %s: %w", name, err)
		}
		return nil
	}}
}
