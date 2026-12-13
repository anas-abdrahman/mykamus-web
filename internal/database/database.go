// Package database keeps the database's tables up to date.
package database

import (
	"context"
	"fmt"
	"io/fs"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"mykamus/db"
	"mykamus/internal/dictionary"
	"mykamus/internal/store"
)

// Migrate applies what is new and fills an empty dictionary. It returns how many words were imported.
func Migrate(ctx context.Context, pool *pgxpool.Pool, dictionaryPath string) (int64, error) {
	files, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		return 0, err
	}
	connection := stdlib.OpenDBFromPool(pool)
	defer func() { _ = connection.Close() }()

	provider, err := goose.NewProvider(goose.DialectPostgres, connection, files)
	if err != nil {
		return 0, fmt.Errorf("read the migrations: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return 0, fmt.Errorf("migrate: %w", err)
	}
	return dictionary.Import(ctx, store.New(pool), dictionaryPath)
}
