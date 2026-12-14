// Package accounts is for a member's own account.
package accounts

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/models"
	"app/modules/community/access"
	"app/modules/integrations/firebase"
	"app/services"
)

// Registration is the sign-up form.
type Registration struct {
	Name     string `json:"name"`
	Handle   string `json:"handle" transform:"lowercase"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

// Rules says what the form must hold.
func (f *Registration) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(80)),
		rule.Field(&f.Handle, rule.Required, rule.Regex(`^[a-z0-9_]{3,30}$`)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255)),
		rule.Field(&f.Password, rule.Required, rule.Min(10), rule.Max(72)),
	)
}

// Store makes an account and returns its first key.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Registration]()
	if err != nil {
		return web.Fail(err)
	}
	token, err := access.Register(r, access.Registration(form))
	if err != nil {
		return api.Refuse(err)
	}
	return web.Created(map[string]string{"token": token})
}

// GoogleSignIn carries the token Firebase gave after a Google sign-in.
type GoogleSignIn struct {
	IDToken string `json:"id_token"`
}

// Rules says what the form must hold.
func (f *GoogleSignIn) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IDToken, rule.Required, rule.Max(4096)))
}

// Google signs an app in with a Google sign-in and returns a key for our account.
func Google(r *web.Request) *web.Response {
	form, err := r.Validate[GoogleSignIn]()
	if err != nil {
		return web.Fail(err)
	}
	person, err := services.From(r).SignIn.Verifier.Verify(r, form.IDToken)
	if errors.Is(err, firebase.ErrToken) {
		return web.Invalid("id_token", "Google sign-in did not work. Please try again.")
	}
	if err != nil {
		return web.Fail(err)
	}
	user, err := access.SignInWithGoogle(r, person)
	if err != nil {
		return api.Refuse(err)
	}
	token, err := access.Issue(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]string{"token": token})
}

// Deletion confirms that the owner means to delete the account.
type Deletion struct {
	Password string `json:"password"`
	// EraseContent also blanks what the member published; without it public answers stay, unsigned.
	EraseContent bool `json:"erase_content"`
}

// Rules says what the form must hold.
func (f *Deletion) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required))
}

// Destroy deletes the signed-in account.
func Destroy(r *web.Request) *web.Response {
	user := auth.User[models.User](r)
	form, err := r.Validate[Deletion]()
	if err != nil {
		return web.Fail(err)
	}
	right, err := access.CheckPassword(r, user.ID, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if !right {
		return web.Invalid("password", "The password is wrong.")
	}
	return api.Done(access.Delete(r, user.ID, form.EraseContent))
}
