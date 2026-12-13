package commands

import (
	"context"

	"go.laravel.com/console"

	"app/dictionary"
)

// ImportDictionary fills an empty database with the dictionary the Android app ships with.
type ImportDictionary struct{}

// Name is what you type to run the command.
func (ImportDictionary) Name() string { return "dictionary:import" }

// Description is shown by the list command.
func (ImportDictionary) Description() string {
	return "Import the shipped dictionary into an empty database"
}

// Run imports resources/data/kamus.db, or does nothing when there are words already.
func (ImportDictionary) Run(ctx context.Context, c *console.Console) error {
	added, err := dictionary.Import(ctx, "resources/data/kamus.db")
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
