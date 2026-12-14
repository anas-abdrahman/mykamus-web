// Package community holds the pages where members suggest corrections and vote on them.
package community

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	rules "app/modules/community"
	"app/modules/community/access"
	"app/modules/community/corrections"
	"app/modules/community/moderation"
	"app/modules/integrations/firebase"
	"app/services"
)

// The address a visitor was on their way to when asked to sign in.
const nextKey = "community.next"

// Pages hides the pages of suggestions and votes while the community is switched off.
func Pages(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).Community {
		return web.Abort(http.StatusNotFound)
	}
	return signedPage(r, next, "en")
}

// ListPages hides a user's word lists while they are switched off. These pages are in Malay.
func ListPages(r *web.Request, next web.Next) *web.Response {
	if !services.From(r).WordLists {
		return web.Abort(http.StatusNotFound)
	}
	return signedPage(r, next, "ms")
}

// AccountPages are signing in and out, the terms and deleting an account: open when either of the above is.
func AccountPages(r *web.Request, next web.Next) *web.Response {
	open := services.From(r)
	switch {
	case open.WordLists:
		return signedPage(r, next, "ms")
	case open.Community:
		return signedPage(r, next, "en")
	}
	return web.Abort(http.StatusNotFound)
}

// signedPage says who is signed in and in which language the page speaks.
func signedPage(r *web.Request, next web.Next, locale string) *web.Response {
	inertia.Share(r, "locale", locale)
	if user := models.CurrentUser(r); user != nil {
		accepted := user.IsStaff()
		if !accepted {
			var err error
			if accepted, err = access.Accepted(r, user.ID); err != nil {
				return web.Fail(err)
			}
		}
		inertia.Share(r, "me", map[string]any{
			"name": user.Name, "staff": user.CanEdit(), "member": !user.IsStaff(), "accepted": accepted,
		})
	}
	inertia.WithoutSSR(r)

	return next(r).WithHeader("Cache-Control", "no-store")
}

// item is one suggestion with the address of its word.
type item struct {
	corrections.Correction
	Slug string `json:"slug"`
}

// home is where a member lands when no other page was asked for.
func home(r *web.Request) string {
	if services.From(r).Community {
		return "/community"
	}
	return "/community/lists"
}

// Index lists the suggestions of one state.
func Index(r *web.Request) *web.Response {
	viewer, err := corrections.ViewerOf(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	tabs := []string{corrections.Approved, corrections.Rejected}
	if viewer.Can(rules.Moderate) {
		tabs = append(tabs, corrections.Reported)
	}
	status := r.URL.Query().Get("status")
	if !slices.Contains(tabs, status) {
		status = corrections.Pending
	}

	page := pageOf(r)
	found, err := corrections.List(r, viewer, status, page)
	if err != nil {
		return web.Fail(err)
	}
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	items := make([]item, len(found))
	for i, correction := range found {
		items[i] = item{Correction: correction}
		if word := words.Find(correction.EntryID); word != nil {
			items[i].Slug = word.Slug
		}
	}
	blocked := []corrections.Blocked{}
	if viewer.SignedIn() {
		if blocked, err = corrections.Blocks(r, viewer.ID); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("community/Index", inertia.Props{
		"items": items, "tab": status, "page": page, "more": len(items) == rules.PageSize,
		"supported": corrections.SupportedAt, "disputed": corrections.DisputedAt, "blocked": blocked,
	})
}

// Terms shows the terms of use.
func Terms(*web.Request) *web.Response {
	return inertia.Render("community/Terms")
}

// AcceptTerms records that the signed-in member agrees.
func AcceptTerms(r *web.Request) *web.Response {
	return member(r, func(viewer rules.Viewer) error { return access.Accept(r, viewer) })
}

// ReportForm says what is wrong with a suggestion.
type ReportForm struct {
	Reason  string `json:"reason"`
	Details string `json:"details"`
}

// Rules says what the form must hold.
func (f *ReportForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Reason, rule.Required.Message("Choose a reason.")),
		rule.Field(&f.Details, rule.Max(500).Message("This text is too long.")),
	)
}

// Report sends a suggestion to staff.
func Report(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[ReportForm]()
	if err != nil {
		return web.Fail(err)
	}
	response := member(r, func(viewer rules.Viewer) error {
		return corrections.Report(r, viewer, id, form.Reason, form.Details)
	})
	return response.With("status", "Thank you. Your report was sent.")
}

// Block hides the author of a suggestion from the signed-in member.
func Block(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return member(r, func(viewer rules.Viewer) error { return corrections.Block(r, viewer, id) })
}

