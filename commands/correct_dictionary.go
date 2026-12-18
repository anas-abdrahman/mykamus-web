package commands

import (
	"context"

	"go.laravel.com/console"

	"app/modules/dictionary/editorial"
)

// CorrectDictionary publishes the checked corrections, for a round added after the database was seeded. Running it
// again does nothing more.
type CorrectDictionary struct{}

// Name is what you type to run the command.
func (CorrectDictionary) Name() string { return "dictionary:correct" }

// Description is shown by the list command.
func (CorrectDictionary) Description() string {
	return "Publish the checked corrections and merge repeated entries"
}

// Run applies the files of editorial.CheckedFolder.
func (CorrectDictionary) Run(ctx context.Context, c *console.Console) error {
	done, err := editorial.ApplyChecked(ctx)
	if err != nil {
		return err
	}
	c.Successf("Corrected %d entries; %d had changed and were left alone.", done.Corrected, done.Skipped)
	c.Successf("Hid %d repeated entries.", done.Hidden)
	c.Successf("Left %d drafts waiting for a person.", done.Waiting)
	return nil
}
