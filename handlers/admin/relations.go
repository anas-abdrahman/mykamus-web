package admin

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/modules/community"
	"app/modules/dictionary"
	"app/modules/dictionary/relations"
)

// relation is one verified relation of the entry being looked at.
type relation struct {
	ID       int64          `json:"id"`
	Relation relations.Role `json:"relation"`
	EntryID  int64          `json:"entry_id"`
	Arabic   string         `json:"arabic"`
	Malay    string         `json:"malay"`
}

func relationsOf(ctx context.Context, words *dictionary.Dictionary, id int64) ([]relation, error) {
	links, err := relations.Of(ctx, id)
	if err != nil {
		return nil, err
	}
	list := make([]relation, len(links))
	for i, link := range links {
		list[i] = relation{ID: link.ID, Relation: link.Relation, EntryID: link.EntryID}
		if word := words.Find(link.EntryID); word != nil {
			list[i].Arabic, list[i].Malay = word.Title(), word.Malay
		}
	}
	return list, nil
}

// Relation is the form that relates the entry to another.
type Relation struct {
	Type string `json:"type"`
	To   int64  `json:"to"`
}

// Rules says what the form must hold.
func (f *Relation) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required.Message("Choose a kind of relation.")),
		rule.Field(&f.To, rule.Required.Message("Choose a word.")),
	)
}

// AddRelation records that this entry is the chosen relation of another.
func AddRelation(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[Relation]()
	if err != nil {
		return web.Fail(err)
	}
	return related(r, relations.Add(r, *models.CurrentUser(r), id, form.To, models.RelationType(form.Type)), "Relation saved.")
}

// RemoveRelation forgets one relation.
func RemoveRelation(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return related(r, relations.Remove(r, *models.CurrentUser(r), id), "Relation removed.")
}

func related(r *web.Request, err error, done string) *web.Response {
	if invalid, ok := errors.AsType[community.Invalid](err); ok {
		return web.Invalid(invalid.Field, invalid.Message)
	}
	if errors.Is(err, community.ErrForbidden) {
		return web.Abort(http.StatusForbidden)
	}
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "toast", done)
	return web.Back()
}
