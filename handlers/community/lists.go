package community

import (
	"context"
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	rules "app/modules/community"
	"app/modules/community/corrections"
	"app/modules/community/lists"
	"app/modules/dictionary"
	"app/services"
)

// ListForm names a word list.
type ListForm struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

// Rules says what the form must hold.
func (f *ListForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required.Message("Give the list a name."), rule.Max(100).Message("This name is too long.")),
		rule.Field(&f.Description, rule.Max(500).Message("This text is too long.")),
	)
}

// Lists shows the member's word lists and, to staff, the reported ones.
func Lists(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return askToSignIn(r, "/community/lists")
	}
	viewer, err := corrections.ViewerOf(r, user)
	if err != nil {
		return web.Fail(err)
	}
	mine, err := lists.Mine(r, viewer.ID)
	if err != nil {
		return web.Fail(err)
	}
	reported := []lists.Summary{}
	if viewer.Can(models.PermissionModerate) {
		if reported, err = lists.Reported(r, viewer); err != nil {
			return web.Fail(err)
		}
	}
	return inertia.Render("community/Lists", inertia.Props{"lists": mine, "reported": reported})
}

// CreateList starts a list and opens it.
func CreateList(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return askToSignIn(r, "/community/lists")
	}
	form, err := r.Validate[ListForm]()
	if err != nil {
		return web.Fail(err)
	}
	viewer, err := corrections.ViewerOf(r, user)
	if err != nil {
		return web.Fail(err)
	}
	code, err := lists.Create(r, viewer, form.Title, form.Description)
	if err != nil {
		return refuse(err)
	}
	return web.Redirect("/community/lists/" + code)
}

// EditList is where the owner fills a list.
func EditList(r *web.Request) *web.Response {
	code := r.PathValue("code")
	user := models.CurrentUser(r)
	if user == nil {
		return askToSignIn(r, "/community/lists")
	}
	list, words, failed := read(r, code)
	if failed != nil {
		return failed
	}
	if list.OwnerID != user.ID {
		return web.Abort(http.StatusNotFound)
	}
	return inertia.Render("community/EditList", inertia.Props{
		"list": list, "words": words, "link": config.From(r).App.URL + "/list/" + list.Code, "most": lists.MostWords,
	})
}

// read is a list with its words as they read now. A word no longer in the dictionary is left out.
func read(r *web.Request, code string) (lists.List, []*dictionary.Entry, *web.Response) {
	list, err := lists.Find(r, code)
	if err != nil {
		return list, nil, web.Fail(err)
	}
	current, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return list, nil, web.Fail(err)
	}
	words := make([]*dictionary.Entry, 0, len(list.EntryIDs))
	for _, id := range list.EntryIDs {
		if word := current.Find(id); word != nil {
			words = append(words, word)
		}
	}
	return list, words, nil
}

// RenameList changes a list's name and description.
func RenameList(r *web.Request) *web.Response {
	form, err := r.Validate[ListForm]()
	if err != nil {
		return web.Fail(err)
	}
	return onList(r, func(ctx context.Context, viewer rules.Viewer, code string) error {
		return lists.Rename(ctx, viewer, code, form.Title, form.Description)
	})
}

// ListWord names the word to add.
type ListWord struct {
	EntryID int64 `json:"entry_id"`
}

// Rules says what the form must hold.
func (f *ListWord) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.EntryID, rule.Required))
}

// AddToList puts a word on a list.
func AddToList(r *web.Request) *web.Response {
	form, err := r.Validate[ListWord]()
	if err != nil {
		return web.Fail(err)
	}
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	if words.Find(form.EntryID) == nil {
		return web.Abort(http.StatusNotFound)
	}
	return onList(r, func(ctx context.Context, viewer rules.Viewer, code string) error {
		return lists.Add(ctx, viewer, code, form.EntryID)
	})
}

// DropFromList takes a word off a list.
func DropFromList(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return onList(r, func(ctx context.Context, viewer rules.Viewer, code string) error {
		return lists.Drop(ctx, viewer, code, id)
	})
}

// DeleteList removes a list.
func DeleteList(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return askToSignIn(r, "/community/lists")
	}
	viewer, err := corrections.ViewerOf(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if err := lists.Delete(r, viewer, r.PathValue("code")); err != nil {
		return refuse(err)
	}
	return web.Redirect("/community/lists").With("status", "The list is deleted.")
}

// KeepList and RemoveList are what staff do with a reported list.
func KeepList(r *web.Request) *web.Response { return onList(r, lists.Keep) }

// RemoveList hides a list from everyone but its owner.
func RemoveList(r *web.Request) *web.Response { return onList(r, lists.Remove) }

func onList(r *web.Request, act func(context.Context, rules.Viewer, string) error) *web.Response {
	return member(r, func(viewer rules.Viewer) error { return act(r, viewer, r.PathValue("code")) })
}

// SharedList is what a class sees from the link: no account and no cookies.
func SharedList(r *web.Request) *web.Response {
	if !services.From(r).WordLists {
		return web.Abort(http.StatusNotFound)
	}
	list, words, failed := read(r, r.PathValue("code"))
	if failed != nil {
		return failed
	}
	if list.Hidden {
		return web.Abort(http.StatusNotFound)
	}
	return inertia.Render("List", inertia.Props{"list": list, "words": words, "locale": "ms"}).WithHeader("Cache-Control", "no-store")
}

// ListReport says what is wrong with a shared list.
type ListReport struct {
	Reason string `json:"reason"`
}

// Rules says what the form must hold.
func (f *ListReport) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Reason, rule.Required.Message("Choose a reason.")))
}

// ReportList sends a shared list to staff.
func ReportList(r *web.Request) *web.Response {
	if !services.From(r).WordLists {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[ListReport]()
	if err != nil {
		return web.Fail(err)
	}
	if err := lists.Report(r, r.PathValue("code"), models.ReportReason(form.Reason)); err != nil {
		return refuse(err)
	}
	return web.JSON(map[string]string{"message": "Thank you. An admin will check this list."}).
		WithStatus(http.StatusCreated)
}
