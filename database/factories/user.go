// Package factories makes models for the tests.
package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User is a learner's account with a verified e-mail address. A test that needs staff sets the role.
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Name:            fake.Name(),
		Email:           fake.Unique().Email(),
		EmailVerifiedAt: new(fake.Now()),
		Password:        fake.Password(),
		Role:            models.Learner,
	}
})
