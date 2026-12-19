package admin

import (
	"errors"
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/modules/dictionary"
	"app/modules/dictionary/editorial"
	"app/modules/dictionary/senses"
	"app/services"
)

// groupsPerPage is how many words the review of repeated meanings shows at once.
const groupsPerPage = 20

// senseKinds are the lists of the review, the most likely to need a merge first.
var senseKinds = []senses.Kind{senses.Overlapping, senses.Mixed, senses.Distinct}

// Senses lists the words the rules grouped from repeated entries and no admin has decided on, by how their meanings
// meet: senses that share words of meaning may be one sense written twice.
func Senses(r *web.Request) *web.Response {
	kind := senses.Kind(r.URL.Query().Get("kind"))
	if !slices.Contains(senseKinds, kind) {
		kind = senseKinds[0]
	}
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	queue, err := senses.Queue(r, words)
	if err != nil {
		return web.Fail(err)
	}
	counts := map[senses.Kind]int{}
	chosen := []senses.ReviewGroup{}
	for _, group := range queue {
		counts[group.Kind]++
		if group.Kind == kind {
			chosen = append(chosen, group)
		}
	}
	lastPage := max(1, (len(chosen)+groupsPerPage-1)/groupsPerPage)
	number, _ := dictionary.Number(r.URL.Query().Get("page"))
	page := int(min(max(number, 1), int64(lastPage)))
	start := min((page-1)*groupsPerPage, len(chosen))

	head.Merge(r, head.Head{Title: "Repeated meanings"})
	return inertia.Render("admin/Senses", inertia.Props{
		"kind": kind, "kinds": senseKinds, "counts": counts, "page": page, "last_page": lastPage,
		"groups": chosen[start:min(start+groupsPerPage, len(chosen))],
	})
}

// KeepSenses records that the senses of a word are rightly apart.
func KeepSenses(r *web.Request) *web.Response {
	return decideSenses(r, func(admin models.User, id int64) (string, error) {
		return "Kept as separate meanings.", senses.Keep(r, admin, id)
	})
}

// SeparateSense takes an entry out of the word it was grouped under.
func SeparateSense(r *web.Request) *web.Response {
	return decideSenses(r, func(admin models.User, id int64) (string, error) {
		return "Taken out of the word: it is another word.", senses.Separate(r, admin, id)
	})
}

// SenseMerge names the sense another is merged into.
type SenseMerge struct {
	Into int64 `json:"into"`
}

// Rules says what the form must hold.
func (f *SenseMerge) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Into, rule.Required))
}

// MergeSense folds one sense into another of the same word and publishes both.
func MergeSense(r *web.Request) *web.Response {
	form, err := r.Validate[SenseMerge]()
	if err != nil {
		return web.Fail(err)
	}
	return decideSenses(r, func(admin models.User, id int64) (string, error) {
		return "Merged and published.", senses.Merge(r, admin, form.Into, id)
	})
}

// decideSenses runs an admin's decision on a word or an entry and says how it went.
func decideSenses(r *web.Request, decide func(models.User, int64) (string, error)) *web.Response {
	if err := auth.Authorize(r, models.EditDictionary()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	done, err := decide(*models.CurrentUser(r), int64(id))
	switch {
	case errors.Is(err, senses.ErrNotInGroup), errors.Is(err, senses.ErrMergeItself), errors.Is(err, editorial.ErrHasDraft):
		inertia.Flash(r, "toast", err.Error())
		return web.Back()
	case err != nil:
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", done)
	return web.Back()
}
