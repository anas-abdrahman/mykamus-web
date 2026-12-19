package access

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// LeastAdminPasswordLength is the shortest password an admin may have: admins publish the dictionary.
const LeastAdminPasswordLength = 10

var (
	// ErrPasswordTooShort is returned for an admin password under LeastAdminPasswordLength characters.
	ErrPasswordTooShort = fmt.Errorf("the password must have at least %d characters", LeastAdminPasswordLength)
	// ErrEmailTaken is returned when an account already has the e-mail address.
	ErrEmailTaken = errors.New("an account already has this e-mail address")
)

// normalizeEmail is an e-mail address as accounts keep it: without surrounding spaces, in lower case.
func normalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

// CreateAdmin adds an admin, who signs in with this password on the admin pages. There is no sign-up page: the
// admin:create command and the first deployment's seeder call this.
func CreateAdmin(ctx context.Context, name, email, password string) (models.User, error) {
	if utf8.RuneCountInString(password) < LeastAdminPasswordLength {
		return models.User{}, ErrPasswordTooShort
	}
	email = normalizeEmail(email)
	taken, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx)
	if err != nil {
		return models.User{}, err
	}
	if taken {
		return models.User{}, ErrEmailTaken
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return models.User{}, err
	}
	admin := models.User{Name: strings.TrimSpace(name), Email: email, Role: models.Admin, Password: hashed}
	return admin, model.Create(ctx, &admin)
}
