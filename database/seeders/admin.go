package seeders

import (
	"context"
	"fmt"

	"go.laravel.com/model"

	"app/models"
	"app/modules/community/access"
	"app/services"
)

// roleColumn is the column of an account that holds its models.Role.
const roleColumn = "role"

// Admin adds the first admin from SEED_ADMIN_NAME, SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD. It adds nobody when
// there is an admin already or no password is given, so no server gets an account with a known password. A password
// too short for an admin stops the seeding, so a deployment never starts with a weak admin.
func Admin(ctx context.Context) error {
	exists, err := adminExists(ctx)
	if err != nil || exists {
		return err
	}
	seed := services.From(ctx).SeedAdmin
	if seed.Password == "" {
		return nil
	}

	if _, err := access.CreateAdmin(ctx, seed.Name, seed.Email, seed.Password); err != nil {
		return fmt.Errorf("SEED_ADMIN_PASSWORD and SEED_ADMIN_EMAIL: %w", err)
	}
	return nil
}

// adminExists tells whether any account is an admin.
func adminExists(ctx context.Context) (bool, error) {
	return model.Query[models.User]().WhereEq(roleColumn, string(models.Admin)).Exists(ctx)
}
