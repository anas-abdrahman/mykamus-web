// Package sqlfiles holds the SQL that lays out the database. sqlc reads the same files.
package sqlfiles

import "embed"

// Schema holds the files of the schema directory, applied in the order of their names.
//
//go:embed schema/*.sql
var Schema embed.FS
