package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

// Role is what a member of staff may do.
type Role string

// Admins change the dictionary. Teachers check the corrections admins write.
const (
	Admin   Role = "admin"
	Teacher Role = "teacher"
)

// User is a member of staff. Visitors of the dictionary have no account.
type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Role            Role       `json:"role"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

func (u User) AuthPassword() string {
	return u.Password
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// CanEdit reports whether the user may write, publish and discard corrections.
func (u User) CanEdit() bool {
	return u.Role == Admin
}

// EditDictionary allows writing, publishing, discarding and exporting corrections.
func EditDictionary() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanEdit())
	}
}

// ReviewDictionary allows confirming that a correction was checked.
func ReviewDictionary() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == Admin || user.Role == Teacher)
	}
}
