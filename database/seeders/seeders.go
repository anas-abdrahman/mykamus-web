// Package seeders fills a development database.
package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
	"app/services"
)

// All lists the seeders.
var All = []laravel.Seeder{
	{Name: "database", Run: LocalStaff, WithoutEvents: true},
}

// LocalStaff adds an admin to try the admin pages with. Their password comes from SEED_ADMIN_PASSWORD;
// without it nothing is added, so no server ever gets an account with a known password. Real staff are added with
// the admin:create command.
func LocalStaff(ctx context.Context) error {
	password := services.From(ctx).SeedPassword
	if password == "" {
		return nil
	}
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}

	for _, user := range []models.User{
		{Name: "Admin Ujian", Email: "admin@mykamus.test", Role: models.Admin},
	} {
		exists, err := model.Query[models.User]().WhereEq("email", user.Email).Exists(ctx)
		if err != nil {
			return err
		}
		if exists {
			continue
		}
		user.Password = hashed
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
	}
	return nil
}
