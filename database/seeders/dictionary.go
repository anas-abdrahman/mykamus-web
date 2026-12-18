package seeders

import (
	"context"

	"app/modules/dictionary"
	"app/modules/dictionary/phrases"
	"app/modules/dictionary/senses"
)

// SeedFile is the dictionary a new database starts with, already corrected.
const SeedFile = "database/data/dictionary.jsonl.gz"

// groupingRounds is how many times the phrases and the senses are worked out: the second round reads what the first
// wrote, and a third changes nothing.
const groupingRounds = 2

// Dictionary fills an empty database with the dictionary as the project ships it, then works out which entries are
// phrases and which are senses of one word. A database that has words is left alone.
func Dictionary(ctx context.Context) error {
	added, err := dictionary.Import(ctx, SeedFile)
	if err != nil || added == 0 {
		return err
	}
	for range groupingRounds {
		if _, err := phrases.SaveAll(ctx); err != nil {
			return err
		}
		if _, err := senses.SaveAll(ctx); err != nil {
			return err
		}
	}
	return nil
}
