package web_test

// These tests run the whole site against a real PostgreSQL database, TEST_DATABASE_URL.

import (
	"cmp"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"mykamus/internal/auth"
	"mykamus/internal/config"
	"mykamus/internal/database"
	"mykamus/internal/dictionary"
	"mykamus/internal/store"
	"mykamus/internal/web"
)

const (
	root     = "../.."
	password = "password-for-tests"
)

type site struct {
	t       *testing.T
	url     string
	queries *store.Queries
	client  *http.Client
}

// open starts the site on a freshly filled database.
func open(t *testing.T) *site {
	t.Helper()
	ctx := context.Background()

	address := cmp.Or(os.Getenv("TEST_DATABASE_URL"), "postgres://postgres@127.0.0.1:5432/mykamus_go_test")
	pool, err := pgxpool.New(ctx, address)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	const dictionaryPath = root + "/resources/data/kamus.db"
	if _, err := database.Migrate(ctx, pool, dictionaryPath); err != nil {
		t.Fatal(err)
	}
	// Put back what an earlier test changed.
	var changed bool
	if err := pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM entry_revisions)").Scan(&changed); err != nil {
		t.Fatal(err)
	}
	if changed {
		if _, err := pool.Exec(ctx, "TRUNCATE entries, entry_revisions CASCADE"); err != nil {
			t.Fatal(err)
		}
		if _, err := database.Migrate(ctx, pool, dictionaryPath); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := pool.Exec(ctx, "TRUNCATE users, sessions CASCADE"); err != nil {
		t.Fatal(err)
	}

	queries := store.New(pool)
	published, err := dictionary.Load(ctx, queries)
	if err != nil {
		t.Fatal(err)
	}
	server, err := web.New(config.Config{Name: "MyKamus", URL: "https://kamus.test"}, pool, published, root)
	if err != nil {
		t.Fatal(err)
	}
	running := httptest.NewServer(server.Handler())
	t.Cleanup(running.Close)

	s := &site{t: t, url: running.URL, queries: queries}
	s.client = s.browser()
	return s
}

// browser is a visitor with its own cookies, who does not follow redirects.
func (s *site) browser() *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
}

type answer struct {
	t      *testing.T
	status int
	header http.Header
	body   string
}

func (s *site) do(client *http.Client, method, path string, form url.Values, headers ...string) answer {
	s.t.Helper()
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	request, err := http.NewRequest(method, s.url+path, body)
	if err != nil {
		s.t.Fatal(err)
	}
	if form != nil {
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for i := 0; i+1 < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}
	response, err := client.Do(request)
	if err != nil {
		s.t.Fatal(err)
	}
	defer func() { _ = response.Body.Close() }()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		s.t.Fatal(err)
	}
	return answer{s.t, response.StatusCode, response.Header, string(data)}
}

func (s *site) get(path string) answer { return s.do(s.client, http.MethodGet, path, nil) }

func (a answer) want(status int) answer {
	a.t.Helper()
	if a.status != status {
		a.t.Fatalf("status %d, want %d: %.300s", a.status, status, a.body)
	}
	return a
}

func (a answer) redirects(to string) {
	a.t.Helper()
	if a.status < 300 || a.status > 399 || to != "" && a.header.Get("Location") != to {
		a.t.Fatalf("status %d to %q, want a redirect to %q", a.status, a.header.Get("Location"), to)
	}
}

func (a answer) sees(text string) answer {
	a.t.Helper()
	if !strings.Contains(a.body, text) {
		a.t.Fatalf("%q is not in the answer: %.400s", text, a.body)
	}
	return a
}

func (a answer) json() map[string]any {
	a.t.Helper()
	var data map[string]any
	if err := json.Unmarshal([]byte(a.body), &data); err != nil {
		a.t.Fatalf("not JSON: %.300s", a.body)
	}
	return data
}

var pageData = regexp.MustCompile(`(?s)<script data-page="app" type="application/json">(.*?)</script>`)

// page reads which component is shown and with what.
func (a answer) page() (string, map[string]any) {
	a.t.Helper()
	found := pageData.FindStringSubmatch(a.body)
	if found == nil {
		a.t.Fatalf("no page in the answer: %.400s", a.body)
	}
	var page struct {
		Component string
		Props     map[string]any
	}
	if err := json.Unmarshal([]byte(found[1]), &page); err != nil {
		a.t.Fatal(err)
	}
	return page.Component, page.Props
}

func (a answer) props(component string) map[string]any {
	a.t.Helper()
	got, props := a.page()
	if got != component {
		a.t.Fatalf("component %q, want %q", got, component)
	}
	return props
}

func list(value any) []any { found, _ := value.([]any); return found }

