// Package accounts is for a member's own account.
package accounts

import (
	"go.laravel.com/auth"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/community/access"
	"app/handlers/api"
	"app/models"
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
