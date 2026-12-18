package commands

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"go.laravel.com/console"
)

// CarryData copies what an older database holds into this one, freshly migrated and empty: the dictionary as it was
// edited, the accounts and everything they made. It is how the site moves to the fresh schema without losing an
// editor's change, a user's word list or their practice. Only the tables the site uses are carried, and of each only
// the columns both databases have; ids are kept, so the Android app's favourites still point at the same words.
type CarryData struct {
	from string
}

// Flags declares --from.
func (command *CarryData) Flags(flags *flag.FlagSet) {
	flags.StringVar(&command.from, "from", "", "the address of the older database (postgres://…)")
}

// Name is what you type to run the command.
func (*CarryData) Name() string { return "db:carry" }

// Description is shown by the list command.
func (*CarryData) Description() string {
	return "Copy the dictionary, accounts and their data from an older database into this fresh one"
}

// carried are the tables copied, each after those it points at. The reference data (languages, roles, permissions)
// is written by the migrations.
var carried = []string{
	"identity.users", "access.user_roles",
	"community.profiles", "community.identities", "community.terms_acceptances", "community.blocks",
	"moderation.suspensions", "moderation.audit_log",
	"lexicon.entries", "lexicon.forms", "translation.translations", "lexicon.phrase_words", "semantics.relations",
	"morphology.roots", "morphology.entry_morphology", "corpus.examples", "corpus.example_texts",
	"knowledge.revisions", "knowledge.reports", "assistant.suggestions",
	"community.corrections", "community.correction_votes", "community.correction_reports",
	"community.locked_entries",
	"learning.decks", "learning.deck_entries", "community.deck_reports", "progress.study_records",
}

// rowFilters leave out what the fresh schema no longer holds: kinds of account and groups of permissions retired with
// the features they served. A retired kind of account becomes a user.
var rowFilters = map[string]string{
	"access.user_roles": "role_code IN (SELECT code FROM pg_temp.kept_roles)",
}

// columnValues are how a column is read from the older database when it is not copied as it is.
var columnValues = map[string]string{
	"identity.users.role": "CASE WHEN role = 'admin' THEN 'admin' ELSE 'learner' END",
}

// Run copies each table, then numbers new rows after the last one copied.
func (command *CarryData) Run(ctx context.Context, terminal *console.Console) error {
	if command.from == "" {
		return errors.New("give the older database with --from")
	}
	to := os.Getenv("DATABASE_URL")
	if to == "" {
		return errors.New("DATABASE_URL is not set")
	}
	source, err := pgx.Connect(ctx, command.from)
	if err != nil {
		return fmt.Errorf("the older database: %w", err)
	}
	defer source.Close(ctx)
	target, err := pgx.Connect(ctx, to)
	if err != nil {
		return fmt.Errorf("this database: %w", err)
	}
	defer target.Close(ctx)

	for _, table := range []string{"identity.users", "lexicon.entries"} {
		var rows int64
		if err := target.QueryRow(ctx, "SELECT count(*) FROM "+table).Scan(&rows); err != nil {
			return fmt.Errorf("this database is not migrated: %w", err)
		}
		if rows > 0 {
			return fmt.Errorf("this database already has rows in %s: carry only into a fresh one", table)
		}
	}
	roles, err := codes(ctx, target, "SELECT code FROM access.roles")
	if err != nil {
		return err
	}
	if _, err := source.Exec(ctx, "CREATE TEMP TABLE kept_roles (code text)"); err != nil {
		return err
	}
	if _, err := source.CopyFrom(ctx, pgx.Identifier{"kept_roles"}, []string{"code"},
		pgx.CopyFromSlice(len(roles), func(index int) ([]any, error) { return []any{roles[index]}, nil })); err != nil {
		return err
	}

	tx, err := target.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // a no-op once committed
	// An example copied as it was checked stays checked: the trigger that asks for a new check is for edits.
	if _, err := tx.Exec(ctx, "ALTER TABLE corpus.example_texts DISABLE TRIGGER example_unverified"); err != nil {
		return err
	}
	for _, table := range carried {
		copied, err := carryTable(ctx, source, tx, table)
		if err != nil {
			return fmt.Errorf("%s: %w", table, err)
		}
		terminal.Infof("  %-30s %d rows", table, copied)
	}
	if _, err := tx.Exec(ctx, "ALTER TABLE corpus.example_texts ENABLE TRIGGER example_unverified"); err != nil {
		return err
	}
	if err := continueNumbering(ctx, tx); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	terminal.Success("Carried. Now run dictionary:phrases --write and dictionary:senses --write.")
	return nil
}

// carryTable copies the columns both databases have, as the older one holds them.
func carryTable(ctx context.Context, source *pgx.Conn, target pgx.Tx, table string) (int64, error) {
	schema, name, _ := strings.Cut(table, ".")
	columnsOf := `SELECT column_name FROM information_schema.columns
WHERE table_schema = $1 AND table_name = $2 AND is_generated = 'NEVER' ORDER BY ordinal_position`
	theirs, err := codes(ctx, source, columnsOf, schema, name)
	if err != nil {
		return 0, err
	}
	if len(theirs) == 0 {
		return 0, nil // the older database never had the table
	}
	ours, err := codes(ctx, target, columnsOf, schema, name)
	if err != nil {
		return 0, err
	}
	shared := []string{}
	read := []string{}
	for _, column := range ours {
		if !slices.Contains(theirs, column) {
			continue
		}
		shared = append(shared, column)
		if value, changed := columnValues[table+"."+column]; changed {
			read = append(read, value)
		} else {
			read = append(read, pgx.Identifier{column}.Sanitize())
		}
	}
	query := "SELECT " + strings.Join(read, ", ") + " FROM " + pgx.Identifier{schema, name}.Sanitize()
	if filter, found := rowFilters[table]; found {
		query += " WHERE " + filter
	}
	rows, err := source.Query(ctx, query)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	return target.CopyFrom(ctx, pgx.Identifier{schema, name}, shared, rows)
}

// continueNumbering makes each numbered column (an identity or a serial) number new rows after the last one copied.
func continueNumbering(ctx context.Context, target pgx.Tx) error {
	rows, err := target.Query(ctx, `SELECT table_schema, table_name, column_name FROM information_schema.columns
WHERE (is_identity = 'YES' OR column_default LIKE 'nextval(%')
    AND table_schema NOT IN ('public', 'pg_catalog', 'information_schema')`)
	if err != nil {
		return err
	}
	type identity struct{ schema, table, column string }
	identities := []identity{}
	for rows.Next() {
		var one identity
		if err := rows.Scan(&one.schema, &one.table, &one.column); err != nil {
			return err
		}
		identities = append(identities, one)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, one := range identities {
		table := pgx.Identifier{one.schema, one.table}.Sanitize()
		column := pgx.Identifier{one.column}.Sanitize()
		if _, err := target.Exec(ctx, fmt.Sprintf(
			"SELECT setval(pg_get_serial_sequence('%s', '%s'), coalesce(max(%s), 0) + 1, false) FROM %s",
			one.schema+"."+one.table, one.column, column, table)); err != nil {
			return err
		}
	}
	return nil
}

// codes reads one text column.
func codes(ctx context.Context, connection interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, query string, arguments ...any) ([]string, error) {
	rows, err := connection.Query(ctx, query, arguments...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}
