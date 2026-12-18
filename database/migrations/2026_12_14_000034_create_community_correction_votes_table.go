package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityCorrectionVotesTable(ctx context.Context) error {
	if err := createSchema(ctx, "community"); err != nil {
		return err
	}

	return schema.Create(ctx, "community.correction_votes", func(table *schema.Blueprint) {
		table.ForeignID("correction_id").References("community.corrections").CascadeOnDelete()
		table.ForeignID("user_id").References("identity.users")
		table.SmallInteger("weight")
		table.Timestamp("created_at").UseCurrent()

		table.Primary("correction_id", "user_id")
		table.Check("correction_votes_weight_check", "weight IN (-2, -1, 1, 2)")
	})
}
