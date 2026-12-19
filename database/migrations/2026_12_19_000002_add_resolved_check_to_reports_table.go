package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/database/tables"
)

func addResolvedCheckToReportsTable(ctx context.Context) error {
	return schema.Alter(ctx, tables.Reports, func(table *schema.Blueprint) {
		table.Check("reports_resolved_check", "resolved_by IS NULL OR resolved_at IS NOT NULL")
	})
}