func TestPublicPages(t *testing.T) {
	s := open(t)

	home := s.get("/").want(200)
	props := home.props("Home")
	if props["query"] != "" || props["language"] != "ar" || props["result_count"] != 0.0 {
		t.Errorf("home = %v", props)
	}
	if home.header.Get("Set-Cookie") != "" {
		t.Error("a public page sets a cookie")
	}
	home.sees("SearchAction").sees("search_term_string").sees("/manifest.json")

	props = s.get("/?query=kitab&language=ms").want(200).props("Home")
	if props["result_count"] != 26.0 || len(list(props["results"])) != 26 || len(list(props["alternatives"])) != 0 {
		t.Errorf("kitab: %v results", props["result_count"])
	}
	if props = s.get("/?query=" + url.QueryEscape("كتاب")).props("Home"); props["language"] != "ar" || len(list(props["results"])) == 0 {
		t.Error("Arabic is not searched as Arabic")
	}
	if props = s.get("/?query=a&language=en").props("Home"); len(list(props["results"])) != 30 || props["next_offset"] != 30.0 {
		t.Error("a long list offers no next page")
	}
	props = s.get("/?query=maksimum&language=ar").props("Home")
	first, _ := list(props["alternatives"])[0].(map[string]any)
	if props["language"] != "ar" || first["code"] != "ms" || first["count"] != 13.0 {
		t.Errorf("alternatives = %v", props["alternatives"])
	}
	s.get("/?query=maksmum&language=ms").sees(`"Maksimum"`)

	s.get("/word/41204-buku").want(200).sees("application/ld+json").sees("DefinedTerm").
		sees("/og/41204-buku").sees("summary_large_image")
	if entry, _ := s.get("/word/1").props("Word")["entry"].(map[string]any); entry["id"] != 1.0 {
		t.Error("the word page shows another entry")
	}
	s.get("/word/99999999").want(404).props("Error")
	s.get("/nope").want(404).props("Error")

	if s.get("/favorites?tab=history").props("Favorites")["tab"] != "history" || s.get("/favorites").props("Favorites")["tab"] != "favorites" {
		t.Error("favorites open on the wrong tab")
	}
	s.get("/about").want(200)
	s.get("/privacy").want(200).sees("Privacy Policy")
	s.get("/developers").want(200).props("Developers")
	s.get("/random").redirects("")

	s.get("/sitemap.xml").want(200).sees("/sitemap/1")
	s.get("/sitemap/1").want(200).sees("/word/1-")
	s.get("/sitemap/99").want(404)

	s.get("/manifest.json").want(200).sees("standalone")
	s.get("/sw.js").want(200)
	s.get("/offline.html").want(200)
	s.get("/app-ads.txt").want(200).sees("google.com, pub-4843117985594278, DIRECT")
	s.get("/analytics.js").want(200).sees("no visitor counter")
	if missing := s.get("/build/assets/gone-12345.js").want(404); missing.header.Get("Cache-Control") != "no-store" {
		t.Error("a missing file may be cached")
	}
}

func TestSharePictures(t *testing.T) {
	s := open(t)

	picture := s.get("/og/41204-buku").want(200)
	if picture.header.Get("Content-Type") != "image/png" || !strings.Contains(picture.header.Get("Cache-Control"), "max-age") {
		t.Errorf("headers: %v", picture.header)
	}
	s.get("/og").want(200)
	s.get("/og/99999999-nope").want(404)
}

