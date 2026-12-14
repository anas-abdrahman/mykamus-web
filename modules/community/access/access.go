// Package access is accounts and the roles they hold.
package access

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/queries"
	"app/database/repository"
	"app/models"
	"app/modules/community"
)

// Registration is what a new member gives.
type Registration struct {
	Name, Handle, Email, Password string
}

// Create makes a learner account with its profile.
func Create(ctx context.Context, form Registration) (models.User, error) {
	email := strings.ToLower(strings.TrimSpace(form.Email))
	var user models.User
	err := db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		if exists, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx); err != nil {
			return err
		} else if exists {
			return community.Invalid{Field: "email", Message: "This e-mail already has an account."}
		}
		if taken, err := q.HandleTaken(ctx, form.Handle); err != nil {
			return err
		} else if taken {
			return community.Invalid{Field: "handle", Message: "This handle is taken."}
		}

		hashed, err := hash.Make(ctx, form.Password)
		if err != nil {
			return err
		}
		user = models.User{Name: form.Name, Email: email, Role: models.Learner, Password: hashed}
		if err := model.Create(ctx, &user); err != nil {
			return err
		}
		return q.CreateProfile(ctx, queries.CreateProfileParams{
			UserID: user.ID, Handle: form.Handle, DisplayName: form.Name,
		})
	})
	return user, err
}

// ViewerOf gathers what an account may do.
func ViewerOf(ctx context.Context, userID int64) (community.Viewer, error) {
	q := repository.Queries(ctx)
	permissions, err := q.UserPermissions(ctx, userID)
	if err != nil {
		return community.Viewer{}, err
	}
	suspended, err := q.IsSuspended(ctx, userID)
	if err != nil {
		return community.Viewer{}, err
	}
	return community.Viewer{ID: userID, Permissions: permissions, Suspended: suspended}, nil
}

// Grantable are the groups of permissions that can be added to an account. They are not kinds of account and none of
// them opens the admin pages.
var Grantable = []string{"expert", "editor", "moderator"}
