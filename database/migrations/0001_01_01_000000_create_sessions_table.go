package migrations

import (
	"context"

	"go.laravel.com/session"
)

// createSessionsTable is the framework's own table; staff accounts are in auth.users.
func createSessionsTable(ctx context.Context) error {
	return session.CreateTable(ctx)
}
