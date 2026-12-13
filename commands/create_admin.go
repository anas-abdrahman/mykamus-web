package commands

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

const leastPasswordLength = 10

// CreateAdmin adds a member of staff. There is no sign-up page.
type CreateAdmin struct{}

// Name is what you type to run the command.
func (CreateAdmin) Name() string { return "admin:create" }

// Description is shown by the list command.
func (CreateAdmin) Description() string { return "Add an admin or a teacher" }

// Run asks for the person's details.
func (CreateAdmin) Run(ctx context.Context, c *console.Console) error {
	name, err := c.Ask(ctx, "Name", console.Required())
	if err != nil {
		return err
	}
	email, err := c.Ask(ctx, "E-mail", console.Required())
	if err != nil {
		return err
	}
	role, err := c.Choice(ctx, "Role", []string{string(models.Admin), string(models.Teacher)})
	if err != nil {
		return err
	}
	password, err := c.Secret(ctx, fmt.Sprintf("Password (at least %d characters)", leastPasswordLength), console.Required())
	if err != nil {
		return err
	}
	if len([]rune(password)) < leastPasswordLength {
		return errors.New("the password is too short")
	}

	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	user := models.User{
		Name:     name,
		Email:    strings.ToLower(strings.TrimSpace(email)),
		Role:     models.Role(role),
		Password: hashed,
	}
	if err := model.Create(ctx, &user); err != nil {
		return err
	}
	c.Successf("Created %s %s.", role, user.Email)
	return nil
}
