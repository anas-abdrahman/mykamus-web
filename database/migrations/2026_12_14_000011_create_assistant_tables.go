package migrations

import (
	"context"

	"go.laravel.com/schema"

	"app/database/tables"
)

func createAssistantTables(ctx context.Context) error {
	if err := createSchema(ctx, schemaAssistant); err != nil {
		return err
	}

	return runInOrder(ctx,
		createSuggestionsTable,
	)
}

func createSuggestionsTable(ctx context.Context) error {
	return schema.Create(ctx, tables.AssistantSuggestions, func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").Nullable().References(tables.Entries).CascadeOnDelete()
		table.Text("arabic")
		table.Text("model")
		table.JSONB("content")
		table.Integer("input_tokens").Default(0)
		table.Integer("output_tokens").Default(0)
		table.ForeignID("requested_by").Nullable().References(tables.Users).NullOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Index("entry_id").Name("suggestions_entry")
		table.Index("created_at").Name("suggestions_created")
		table.Check("suggestions_content_check", isJSONObject("content"))
		table.Check("suggestions_input_tokens_check", "input_tokens >= 0")
		table.Check("suggestions_output_tokens_check", "output_tokens >= 0")
	})
}