// UnblockForm names who to show again.
type UnblockForm struct {
	Handle string `json:"handle"`
}

// Rules says what the form must hold.
func (f *UnblockForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Handle, rule.Required))
}

// Unblock shows a blocked person's suggestions again.
func Unblock(r *web.Request) *web.Response {
	form, err := r.Validate[UnblockForm]()
	if err != nil {
		return web.Fail(err)
	}
	return member(r, func(viewer rules.Viewer) error { return corrections.Unblock(r, viewer, form.Handle) })
}

// Dismiss and Remove are what staff do with a report.
func Dismiss(r *web.Request) *web.Response { return onSuggestion(r, corrections.Dismiss) }

// Remove hides a suggestion from everyone.
func Remove(r *web.Request) *web.Response { return onSuggestion(r, corrections.Remove) }

// SuspendForm says who to stop and for how long.
type SuspendForm struct {
	Handle string `json:"handle"`
}

// Rules says what the form must hold.
func (f *SuspendForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Handle, rule.Required))
}

const suspensionDays = 30

// Suspend stops a member from writing for a month.
func Suspend(r *web.Request) *web.Response {
	form, err := r.Validate[SuspendForm]()
	if err != nil {
		return web.Fail(err)
	}
	response := member(r, func(viewer rules.Viewer) error {
		return moderation.Suspend(r, viewer, form.Handle, suspensionDays, "Reported in the community")
	})
	return response.With("status", "The account cannot write for 30 days.")
}

func onSuggestion(r *web.Request, act func(context.Context, rules.Viewer, int64) error) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	return member(r, func(viewer rules.Viewer) error { return act(r, viewer, id) })
}

// member runs something as whoever is signed in and goes back to the page it came from.
func member(r *web.Request, act func(rules.Viewer) error) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return askToSignIn(r, home(r))
	}
	viewer, err := corrections.ViewerOf(r, user)
	if err != nil {
		return web.Fail(err)
	}
	if err := act(viewer); err != nil {
		return refuse(err)
	}
	return web.Back()
}

// LoginPage shows the Google sign-in button.
func LoginPage(r *web.Request) *web.Response {
	if models.CurrentUser(r) != nil {
		return web.Redirect(home(r))
	}
	setup := services.From(r).SignIn
	var project any
	if setup.ProjectID != "" && setup.APIKey != "" {
		project = map[string]string{"projectId": setup.ProjectID, "apiKey": setup.APIKey, "authDomain": setup.AuthDomain}
	}
	return inertia.Render("community/Login", inertia.Props{"firebase": project})
}

// SignIn accepts the proof of a Google sign-in and signs the person into our own account.
func SignIn(r *web.Request) *web.Response {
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
		return refuse(err)
	}
	return signIn(r, &user)
}

// DeleteAccount erases the signed-in member's account. Staff accounts are not deleted here.
func DeleteAccount(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return web.Redirect("/community/login")
	}
	if user.IsStaff() {
		return web.Abort(http.StatusForbidden)
	}
	id := user.ID
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if err := access.Delete(r, id, false); err != nil {
		return refuse(err)
	}
	inertia.ClearHistory(r)
	return web.Redirect("/").With("status", "Your account is deleted.")
}

func signIn(r *web.Request, user *models.User) *web.Response {
	next, _ := r.Session().Pull[string](nextKey)
	if err := auth.Login(r, user, false); err != nil {
		return web.Fail(err)
	}
	if next == "" {
		next = home(r)
	}
	return web.Redirect(next)
}

// SignOut ends the session.
func SignOut(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	inertia.ClearHistory(r)
	return web.Redirect(home(r))
}

// askToSignIn sends a visitor to the sign-in page and brings them back afterwards.
func askToSignIn(r *web.Request, back string) *web.Response {
	r.Session().Put(nextKey, back)
	return web.Redirect("/community/login")
}

