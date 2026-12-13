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

	"app/models"
	"app/modules/dictionary/corrections"
)

const tooLong = "Teks ini terlalu panjang."

// Words is the form of an entry.
type Words struct {
	Arabic   string    `json:"arabic"`
	Form     string    `json:"form"`
	Malay    string    `json:"malay"`
	English  string    `json:"english"`
	WordType string    `json:"word_type"`
	Root     string    `json:"root"`
	Plural   string    `json:"plural"`
	Examples []Example `json:"examples"`
	Hidden   bool      `json:"hidden"`
	Note     string    `json:"note"`
}

// Rules says what the form must hold.
func (f *Words) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Arabic, rule.Required.Message("Perkataan Arab diperlukan."), rule.Max(500).Message(tooLong)),
		rule.Field(&f.Form, rule.Max(500).Message(tooLong)),
		rule.Field(&f.Malay, rule.Max(1000).Message(tooLong)),
		rule.Field(&f.English, rule.Max(1000).Message(tooLong)),
		rule.Field(&f.WordType, rule.In("noun", "verb", "particle", "adjective", "phrase").Message("Jenis kata tidak dikenali.")),
		rule.Field(&f.Root, rule.Max(50).Message(tooLong)),
		rule.Field(&f.Plural, rule.Max(200).Message(tooLong)),
		rule.Field(&f.Examples, rule.Max(10).Message("Sepuluh contoh sudah cukup.")),
		rule.Field(&f.Note, rule.Max(500).Message(tooLong)),
	)
}

// Example is one example sentence of the form.
type Example struct {
	Arabic  string `json:"arabic"`
	Malay   string `json:"malay"`
	English string `json:"english"`
}

// Rules says what an example must hold.
func (e *Example) Rules() validation.Rules {
	return validation.For(e,
		rule.Field(&e.Arabic, rule.Max(500).Message(tooLong)),
		rule.Field(&e.Malay, rule.Max(500).Message(tooLong)),
		rule.Field(&e.English, rule.Max(500).Message(tooLong)),
	)
}

// correction reads the form for someone who may write corrections.
func correction(r *web.Request) (corrections.Correction, *web.Response) {
	if err := auth.Authorize(r, models.EditDictionary()); err != nil {
		return corrections.Correction{}, web.Fail(err)
	}
	form, err := r.Validate[Words]()
	if err != nil {
		return corrections.Correction{}, web.Fail(err)
	}

	examples := make([]models.Example, len(form.Examples))
	for i, example := range form.Examples {
		examples[i] = models.Example(example)
	}
	return corrections.Correction{
		Note: form.Note,
		Content: models.Content{
			Arabic: form.Arabic, Form: form.Form, Malay: form.Malay, English: form.English,
			WordType: form.WordType, Root: form.Root, Plural: form.Plural,
			Examples: examples, Hidden: form.Hidden,
		},
	}, nil
}

// AddWord starts a word the dictionary does not have yet.
func AddWord(r *web.Request) *web.Response {
	input, failed := correction(r)
	if failed != nil {
		return failed
	}
	id, err := corrections.AddWord(r, *models.CurrentUser(r), input)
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
	input, failed := correction(r)
	if failed != nil {
		return failed
	}
	if err := corrections.SaveDraft(r, *models.CurrentUser(r), id, input); err != nil {
		return web.Fail(err)
	}
	return web.Back()
}

// Review records that the signed-in person checked a draft.
func Review(r *web.Request) *web.Response {
	return step(r, models.ReviewDictionary(), func(ctx context.Context, user models.User, id int64) error {
		return corrections.Review(ctx, user, id)
	}, "Draf ditanda sudah disemak.")
}

// Publish puts a correction in front of visitors and apps.
func Publish(r *web.Request) *web.Response {
	return step(r, models.EditDictionary(), corrections.Publish, "Pembetulan sudah terbit.")
}

// Discard drops a draft.
func Discard(r *web.Request) *web.Response {
	return step(r, models.EditDictionary(), func(ctx context.Context, _ models.User, id int64) error {
		return corrections.Discard(ctx, id)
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
