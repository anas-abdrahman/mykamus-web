package seeders

import (
	"context"
	"errors"

	"go.laravel.com/model"

	"app/models"
	"app/modules/dictionary"
	"app/modules/dictionary/editorial"
	"app/modules/dictionary/phrases"
	"app/modules/dictionary/senses"
)

// SeedFile is the dictionary a new database starts with.
const SeedFile = "resources/data/dictionary.jsonl.gz"

// groupingRounds is how many times the phrases and the senses are worked out: the second round reads what the first
// wrote, and a third changes nothing.
const groupingRounds = 2

// Dictionary fills an empty database with the dictionary as the project ships it, in the order the steps depend on
// each other: the words, the checked corrections (published by the first admin), then the phrases and the senses.
// A database that has words is left alone.
func Dictionary(ctx context.Context) error {
	hasAdmin, err := model.Query[models.User]().WhereEq("role", string(models.Admin)).Exists(ctx)
	if err != nil {
		return err
	}
	added, err := dictionary.Import(ctx, SeedFile)
	if err != nil || added == 0 {
		return err
	}
	if !hasAdmin {
		return errors.New("the corrections are published by an admin: set SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD")
	}

	if _, err := editorial.ApplyChecked(ctx); err != nil {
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