// SuggestPage is the form to correct one word, filled with how it reads now.
func SuggestPage(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	if models.CurrentUser(r) == nil {
		return askToSignIn(r, "/community/words/"+strconv.FormatInt(id, 10)+"/suggest")
	}
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	word := words.Find(id)
	if word == nil {
		return web.Abort(http.StatusNotFound)
	}
	content, err := corrections.Current(r, id)
	if err != nil {
		return web.Fail(err)
	}
	locked, err := corrections.Locked(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("community/Suggest", inertia.Props{
		"id": id, "slug": word.Slug, "content": content, "locked": locked,
	})
}

// Suggestion is the form of a correction.
type Suggestion struct {
	Arabic   string `json:"arabic"`
	Malay    string `json:"malay"`
	English  string `json:"english"`
	WordType string `json:"word_type"`
	Root     string `json:"root"`
	Plural   string `json:"plural"`
	Note     string `json:"note"`
}

// Rules says what the form must hold.
func (f *Suggestion) Rules() validation.Rules {
	const tooLong = "This text is too long."
	return validation.For(f,
		rule.Field(&f.Arabic, rule.Required.Message("The Arabic word is required."), rule.Max(500).Message(tooLong)),
		rule.Field(&f.Malay, rule.Max(1000).Message(tooLong)),
		rule.Field(&f.English, rule.Max(1000).Message(tooLong)),
		rule.Field(&f.WordType, rule.In("noun", "verb", "particle", "adjective", "phrase").Message("Unknown word type.")),
		rule.Field(&f.Root, rule.Max(50).Message(tooLong)),
		rule.Field(&f.Plural, rule.Max(200).Message(tooLong)),
		rule.Field(&f.Note, rule.Max(500).Message(tooLong)),
	)
}

// Suggest keeps a member's correction for others to vote on.
func Suggest(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	viewer, err := corrections.ViewerOf(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Suggestion]()
	if err != nil {
		return web.Fail(err)
	}
	if err := corrections.Suggest(r, viewer, id, corrections.Change(form)); err != nil {
		return refuse(err)
	}
	return web.Redirect("/community").With("status", "Thank you. An admin will check your suggestion.")
}

// Ballot is one vote.
type Ballot struct {
	Agree bool `json:"agree"`
}

// Rules says what the form must hold.
func (f *Ballot) Rules() validation.Rules { return validation.For(f) }

// Vote records that the member agrees or disagrees with a suggestion.
func Vote(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	viewer, err := corrections.ViewerOf(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Ballot]()
	if err != nil {
		return web.Fail(err)
	}
	if err := corrections.Vote(r, viewer, id, form.Agree); err != nil {
		return refuse(err)
	}
	return web.Back()
}

// Approve, Reject and Undo are for those who may edit the dictionary.
func Approve(r *web.Request) *web.Response { return moderate(r, corrections.Approve) }

// Reject turns a suggestion down.
func Reject(r *web.Request) *web.Response { return moderate(r, corrections.Reject) }

// Undo puts a word back to how it was.
func Undo(r *web.Request) *web.Response { return moderate(r, corrections.Undo) }

func moderate(r *web.Request, act func(context.Context, models.User, int64) error) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	user := models.CurrentUser(r)
	if user == nil {
		return askToSignIn(r, "/community")
	}
	if err := act(r, *user, id); err != nil {
		return refuse(err)
	}
	return web.Back()
}

// LockRequest says whether a word takes suggestions.
type LockRequest struct {
	Locked bool `json:"locked"`
}

// Rules says what the form must hold.
func (f *LockRequest) Rules() validation.Rules { return validation.For(f) }

// Lock stops, or allows again, suggestions for a word.
func Lock(r *web.Request) *web.Response {
	form, err := r.Validate[LockRequest]()
	if err != nil {
		return web.Fail(err)
	}
	return moderate(r, func(ctx context.Context, staff models.User, id int64) error {
		return corrections.Lock(ctx, staff, id, form.Locked)
	})
}

// refuse says why something was not done.
func refuse(err error) *web.Response {
	if invalid, ok := errors.AsType[rules.Invalid](err); ok {
		return web.Invalid(invalid.Field, invalid.Message)
	}
	switch {
	case errors.Is(err, rules.ErrSignIn):
		return web.Redirect("/community/login")
	case errors.Is(err, rules.ErrSuspended), errors.Is(err, rules.ErrForbidden):
		return web.Abort(http.StatusForbidden)
	}
	return web.Fail(err)
}

// GoogleSignIn carries the token Firebase gave after a Google sign-in.
type GoogleSignIn struct {
	IDToken string `json:"id_token"`
}

// Rules says what the form must hold.
func (f *GoogleSignIn) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IDToken, rule.Required, rule.Max(4096)))
}

// pageOf is the page of a list asked for, from 1; a page that is not a small number is the first.
func pageOf(r *web.Request) int {
	page := 0
	for _, digit := range r.URL.Query().Get("page") {
		if digit < '0' || digit > '9' || page > 10_000 {
			return 1
		}
		page = page*10 + int(digit-'0')
	}
	return max(page, 1)
}
