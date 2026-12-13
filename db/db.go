// Package db holds the SQL files of the database.
package db

import "embed"

// Migrations are applied in the order of their file names.
//
//go:embed migrations/*.sql
var Migrations embed.FS
