// Package tokens signs members in and out of the API.
package tokens

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/api"
	"app/models"
	"app/modules/community/access"
)

// Login is the sign-in form.
type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

// Rules says what the form must hold.
func (f *Login) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Email, rule.Required), rule.Field(&f.Password, rule.Required))
}

// Store returns a new key for the right e-mail and password. Five wrong tries a minute are allowed.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}
	limit := rate.PerMinute(5)
	key := "token:" + form.Email + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if _, tooMany := errors.AsType[*rate.TooManyAttemptsError](err); tooMany {
			return web.Invalid("email", "Too many tries. Wait a minute.")
		}
		return web.Fail(err)
	}
	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	if user == nil {
		if err := rate.Hit(r, key, limit); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("email", "The e-mail or password is wrong.")
	}
	token, err := access.Issue(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]string{"token": token})
}

// Destroy ends the key the request came with.
func Destroy(r *web.Request) *web.Response {
	return api.Done(access.Revoke(r, r.BearerToken()))
}
