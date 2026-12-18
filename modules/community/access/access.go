// Package access is accounts and the roles they hold.
package access

import (
	"context"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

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
		if exists, err := model.Query[models.User]().WhereEq("email", email).Exists(ctx); err != nil {
			return err
		} else if exists {
			return community.Invalid{Field: "email", Message: "This e-mail already has an account."}
		}
		if taken, err := handleTaken(ctx, form.Handle); err != nil {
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
		return db.Table("community.profiles").Insert(ctx, db.Values{
			"user_id": user.ID, "handle": form.Handle, "display_name": form.Name,
		})
	})
	return user, err
}

// ViewerOf gathers what an account may do: the permissions of its role, unless it is suspended.
func ViewerOf(ctx context.Context, userID int64) (community.Viewer, error) {
	role := db.Table("identity.users").Select("role").WhereEq("id", userID)
	permissions, err := db.Table("access.role_permissions").WhereIn("role_code", role).OrderBy("permission_code").
		Pluck[string](ctx, "permission_code")
	if err != nil {
		return community.Viewer{}, err
	}
	suspended, err := db.Table("moderation.suspensions").WhereEq("user_id", userID).WhereFuture("until").Exists(ctx)
	if err != nil {
		return community.Viewer{}, err
	}
	return community.Viewer{ID: userID, Permissions: permissions, Suspended: suspended}, nil
}

// handleTaken reports whether a profile has the handle already.
func handleTaken(ctx context.Context, handle string) (bool, error) {
	return db.Table("community.profiles").WhereEq("handle", handle).Exists(ctx)
}
