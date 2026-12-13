// Package auth is who the staff are and what they may do.
package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"mykamus/internal/store"
)

const (
	// Admin adds, changes and publishes words.
	Admin = "admin"
	// Teacher checks what an admin wrote.
	Teacher = "teacher"

	// ShortestPassword is the fewest characters a staff password may have.
	ShortestPassword = 10
)

// CanEdit reports whether the person may add, change and publish.
func CanEdit(user store.User) bool { return user.Role == Admin }

// CanReview reports whether the person may mark a draft as checked.
func CanReview(user store.User) bool { return user.Role == Admin || user.Role == Teacher }

// ErrWrongPassword means the address or the password is not right. It does not say which.
var ErrWrongPassword = errors.New("wrong email address or password")

// Service manages the staff accounts.
type Service struct{ Queries *store.Queries }

// Create adds a member of staff.
func (s Service) Create(ctx context.Context, name, email, password, role string) (store.User, error) {
	name, email = strings.TrimSpace(name), NormalizeEmail(email)
	switch {
	case name == "":
		return store.User{}, errors.New("a name is required")
	case !strings.Contains(email, "@"):
		return store.User{}, errors.New("a valid email address is required")
	case len(password) < ShortestPassword:
		return store.User{}, fmt.Errorf("use at least %d characters for the password", ShortestPassword)
	}

	// bcrypt rejects passwords over 72 bytes.
	hash, err := bcrypt.GenerateFromPassword([]byte(password), cost)
	if err != nil {
		return store.User{}, fmt.Errorf("hash the password: %w", err)
	}
	return s.Queries.CreateUser(ctx, store.CreateUserParams{Name: name, Email: email, PasswordHash: string(hash), Role: role})
}

// ByID returns the person, or false when there is no such account.
func (s Service) ByID(ctx context.Context, id int64) (store.User, bool, error) {
	user, err := s.Queries.UserByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.User{}, false, nil
	}
	return user, err == nil, err
}

// Login returns the person when the password is right, and ErrWrongPassword when it is not.
func (s Service) Login(ctx context.Context, email, password string) (store.User, error) {
	user, err := s.Queries.UserByEmail(ctx, NormalizeEmail(email))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		// Check a hash anyway, so an unknown address takes as long as a wrong password.
		if bcrypt.CompareHashAndPassword(spareHash(), []byte(password)) == nil {
			return store.User{}, errors.New("the spare hash matched")
		}
		return store.User{}, ErrWrongPassword
	case err != nil:
		return store.User{}, fmt.Errorf("find the account: %w", err)
	case bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil:
		return store.User{}, ErrWrongPassword
	}
	return user, nil
}

// NormalizeEmail is how addresses are stored and compared.
func NormalizeEmail(email string) string { return strings.ToLower(strings.TrimSpace(email)) }

const cost = bcrypt.DefaultCost + 2

var spareHash = sync.OnceValue(func() []byte {
	hash, err := bcrypt.GenerateFromPassword([]byte("no such person"), cost)
	if err != nil {
		panic(err) // only an impossible cost or length can fail
	}
	return hash
})
