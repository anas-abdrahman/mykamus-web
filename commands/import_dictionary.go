package commands

import (
	"context"

	"go.laravel.com/console"

	"app/modules/dictionary"
)

// SeedFile is the dictionary a new database starts with.
const SeedFile = "resources/data/dictionary.jsonl.gz"

// ImportDictionary fills an empty database with the dictionary.
type ImportDictionary struct{}

// Name is what you type to run the command.
func (ImportDictionary) Name() string { return "dictionary:import" }

// Description is shown by the list command.
func (ImportDictionary) Description() string {
	return "Fill an empty database with the dictionary"
}

// Run imports the seed file, or does nothing when there are words already.
func (ImportDictionary) Run(ctx context.Context, c *console.Console) error {
	added, err := dictionary.Import(ctx, SeedFile)
	if err != nil {
		return err
	}
	if added == 0 {
		c.Info("The dictionary is already there.")
		return nil
	}
	c.Successf("Imported %d words.", added)
	return nil
}
