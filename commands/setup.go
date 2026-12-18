package commands

import (
	"context"
	"io"

	"go.laravel.com/console"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/migrations"
	"app/database/seeders"
	"app/models"
	"app/services"
)

// Setup builds a working database from a clone of the project, in the order the steps depend on each other:
//
//  1. migrate: the schema;
//  2. an admin, who publishes the corrections: the local admin when SEED_ADMIN_PASSWORD is set, otherwise asked for;
//  3. dictionary:import: the shipped dictionary;
//  4. dictionary:correct: the checked corrections in resources/data/corrections;
//  5. dictionary:phrases --write and dictionary:senses --write, twice: each reads what the other wrote.
//
// Every step leaves alone what is done already, so running it again does nothing more. It gives the dictionary as
// the project ships it; production's own corrections and accounts are copied with db:carry instead.
type Setup struct{}

// Name is what you type to run the command.
func (Setup) Name() string { return "setup" }

// Description is shown by the list command.
func (Setup) Description() string {
	return "Build the database from the project: migrate, admin, dictionary, corrections, phrases and senses"
}

// groupingRounds is how many times the phrases and the senses are worked out: the second round reads what the first
// wrote, and a third changes nothing.
const groupingRounds = 2

// Run takes each step in turn and stops at the first that fails.
func (Setup) Run(ctx context.Context, terminal *console.Console) error {
	terminal.Step("Migrating")
	ran, err := db.Migrator{
		DB:         db.From(ctx),
		Migrations: migrations.All,
		Starting:   func(name string) { terminal.Info("  " + name) },
	}.Migrate(ctx)
	if err != nil {
		return err
	}
	terminal.Infof("  %d migrations ran.", ran)

	terminal.Step("Admin")
	if err := ensureAdmin(ctx, terminal); err != nil {
		return err
	}

	terminal.Step("Dictionary")
	if err := (ImportDictionary{}).Run(ctx, terminal); err != nil {
		return err
	}

	terminal.Step("Corrections")
	if err := (CorrectDictionary{}).Run(ctx, terminal); err != nil {
		return err
	}

	// The phrases and the senses report at length; here only their totals are shown, at the end.
	quiet := console.New(nil, io.Discard, io.Discard)
	for round := 1; round <= groupingRounds; round++ {
		terminal.Stepf("Phrases and senses, round %d of %d", round, groupingRounds)
		if err := (&MeasurePhrases{write: true}).Run(ctx, quiet); err != nil {
			return err
		}
		if err := (&GroupSenses{write: true}).Run(ctx, quiet); err != nil {
			return err
		}
	}

	return reportSetup(ctx, terminal)
}

// ensureAdmin adds an admin when there is none.
func ensureAdmin(ctx context.Context, terminal *console.Console) error {
	exists, err := model.Query[models.User]().WhereEq("role", string(models.Admin)).Exists(ctx)
	if err != nil {
		return err
	}
	if exists {
		terminal.Info("  There is an admin already.")
		return nil
	}
	if services.From(ctx).SeedPassword != "" {
		terminal.Info("  Adding the local admin, with SEED_ADMIN_PASSWORD.")
		return seeders.LocalStaff(ctx)
	}
	return (CreateAdmin{}).Run(ctx, terminal)
}

// setupTotals is what the database holds once it is built.
type setupTotals struct {
	Entries int
	Phrases int
	Words   int
	Senses  int
	Hidden  int
}

// reportSetup says what the database holds.
func reportSetup(ctx context.Context, terminal *console.Console) error {
	totals, err := db.SelectOne[setupTotals](ctx, `SELECT
	(SELECT count(*) FROM lexicon.entries WHERE NOT hidden) AS entries,
	(SELECT count(*) FROM lexicon.entries WHERE NOT hidden AND entry_kind = 'phrase') AS phrases,
	(SELECT count(DISTINCT main_entry_id) FROM lexicon.entries WHERE main_entry_id IS NOT NULL) AS words,
	(SELECT count(*) FROM lexicon.entries WHERE main_entry_id IS NOT NULL) AS senses,
	(SELECT count(*) FROM lexicon.entries WHERE hidden) AS hidden`)
	if err != nil {
		return err
	}
	terminal.Successf("Ready: %d entries shown (%d phrases); %d words written as several entries, in %d senses; "+
		"%d entries hidden.", totals.Entries, totals.Phrases, totals.Words, totals.Senses, totals.Hidden)
	return nil
}
