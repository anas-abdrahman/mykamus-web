// Package admin holds the pages where the dictionary is corrected. Only these use sessions and cookies.
package admin

import (
	"errors"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

// Login is the sign-in form.
type Login struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

// Rules says what the form must hold.
func (f *Login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required.Message("The e-mail address is needed.")),
		rule.Field(&f.Password, rule.Required.Message("The password is needed.")),
	)
}

// LoginPage shows the sign-in form.
func LoginPage(*web.Request) *web.Response {
	return inertia.Render("admin/Login")
}

// SignIn checks the e-mail and password. Five wrong tries a minute are allowed.
func SignIn(r *web.Request) *web.Response {
	form, err := r.Validate[Login]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + form.Email + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if _, tooMany := errors.AsType[*rate.TooManyAttemptsError](err); tooMany {
			return web.Invalid("email", "Too many tries. Please try again shortly.")
		}
		return web.Fail(err)
	}

	user, err := auth.Validate[models.User](r, form.Email, form.Password)
	if err != nil {
		return web.Fail(err)
	}
	// Only admins sign in here. Anyone else is told the same as for a wrong password.
	if user == nil || !user.IsStaff() {
		if err := rate.Hit(r, key, limit); err != nil {
			return web.Fail(err)
		}
		return web.Invalid("email", "Wrong e-mail address or password.")
	}
	if err := rate.Clear(r, key); err != nil {
		return web.Fail(err)
	}

	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin")
}

// SignOut ends the session.
func SignOut(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.Redirect("/admin/login")
}
