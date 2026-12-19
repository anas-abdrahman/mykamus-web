package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/database/tables"
	"app/models"
)

// addTransitivityToEntriesTable records how many objects a verb takes, for the nahwu engine. It stays empty until
// someone or a rule decides it.
func addTransitivityToEntriesTable(ctx context.Context) error {
	return schema.Alter(ctx, tables.Entries, func(table *schema.Blueprint) {
		table.Text("transitivity").Nullable()
		table.Check("entries_transitivity_check", oneOf("transitivity", models.Transitivities()...))
	})
}