func TestAPI(t *testing.T) {
	s := open(t)

	body := s.get("/api/v1/search?query=kitab&language=ms&limit=5").want(200).json()
	if body["total"] != 26.0 || len(list(body["results"])) != 5 || body["next_offset"] != 5.0 {
		t.Errorf("search = %v", body["total"])
	}
	s.get("/api/v1/search?query=kitab&language=ms&offset=25").sees(`"next_offset":null`)
	s.get("/api/v1/search?query=" + url.QueryEscape("كتاب")).sees(`"language":"ar"`)
	s.get("/api/v1/search?query=a&language=en&limit=5000").sees(`"limit":100`)
	s.get("/api/v1/search").want(422).sees("query")
	s.get("/api/v1/search?query=kitab&language=fr").want(422)

	if s.get("/api/v1/words/41204").want(200).json()["id"] != 41204.0 {
		t.Error("wrong entry")
	}
	s.get("/api/v1/words/99999999").want(404).sees("message")
	if len(list(s.get("/api/v1/words?ids=1,2,99999999").json()["results"])) != 2 {
		t.Error("batch")
	}
	s.get("/api/v1/words").want(422)

	suggestions := list(s.get("/api/v1/suggest?query=bu&language=ms").json()["suggestions"])
	if len(suggestions) == 0 {
		t.Error("no suggestions")
	}
	for _, word := range suggestions {
		if !strings.HasPrefix(strings.ToLower(word.(string)), "bu") {
			t.Errorf("suggestion %v", word)
		}
	}

	if len(list(s.get("/api/v1/translate?query=book&from=en&to=ar").want(200).json()["translations"])) == 0 {
		t.Error("no translation")
	}
	s.get("/api/v1/translate?query=book&from=en&to=en").want(422)
	s.get("/api/v1/translate?query=book").want(422)

	wrong := s.get("/api/v1/spellcheck?query=maksmum&language=ms").sees(`"Maksimum"`).json()
	if wrong["correct"] != false || s.get("/api/v1/spellcheck?query=maksimum&language=ms").json()["correct"] != true {
		t.Error("spellcheck")
	}

	if s.get("/api/v1/random").want(200).header.Get("Cache-Control") != "no-store" {
		t.Error("random is cached")
	}
	stats := s.get("/api/v1/stats").json()
	if stats["entries"].(float64) < 70_000 || len(list(stats["languages"])) != 3 {
		t.Error("stats")
	}

	paths := s.get("/api/v1/openapi.json").sees(`"3.1.0"`).sees("https://kamus.test").json()["paths"].(map[string]any)
	for _, path := range []string{"search", "words", "words/{id}", "suggest", "translate", "spellcheck", "random", "stats"} {
		if _, ok := paths["/api/v1/"+path]; !ok {
			t.Errorf("%s is not documented", path)
		}
	}
	if s.do(s.client, http.MethodGet, "/api/v1/stats", nil, "Origin", "https://example.org").header.Get("Access-Control-Allow-Origin") != "*" {
		t.Error("other websites may not call the API")
	}
}

func TestRateLimit(t *testing.T) {
	s := open(t)
	for range 200 {
		if response := s.get("/api/v1/stats"); response.status == http.StatusTooManyRequests {
			if response.header.Get("Retry-After") == "" {
				t.Error("no Retry-After")
			}
			return
		}
	}
	t.Fatal("the rate limit never applied")
}

// person adds a member of staff and returns a browser signed in as them.
func (s *site) person(role string) *http.Client {
	s.t.Helper()
	email := role + "@example.com"
	if _, err := (auth.Service{Queries: s.queries}).Create(context.Background(), role, email, password, role); err != nil {
		s.t.Fatal(err)
	}
	client := s.browser()
	s.do(client, http.MethodPost, "/admin/login", url.Values{"email": {email}, "password": {password}}).redirects("/admin")
	return client
}

func (s *site) post(client *http.Client, path string, form url.Values) answer {
	s.t.Helper()
	if form == nil {
		form = url.Values{}
	}
	return s.do(client, http.MethodPost, path, form)
}

func correction(malay string) url.Values {
	return url.Values{"arabic": {"كِتَاب"}, "malay": {malay}, "english": {"Test word"}}
}

func (s *site) onlyRevision() store.EntryRevision {
	s.t.Helper()
	revisions, err := s.queries.WaitingRevisions(context.Background())
	if err != nil || len(revisions) != 1 {
		s.t.Fatalf("want one open revision, got %d (%v)", len(revisions), err)
	}
	return revisions[0]
}

func step(revision store.EntryRevision, action string) string {
	return "/admin/revisions/" + strconv.FormatInt(revision.ID, 10) + "/" + action
}

func TestLogin(t *testing.T) {
	s := open(t)
	s.get("/admin").redirects("/admin/login")
	s.post(s.client, "/admin/entries/1/revision", correction("x")).redirects("/admin/login")

	s.person(auth.Admin)
	visitor := s.browser()
	wrong := url.Values{"email": {"admin@example.com"}, "password": {"wrong"}}
	s.post(visitor, "/admin/login", wrong).redirects("/admin/login")
	s.do(visitor, http.MethodGet, "/admin/login", nil).sees("salah")
	s.do(visitor, http.MethodGet, "/admin", nil).redirects("/admin/login")

	for range 5 {
		s.post(visitor, "/admin/login", wrong)
	}
	s.post(visitor, "/admin/login", url.Values{"email": {"admin@example.com"}, "password": {password}}).redirects("/admin/login")
	s.do(visitor, http.MethodGet, "/admin/login", nil).sees("Terlalu banyak")
}

func TestOtherSitesCannotPost(t *testing.T) {
	s := open(t)
	admin := s.person(auth.Admin)
	s.do(admin, http.MethodPost, "/admin/entries/1/revision", correction("x"), "Sec-Fetch-Site", "cross-site").want(403)
}

