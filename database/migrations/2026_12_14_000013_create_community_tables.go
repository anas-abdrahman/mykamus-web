package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCommunityTables(ctx context.Context) error {
	if err := createSchema(ctx, "community"); err != nil {
		return err
	}

	return runInOrder(ctx,
		createProfilesTable,
		createIdentitiesTable,
		createTermsAcceptancesTable,
		createBlocksTable,
		createCorrectionsTable,
		createCorrectionVotesTable,
		createCorrectionReportsTable,
		createLockedEntriesTable,
		createDeckReportsTable,
	)
}

func createProfilesTable(ctx context.Context) error {
	return schema.Create(ctx, "community.profiles", func(table *schema.Blueprint) {
		table.ForeignID("user_id").Primary().References("identity.users").CascadeOnDelete()
		table.Text("handle").Unique()
		table.Text("display_name")
		table.Text("bio").Default("")
		table.Timestamp("created_at").UseCurrent()
		table.Timestamp("updated_at").UseCurrent()

		table.Check("profiles_handle_check", `handle ~ '^[a-z0-9_]{3,30}$'`)
	})
}

func createIdentitiesTable(ctx context.Context) error {
	return schema.Create(ctx, "community.identities", func(table *schema.Blueprint) {
		table.Text("subject").Primary()
		table.ForeignID("user_id").Unique().References("identity.users").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()
	})
}

func createTermsAcceptancesTable(ctx context.Context) error {
	return schema.Create(ctx, "community.terms_acceptances", func(table *schema.Blueprint) {
		table.ForeignID("user_id").References("identity.users").CascadeOnDelete()
		table.Integer("version")
		table.Timestamp("accepted_at").UseCurrent()

		table.Primary("user_id", "version")
	})
}

func createBlocksTable(ctx context.Context) error {
	return schema.Create(ctx, "community.blocks", func(table *schema.Blueprint) {
		table.ForeignID("blocker_id").References("identity.users").CascadeOnDelete()
		table.ForeignID("blocked_id").References("identity.users").CascadeOnDelete()
		table.Timestamp("created_at").UseCurrent()

		table.Primary("blocker_id", "blocked_id")
		table.Check("blocks_users_check", "blocker_id <> blocked_id")
	})
}

func createCorrectionsTable(ctx context.Context) error {
	err := schema.Create(ctx, "community.corrections", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("entry_id").References("lexicon.entries").CascadeOnDelete()
		table.ForeignID("author_id").References("identity.users")
		table.JSONB("content")
		table.JSONB("previous")
		table.Text("note").Default("")
		table.Text("status").Default("pending")
		table.ForeignID("decided_by").Nullable().References("identity.users")
		table.Timestamp("decided_at").Nullable()
		table.Timestamp("created_at").UseCurrent()
		table.Boolean("hidden").Default(false)

		table.Index("status", "id").Name("corrections_listing")
		table.Index("author_id", "status").Name("corrections_author")
		table.Check("corrections_content_check", "jsonb_typeof(content) = 'object'")
		table.Check("corrections_previous_check", "jsonb_typeof(previous) = 'object'")
		table.Check("corrections_note_check", "char_length(note) <= 500")
		table.Check("corrections_status_check", "status IN ('pending', 'approved', 'rejected', 'outdated', 'undone')")
	})
	if err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE UNIQUE INDEX corrections_one_pending ON community.corrections (entry_id, author_id) WHERE status = 'pending'`,
	)
}

func createCorrectionVotesTable(ctx context.Context) error {
	return schema.Create(ctx, "community.correction_votes", func(table *schema.Blueprint) {
		table.ForeignID("correction_id").References("community.corrections").CascadeOnDelete()
		table.ForeignID("user_id").References("identity.users")
		table.SmallInteger("weight")
		table.Timestamp("created_at").UseCurrent()

		table.Primary("correction_id", "user_id")
		table.Check("correction_votes_weight_check", "weight IN (-2, -1, 1, 2)")
	})
}

func createCorrectionReportsTable(ctx context.Context) error {
	return schema.Create(ctx, "community.correction_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("correction_id").References("community.corrections").CascadeOnDelete()
		table.ForeignID("reporter_id").References("identity.users")
		table.Text("reason")
		table.Text("details").Default("")
		table.Text("status").Default("open")
		table.Timestamp("created_at").UseCurrent()

		table.Unique("correction_id", "reporter_id")
		table.Index("correction_id", "status").Name("correction_reports_open")
		table.Check("correction_reports_reason_check", "reason IN ('spam', 'abuse', 'wrong', 'copyright', 'other')")
		table.Check("correction_reports_details_check", "char_length(details) <= 500")
		table.Check("correction_reports_status_check", "status IN ('open', 'closed')")
	})
}

func createLockedEntriesTable(ctx context.Context) error {
	return schema.Create(ctx, "community.locked_entries", func(table *schema.Blueprint) {
		table.ForeignID("entry_id").Primary().References("lexicon.entries").CascadeOnDelete()
		table.ForeignID("locked_by").References("identity.users")
		table.Timestamp("created_at").UseCurrent()
	})
}

func createDeckReportsTable(ctx context.Context) error {
	return schema.Create(ctx, "community.deck_reports", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("deck_id").References("learning.decks").CascadeOnDelete()
		table.Text("reason")
		table.Text("status").Default("open")
		table.Timestamp("created_at").UseCurrent()

		table.Index("deck_id", "status").Name("deck_reports_open")
		table.Check("deck_reports_reason_check", "reason IN ('spam', 'abuse', 'wrong', 'copyright', 'other')")
		table.Check("deck_reports_status_check", "status IN ('open', 'closed')")
	})
}
