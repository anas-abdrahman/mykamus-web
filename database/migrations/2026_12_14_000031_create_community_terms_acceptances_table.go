package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityTermsAcceptancesTable(ctx context.Context) error {
	if err := createSchema(ctx, "community"); err != nil {
		return err
	}

	return schema.Create(ctx, "community.terms_acceptances", func(table *schema.Blueprint) {
		table.ForeignID("user_id").References("identity.users").CascadeOnDelete()
		table.Integer("version")
		table.Timestamp("accepted_at").UseCurrent()

		table.Primary("user_id", "version")
	})
}