func TestDraftReachesNobodyUntilPublished(t *testing.T) {
	s := open(t)
	admin := s.person(auth.Admin)
	before := s.get("/api/v1/words/1").json()

	s.post(admin, "/admin/entries/1/revision", correction("Perkataan ujian")).want(303)
	if s.get("/api/v1/words/1").json()["malay"] != before["malay"] {
		t.Error("a draft is public")
	}
	s.get("/api/v1/changes").sees(`"results":[]`)

	s.post(admin, step(s.onlyRevision(), "publish"), nil).want(303)
	if s.get("/api/v1/words/1").json()["malay"] != "Perkataan ujian" {
		t.Error("the publication is not public")
	}
	changes := s.get("/api/v1/changes").json()
	first := list(changes["results"])[0].(map[string]any)
	if changes["version"] != 1.0 || first["id"] != 1.0 || first["reviewed"] != false {
		t.Errorf("changes = %v", changes)
	}
	s.get("/api/v1/changes?after=1").sees(`"results":[]`)

	// The history keeps how the entry was.
	history, err := s.queries.RevisionsOfEntry(context.Background(), 1)
	if err != nil || len(history) != 2 || history[1].Version != nil || history[1].Malay != before["malay"] {
		t.Errorf("history = %+v (%v)", history, err)
	}
}

func TestHiddenEntryDisappears(t *testing.T) {
	s := open(t)
	admin := s.person(auth.Admin)

	form := correction("")
	form.Set("hidden", "1")
	s.post(admin, "/admin/entries/2/revision", form).want(303)
	s.post(admin, step(s.onlyRevision(), "publish"), nil).want(303)
	s.get("/api/v1/words/2").want(404)
}

func TestOnlyAdminWritesAndPublishes(t *testing.T) {
	s := open(t)
	admin, teacher := s.person(auth.Admin), s.person(auth.Teacher)

	s.post(teacher, "/admin/entries/1/revision", correction("Satu")).want(403)
	s.post(teacher, "/admin/entries", correction("Satu")).want(403)
	s.post(admin, "/admin/entries/1/revision", correction("Satu")).want(303)
	revision := s.onlyRevision()

	s.post(teacher, step(revision, "publish"), nil).want(403)
	s.post(teacher, step(revision, "discard"), nil).want(403)
	s.do(teacher, http.MethodGet, "/admin/export", nil).want(403)
	s.post(teacher, step(revision, "review"), nil).want(303)
	if s.onlyRevision().ReviewerID == nil {
		t.Error("the review is not recorded")
	}

	// Changed words have not been checked, so the review is dropped.
	s.post(admin, "/admin/entries/1/revision", correction("Dua")).want(303)
	if changed := s.onlyRevision(); changed.Status != "draft" || changed.ReviewerID != nil {
		t.Errorf("revision = %+v", changed)
	}
}

func TestInvalidWords(t *testing.T) {
	s := open(t)
	admin := s.person(auth.Admin)

	s.post(admin, "/admin/entries", url.Values{"arabic": {" "}}).want(303)
	s.do(admin, http.MethodGet, "/admin", nil).sees("Perkataan Arab diperlukan")
}

func TestNewWord(t *testing.T) {
	s := open(t)
	admin := s.person(auth.Admin)
	before := s.get("/api/v1/stats").json()["entries"].(float64)

	s.post(admin, "/admin/entries", correction("Perkataan baharu")).want(303)
	revision := s.onlyRevision()
	id := strconv.FormatInt(revision.EntryID, 10)
	s.do(admin, http.MethodGet, "/admin/entries/"+id, nil).want(200)
	s.post(admin, step(revision, "publish"), nil).want(303)

	if s.get("/api/v1/words/" + id).want(200).json()["malay"] != "Perkataan baharu" {
		t.Error("the new word is not public")
	}
	if s.get("/api/v1/stats").json()["entries"].(float64) != before+1 {
		t.Error("the count did not grow")
	}
}

func TestDiscardingANewWordRemovesIt(t *testing.T) {
	s := open(t)
	admin := s.person(auth.Admin)

	s.post(admin, "/admin/entries", correction("Sementara")).want(303)
	revision := s.onlyRevision()
	s.post(admin, step(revision, "discard"), nil).want(303)
	s.do(admin, http.MethodGet, "/admin/entries/"+strconv.FormatInt(revision.EntryID, 10), nil).want(404)
}

func TestAdminPages(t *testing.T) {
	s := open(t)
	admin := s.person(auth.Admin)

	s.do(admin, http.MethodGet, "/admin?query=kitab&language=ms", nil).want(200).props("admin/Entries")
	s.do(admin, http.MethodGet, "/admin/new", nil).want(200).props("admin/Entry")
	s.do(admin, http.MethodGet, "/admin/entries/1", nil).want(200).props("admin/Entry")
	s.do(admin, http.MethodGet, "/admin/entries/999999", nil).want(404)
	s.do(admin, http.MethodGet, "/admin/export", nil).want(200)
	s.post(admin, "/admin/logout", nil).redirects("/admin/login")
	s.do(admin, http.MethodGet, "/admin", nil).redirects("/admin/login")
}
