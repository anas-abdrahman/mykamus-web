// The pages where the dictionary is corrected. Only these use sessions and cookies.

package web

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"mykamus/internal/auth"
	"mykamus/internal/corrections"
	"mykamus/internal/dictionary"
	"mykamus/internal/head"
	"mykamus/internal/inertia"
	"mykamus/internal/store"
)

const (
	adminResults = 40

	sessionUser   = "user_id"
	sessionErrors = "errors"
)

// staffHandler is a handler for someone who is signed in.
type staffHandler func(w http.ResponseWriter, r *http.Request, user store.User)

func (s *Server) adminRoutes(router chi.Router) {
	// Refuses form posts that another website makes a visitor's browser send.
	protection := http.NewCrossOriginProtection()
	router.Use(protection.Handler, s.sessions.LoadAndSave, noStore)

	router.Get("/login", s.loginPage)
	router.Post("/login", s.login)
	router.Post("/logout", s.staff(nil, s.logout))

	router.Get("/", s.staff(nil, s.adminEntries))
	router.Get("/new", s.staff(auth.CanEdit, s.adminNewEntry))
	router.Get("/entries/{id}", s.staff(nil, s.adminEntry))
	router.Post("/entries", s.staff(auth.CanEdit, s.adminAddWord))
	router.Post("/entries/{id}/revision", s.staff(auth.CanEdit, s.adminSaveDraft))
	router.Post("/revisions/{id}/review", s.staff(auth.CanReview, s.adminRevision(s.review)))
	router.Post("/revisions/{id}/publish", s.staff(auth.CanEdit, s.adminRevision(s.publish)))
	router.Post("/revisions/{id}/discard", s.staff(auth.CanEdit, s.adminRevision(s.discard)))
	router.Get("/export", s.staff(auth.CanEdit, s.adminExport))
}

// Admin pages hold staff data, so browsers and proxies must not keep them.
func noStore(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}

// currentUser is who is signed in, read from the database so a removed person loses access at once.
func (s *Server) currentUser(r *http.Request) (store.User, bool, error) {
	id := s.sessions.GetInt64(r.Context(), sessionUser)
	if id == 0 {
		return store.User{}, false, nil
	}
	return s.staffers.ByID(r.Context(), id)
}

// staff requires a signed-in person who may do this.
func (s *Server) staff(may func(store.User) bool, handler staffHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		user, ok, err := s.currentUser(r)
		if err != nil {
			s.serverError(w, r, err)
			return
		}
		if !ok {
			http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
			return
		}
		if may != nil && !may(user) {
			s.errorPage(w, r, http.StatusForbidden, "Forbidden")
			return
		}
		handler(w, r, user)
	}
}

// private shows an admin page: titled, kept out of search engines, and drawn in the browser only. Rendering it on the
// server would gain nothing, and during development it would add the admin stylesheet to the public pages.
func (s *Server) private(w http.ResponseWriter, r *http.Request, component, title string, user *store.User, props inertia.Props) {
	props["name"] = s.config.Name
	props["staff"] = nil
	if user != nil {
		props["staff"] = map[string]any{"name": user.Name, "role": user.Role, "can_edit": auth.CanEdit(*user)}
	}
	if flashed := s.sessions.PopString(r.Context(), sessionErrors); flashed != "" {
		props["errors"] = json.RawMessage(flashed)
	}

	s.pages.Render(w, r, inertia.Response{
		Component:  component,
		Props:      props,
		Head:       s.site().Tags(head.Page{Title: title, Robots: "noindex, nofollow", Private: true}, r.URL.Path),
		ClientOnly: true,
	})
}

// backWithErrors returns to the form, which shows the messages.
func (s *Server) backWithErrors(w http.ResponseWriter, r *http.Request, fallback string, problems map[string]string) {
	encoded, err := json.Marshal(problems)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.sessions.Put(r.Context(), sessionErrors, string(encoded))
	back(w, r, fallback)
}

// back returns to the page the request came from, when it is one of the admin pages.
func back(w http.ResponseWriter, r *http.Request, fallback string) {
	target := fallback
	if from, err := r.URL.Parse(r.Referer()); err == nil && strings.HasPrefix(from.Path, "/admin") {
		target = from.RequestURI()
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}

// readInput fills input from a JSON body (what the pages send) or a form.
func readInput(w http.ResponseWriter, r *http.Request, input any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 64<<10)
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") {
		return json.NewDecoder(r.Body).Decode(input)
	}
	if err := r.ParseForm(); err != nil {
		return err
	}

	fields := map[string]any{}
	for name := range r.PostForm {
		fields[name] = r.PostForm.Get(name)
	}
	if value, ok := fields["hidden"]; ok {
		fields["hidden"] = value == "1" || value == "true" || value == "on"
	}
	encoded, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	return json.Unmarshal(encoded, input)
}

