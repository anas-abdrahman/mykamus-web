package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"

	"app/database/tables"
)

// Role is the kind of account, one of access.roles. What each may do is in access.role_permissions.
type Role string

const (
	// Admin runs the dictionary; only admins see the admin pages.
	Admin Role = "admin"
	// Moderator looks after the community: reports, hidden content and suspensions. Not the admin pages.
	Moderator Role = "moderator"
	// Learner is everyone else: someone who studies, suggests corrections and makes word lists.
	Learner Role = "learner"
)

// User is an account. Visitors of the dictionary need none.
type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	Role            Role       `json:"role"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	// AnonymisedAt is when the account was deleted by its owner; the row stays, emptied.
	AnonymisedAt *time.Time `json:"-"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// TableName puts staff and learners in the schema of accounts.
func (User) TableName() string {
	return tables.Users
}

// IsStaff reports whether the user may see the admin pages.
func (u User) IsStaff() bool {
	return u.Role == Admin
}

// AuthIdentifier is the id kept in the session.
func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

// AuthPassword is the password hash to check against.
func (u User) AuthPassword() string {
	return u.Password
}

// AuthRememberToken is the "remember me" token.
func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

// CurrentUser is who is signed in, or nil.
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

// ReviewGrammar allows adding the sentences of nahwu, correcting their i'rab and approving it.
func ReviewGrammar() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanEdit())
	}
}

// ReviewDictionary allows confirming that a correction was checked.
func ReviewDictionary() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.CanEdit())
	}
}
