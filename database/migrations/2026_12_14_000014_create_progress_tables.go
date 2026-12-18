package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/database/tables"
	"app/models"
)

func createProgressTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaProgress); err != nil {
		return err
	}

	return runInOrder(ctx,
		createStudyRecordsTable,
	)
}

func createStudyRecordsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.StudyRecords, func(table *schema.Blueprint) {
		table.ForeignID("user_id").References(tables.Users).CascadeOnDelete()
		table.ForeignID("entry_id").References(tables.Entries).CascadeOnDelete()
		table.Text("skill")
		table.Integer("box")
		table.Integer("due_day")
		table.Integer("recalls")
		table.Integer("counted_day")
		table.BigInteger("answered_at").Default(0)

		table.Primary("user_id", "entry_id", "skill")
		table.Index("entry_id").Name("study_records_entry")
		table.Check("study_records_skill_check", oneOf("skill", models.Skills()...))
		table.Check("study_records_box_check", "box BETWEEN 0 AND 5")
		table.Check("study_records_recalls_check", "recalls >= 0")
		table.Check("study_records_answered_at_check", "answered_at >= 0")
	})
}
