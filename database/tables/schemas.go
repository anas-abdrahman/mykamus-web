package tables

import "strings"

// Schemas are the PostgreSQL schemas the tables live in, in the order a table named without its schema is looked
// for.
var Schemas = []string{
	"public", "language", "identity", "access", "lexicon", "translation", "semantics", "morphology", "corpus",
	"knowledge", "assistant", "community", "learning", "progress", "moderation", "grammar",
}

// SearchPath is Schemas as PostgreSQL's search_path names them, so that a table can be named without its schema and
// migrate:fresh finds the tables of every schema.
func SearchPath() string { return strings.Join(Schemas, ", ") }
