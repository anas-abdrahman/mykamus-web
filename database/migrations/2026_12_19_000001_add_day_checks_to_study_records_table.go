package migrations

import (
	"context"
	"strconv"

	"go.laravel.com/schema"

	"app/database/tables"
	"app/models"
)

func addDayChecksToStudyRecordsTable(ctx context.Context) error {
	return schema.Alter(ctx, tables.StudyRecords, func(table *schema.Blueprint) {
		table.Check("study_records_due_day_check", "due_day >= 0")
		table.Check("study_records_counted_day_check", "counted_day >= "+strconv.Itoa(models.NeverCounted))
	})
}
