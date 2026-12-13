package admin

import (
	"context"
	"net/http"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const tooLong = "Teks ini terlalu panjang."

// Words is the form of an entry.
type Words struct {
	Arabic  string `json:"arabic"`
	Form    string `json:"form"`
	Malay   string `json:"malay"`
	English string `json:"english"`
	Hidden  bool   `json:"hidden"`
	Note    string `json:"note"`
}

// Rules says what the form must hold.
func (f *Words) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Arabic, rule.Required.Message("Perkataan Arab diperlukan."), rule.Max(500).Message(tooLong)),
		rule.Field(&f.Form, rule.Max(500).Message(tooLong)),
		rule.Field(&f.Malay, rule.Max(1000).Message(tooLong)),
		rule.Field(&f.English, rule.Max(1000).Message(tooLong)),
		rule.Field(&f.Note, rule.Max(500).Message(tooLong)),
	)
}

// words reads the form for someone who may write corrections.
func words(r *web.Request) (actions.Words, *web.Response) {
	if err := auth.Authorize(r, models.EditDictionary()); err != nil {
		return actions.Words{}, web.Fail(err)
	}
	form, err := r.Validate[Words]()
	if err != nil {
		return actions.Words{}, web.Fail(err)
	}
	return actions.Words(form), nil
}

// AddWord starts a word the dictionary does not have yet.
func AddWord(r *web.Request) *web.Response {
	input, failed := words(r)
	if failed != nil {
		return failed
	}
	id, err := actions.AddWord(r, *models.CurrentUser(r), input)
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/admin/entries/" + strconv.FormatInt(id, 10))
}

// SaveDraft writes the correction of an entry.
func SaveDraft(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	input, failed := words(r)
	if failed != nil {
		return failed
	}
	if err := actions.SaveDraft(r, *models.CurrentUser(r), id, input); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

// Review records that the signed-in person checked a draft.
func Review(r *web.Request) *web.Response {
	return step(r, models.ReviewDictionary(), func(ctx context.Context, user models.User, id int64) error {
		return actions.Review(ctx, user, id)
	}, "Draf ditanda sudah disemak.")
}

// Publish puts a correction in front of visitors and apps.
func Publish(r *web.Request) *web.Response {
	return step(r, models.EditDictionary(), actions.Publish, "Pembetulan sudah terbit.")
}

// Discard drops a draft.
func Discard(r *web.Request) *web.Response {
	return step(r, models.EditDictionary(), func(ctx context.Context, _ models.User, id int64) error {
		return actions.Discard(ctx, id)
	}, "Draf dibuang.")
}

// step runs one action on the unpublished revision named in the address, and says so.
func step(r *web.Request, ability auth.Ability[models.User],
	action func(context.Context, models.User, int64) error, done string,
) *web.Response {
	if err := auth.Authorize(r, ability); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if err := action(r, *models.CurrentUser(r), id); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", done)
	return web.Back()
}
