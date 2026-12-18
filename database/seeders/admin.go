package seeders

import (
	"context"
	"strings"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// Admin adds the first admin from SEED_ADMIN_NAME, SEED_ADMIN_EMAIL and SEED_ADMIN_PASSWORD. It adds nobody when
// there is an admin already or no password is given, so no server gets an account with a known password.
func Admin(ctx context.Context) error {
	exists, err := model.Query[models.User]().WhereEq("role", string(models.Admin)).Exists(ctx)
	if err != nil || exists {
		return err
	}
	seed := services.From(ctx).SeedAdmin
	if seed.Password == "" {
		return nil
	}

	hashed, err := hash.Make(ctx, seed.Password)
	if err != nil {
		return err
	}
	return model.Create(ctx, &models.User{
		Name:     seed.Name,
		Email:    strings.ToLower(strings.TrimSpace(seed.Email)),
		Role:     models.Admin,
		Password: hashed,
	})
}
