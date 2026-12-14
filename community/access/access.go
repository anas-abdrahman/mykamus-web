// Package access is accounts, their keys, and the roles they hold.
package access

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/community"
	"app/database/queries"
	"app/models"
	"app/repository"
)

// tokenLife is how long a key works before its owner signs in again.
const tokenLife = 90 * 24 * time.Hour

// Registration is what a new member gives.
type Registration struct {
	Name, Handle, Email, Password string
}

// Register makes a learner account with its profile, and returns a key for it.
func Register(ctx context.Context, form Registration) (string, error) {
	var token string
	err := db.Transaction(ctx, func(ctx context.Context) error {
		user, err := Create(ctx, form)
		if err != nil {
			return err
		}
		token, err = Issue(ctx, user.ID)
		return err
	})
	return token, err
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

// Issue makes a new key. It is returned once; the database keeps only its hash.
func Issue(ctx context.Context, userID int64) (string, error) {
	token := rand.Text() + rand.Text()
	err := repository.Queries(ctx).CreateToken(ctx, queries.CreateTokenParams{
		UserID: userID, TokenHash: digest(token), ExpiresAt: time.Now().Add(tokenLife),
	})
	return token, err
}

// Revoke ends one key.
func Revoke(ctx context.Context, token string) error {
	return repository.Queries(ctx).DeleteToken(ctx, digest(token))
}

// Viewer reads who holds a key. No key is a visitor; a key that does not work asks for a new sign-in.
func Viewer(ctx context.Context, token string) (community.Viewer, error) {
	if token == "" {
		return community.Viewer{}, nil
	}
	q := repository.Queries(ctx)
	id, err := q.TokenUser(ctx, digest(token))
	if errors.Is(err, sql.ErrNoRows) {
		return community.Viewer{}, community.ErrSignIn
	}
	if err != nil {
		return community.Viewer{}, err
	}
	return ViewerOf(ctx, id)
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

// Grantable are the roles that can be added to an account. Admin and teacher also open the admin pages only when
// they are the account's main role, which this does not change.
var Grantable = []string{"teacher", "expert", "editor", "moderator"}

// SetRoles gives the account exactly these extra roles and fields of expertise.
func SetRoles(ctx context.Context, by community.Viewer, handle string, roles, expertise []string) error {
	if err := by.May(community.ManageRoles); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		profile, err := q.GetProfileByHandle(ctx, handle)
		if err != nil {
			return repository.Found(err, "community.profiles")
		}
		for _, role := range Grantable {
			if slices.Contains(roles, role) {
				err = q.GrantRole(ctx, queries.GrantRoleParams{
					UserID: profile.UserID, RoleCode: role, GrantedBy: repository.ID(by.ID),
				})
			} else {
				err = q.RevokeRole(ctx, queries.RevokeRoleParams{UserID: profile.UserID, RoleCode: role})
			}
			if err != nil {
				return err
			}
		}
		if err := q.ClearExpertise(ctx, profile.UserID); err != nil {
			return err
		}
		for _, topic := range expertise {
			if err := q.AddExpertise(ctx, queries.AddExpertiseParams{UserID: profile.UserID, Topic: topic}); err != nil {
				return err
			}
		}
		return community.Audit(ctx, by.ID, "roles.set", "user", profile.UserID,
			map[string]any{"roles": roles, "expertise": expertise})
	})
}

func digest(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}