func (s *Server) loginPage(w http.ResponseWriter, r *http.Request) {
	_, ok, err := s.currentUser(r)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	if ok {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	s.private(w, r, "admin/Login", "Admin", nil, inertia.Props{})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := readInput(w, r, &input); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	refuse := func(message string) {
		s.backWithErrors(w, r, "/admin/login", map[string]string{"email": message})
	}
	key := auth.NormalizeEmail(input.Email) + "|" + clientIP(r)
	if s.logins.blocked(key) {
		refuse("Terlalu banyak percubaan. Cuba lagi sebentar lagi.")
		return
	}

	user, err := s.staffers.Login(r.Context(), input.Email, input.Password)
	if errors.Is(err, auth.ErrWrongPassword) {
		s.logins.fail(key)
		refuse("E-mel atau kata laluan salah.")
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	s.logins.clear(key)

	// A new session id, so one planted before signing in is worthless.
	if err := s.sessions.RenewToken(r.Context()); err != nil {
		s.serverError(w, r, err)
		return
	}
	s.sessions.Put(r.Context(), sessionUser, user.ID)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request, _ store.User) {
	if err := s.sessions.Destroy(r.Context()); err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/login", http.StatusSeeOther)
}

// found is one line of the admin's search results.
type found struct {
	ID      int64  `json:"id"`
	Arabic  string `json:"arabic"`
	Malay   string `json:"malay"`
	English string `json:"english"`
}

// findEntries searches the dictionary. A number finds the entry with that id, including one hidden from visitors.
func (s *Server) findEntries(r *http.Request, query string, language dictionary.Language) ([]found, error) {
	results := []found{}
	if query == "" {
		return results, nil
	}

	if id, ok := number(query); ok {
		entry, err := s.corrections.Entry(r.Context(), id)
		if errors.Is(err, corrections.ErrNotFound) {
			return results, nil
		}
		if err != nil {
			return nil, err
		}
		return append(results, found{entry.ID, entry.Arabic, entry.Malay, entry.English}), nil
	}

	entries, _ := s.published.Current().Search(query, language, 0, adminResults)
	for _, entry := range entries {
		results = append(results, found{entry.ID, entry.Arabic, entry.Malay, entry.English})
	}
	return results, nil
}

func (s *Server) adminEntries(w http.ResponseWriter, r *http.Request, user store.User) {
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	language := chosenLanguage(query, r.URL.Query().Get("language"))

	results, err := s.findEntries(r, query, language)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	overview, err := s.corrections.Overview(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.private(w, r, "admin/Entries", "Admin", &user, inertia.Props{
		"query":           query,
		"language":        language,
		"results":         results,
		"waiting":         overview.Waiting,
		"published_count": overview.Published,
	})
}

// adminNewEntry is the empty form for a word the dictionary does not have yet.
func (s *Server) adminNewEntry(w http.ResponseWriter, r *http.Request, user store.User) {
	s.private(w, r, "admin/Entry", "Perkataan baru", &user, inertia.Props{
		"id":      nil,
		"entry":   nil,
		"open":    nil,
		"history": []store.EntryRevision{},
		"people":  map[string]string{},
	})
}

// adminEntry shows what the dictionary holds now, the open correction and the history.
func (s *Server) adminEntry(w http.ResponseWriter, r *http.Request, user store.User) {
	id, ok := number(chi.URLParam(r, "id"))
	if !ok {
		s.notFound(w, r)
		return
	}
	detail, err := s.corrections.Detail(r.Context(), id)
	if errors.Is(err, corrections.ErrNotFound) {
		s.notFound(w, r)
		return
	}
	if err != nil {
		s.serverError(w, r, err)
		return
	}

	s.private(w, r, "admin/Entry", "Entri "+strconv.FormatInt(id, 10), &user, inertia.Props{
		"id":      id,
		"entry":   detail.Entry,
		"open":    detail.Open,
		"history": detail.History,
		"people":  detail.People,
	})
}

// words reads and checks the form of an entry. When it is not acceptable the person has been answered.
func (s *Server) words(w http.ResponseWriter, r *http.Request) (corrections.Words, bool) {
	var words corrections.Words
	if err := readInput(w, r, &words); err != nil {
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return words, false
	}
	if problems := words.Validate(); len(problems) > 0 {
		s.backWithErrors(w, r, "/admin", problems)
		return words, false
	}
	return words, true
}

func (s *Server) adminAddWord(w http.ResponseWriter, r *http.Request, user store.User) {
	words, ok := s.words(w, r)
	if !ok {
		return
	}
	id, err := s.corrections.AddWord(r.Context(), user, words)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/entries/"+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

func (s *Server) adminSaveDraft(w http.ResponseWriter, r *http.Request, user store.User) {
	id, ok := number(chi.URLParam(r, "id"))
	if !ok {
		s.notFound(w, r)
		return
	}
	words, ok := s.words(w, r)
	if !ok {
		return
	}
	s.finish(w, r, "/admin/entries/"+strconv.FormatInt(id, 10), s.corrections.SaveDraft(r.Context(), user, id, words))
}

func (s *Server) review(r *http.Request, user store.User, id int64) error {
	return s.corrections.Review(r.Context(), user, id)
}

func (s *Server) publish(r *http.Request, user store.User, id int64) error {
	return s.corrections.Publish(r.Context(), user, id)
}

func (s *Server) discard(r *http.Request, _ store.User, id int64) error {
	return s.corrections.Discard(r.Context(), id)
}

// adminRevision runs one step on the unpublished revision named in the address.
func (s *Server) adminRevision(step func(*http.Request, store.User, int64) error) staffHandler {
	return func(w http.ResponseWriter, r *http.Request, user store.User) {
		id, ok := number(chi.URLParam(r, "id"))
		if !ok {
			s.notFound(w, r)
			return
		}
		s.finish(w, r, "/admin", step(r, user, id))
	}
}

// finish answers a change: back to the page when it worked.
func (s *Server) finish(w http.ResponseWriter, r *http.Request, fallback string, err error) {
	switch {
	case errors.Is(err, corrections.ErrNotFound):
		s.notFound(w, r)
	case err != nil:
		s.serverError(w, r, err)
	default:
		back(w, r, fallback)
	}
}

// adminExport is every correction as one file, to keep a copy away from the server.
func (s *Server) adminExport(w http.ResponseWriter, r *http.Request, _ store.User) {
	revisions, err := s.corrections.All(r.Context())
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="mykamus-corrections.json"`)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(revisions); err != nil {
		slog.Warn("could not send the export", "error", err)
	}
}

func logFailure(r *http.Request, err error) {
	slog.Error("request failed", "path", r.URL.Path, "error", err)
}
