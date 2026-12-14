package api

import (
	"errors"
	"net/http"

	"github.com/google/uuid"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
	"app/modules/community"
	"app/modules/community/access"
	"app/services"
)

// CommunityOpen hides the community routes while the community is switched off.
func CommunityOpen(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).Community {
		return web.Abort(http.StatusNotFound)
	}
	return next(r).WithHeader("Cache-Control", "no-store")
}

// TokenGuard finds the account of a request's bearer token.
func TokenGuard(r *web.Request) (*models.User, error) {
	viewer, err := access.Viewer(r, r.BearerToken())
	if errors.Is(err, community.ErrSignIn) || err == nil && !viewer.SignedIn() {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	user, err := model.Query[models.User]().WhereEq("id", viewer.ID).First(r)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// Viewer is who is asking: whoever holds the request's token, else a visitor. It works on open routes too, which
// have no guard.
func Viewer(r *web.Request) (community.Viewer, error) {
	return access.Viewer(r, r.BearerToken())
}

// Answer turns what a community action returned into a response.
func Answer(value any, err error) *web.Response {
	if err != nil {
		return Refuse(err)
	}
	return web.JSON(value)
}

// Done is the response to a change that returns nothing.
func Done(err error) *web.Response {
	if err != nil {
		return Refuse(err)
	}
	return web.NoContent()
}

// Made is the response to something newly written.
func Made(id uuid.UUID, err error) *web.Response {
	if err != nil {
		return Refuse(err)
	}
	return web.Created(map[string]any{"id": id})
}

// Refuse says why a community action was not done.
func Refuse(err error) *web.Response {
	if invalid, ok := errors.AsType[community.Invalid](err); ok {
		return web.Invalid(invalid.Field, invalid.Message)
	}
	switch {
	case errors.Is(err, community.ErrSignIn):
		return failure(http.StatusUnauthorized, "Sign in first.")
	case errors.Is(err, community.ErrSuspended):
		return failure(http.StatusForbidden, "This account is suspended.")
	case errors.Is(err, community.ErrForbidden):
		return failure(http.StatusForbidden, "This is not allowed for your account.")
	}
	return web.Fail(err)
}

// ID reads the {id} of a path as the public id of a text; anything else is not found.
func ID(r *web.Request) (uuid.UUID, *web.Response) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		return id, web.Abort(http.StatusNotFound)
	}
	return id, nil
}

// Act runs a change on the text named in the path, as the viewer.
func Act(r *web.Request, do func(community.Viewer, uuid.UUID) error) *web.Response {
	id, missing := ID(r)
	if missing != nil {
		return missing
	}
	viewer, err := Viewer(r)
	if err != nil {
		return Refuse(err)
	}
	return Done(do(viewer, id))
}

// Page is which page of a list was asked for.
func Page(r *web.Request) int {
	page := 0
	for _, digit := range r.URL.Query().Get("page") {
		if digit < '0' || digit > '9' || page > 10_000 {
			return 1
		}
		page = page*10 + int(digit-'0')
	}
	return max(page, 1)
}
