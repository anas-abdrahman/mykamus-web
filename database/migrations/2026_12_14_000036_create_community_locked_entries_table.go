package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityLockedEntriesTable(ctx context.Context) error {
	if err := createSchema(ctx, "community"); err != nil {
		return err
	}

	return schema.Create(ctx, "community.locked_entries", func(table *schema.Blueprint) {
		table.ForeignID("entry_id").Primary().References("lexicon.entries").CascadeOnDelete()
		table.ForeignID("locked_by").References("identity.users")
		table.Timestamp("created_at").UseCurrent()
	})
}
