package commands

import (
	"context"
	"fmt"

	"go.laravel.com/console"

	"app/modules/community/access"
)

// CreateAdmin adds an admin. There is no sign-up page.
type CreateAdmin struct{}

// Name is what you type to run the command.
func (CreateAdmin) Name() string { return "admin:create" }

// Description is shown by the list command.
func (CreateAdmin) Description() string { return "Add an admin" }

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
	password, err := c.Secret(ctx, fmt.Sprintf("Password (at least %d characters)", access.LeastAdminPasswordLength),
		console.Required())
	if err != nil {
		return err
	}

	admin, err := access.CreateAdmin(ctx, name, email, password)
	if err != nil {
		return err
	}
	c.Successf("Created admin %s.", admin.Email)
	return nil
}
