// Package web serves the site, the public API and the admin pages.
package web

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"text/template"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
	"github.com/jackc/pgx/v5/pgxpool"

	"mykamus/internal/auth"
	"mykamus/internal/config"
	"mykamus/internal/corrections"
	"mykamus/internal/dictionary"
	"mykamus/internal/head"
	"mykamus/internal/inertia"
	"mykamus/internal/ogimage"
	"mykamus/internal/store"
)

// Server answers every request.
type Server struct {
	config      config.Config
	staffers    auth.Service
	spec        map[string]any
	published   *dictionary.Published
	corrections corrections.Service
	pages       *inertia.Inertia
	pictures    *ogimage.Drawer
	sessions    *scs.SessionManager
	logins      *attempts
	public      http.Dir
}

// New prepares the server. root is the directory holding public/ and resources/.
func New(settings config.Config, pool *pgxpool.Pool, published *dictionary.Published, root string) (*Server, error) {
	layout, err := template.ParseFiles(filepath.Join(root, "resources/views/app.html"))
	if err != nil {
		return nil, fmt.Errorf("read the page layout: %w", err)
	}
	public := filepath.Join(root, "public")
	pictures, err := ogimage.New(public)
	if err != nil {
		return nil, fmt.Errorf("prepare share pictures: %w", err)
	}

	sessions := scs.New()
	sessions.Store = pgxstore.New(pool)
	sessions.Lifetime = 12 * time.Hour
	sessions.Cookie.Name = "mykamus_session"
	sessions.Cookie.SameSite = http.SameSiteLaxMode
	sessions.Cookie.Secure = strings.HasPrefix(settings.URL, "https://")

	spec, err := loadSpec(settings.URL)
	if err != nil {
		return nil, err
	}
	return &Server{
		config:      settings,
		staffers:    auth.Service{Queries: store.New(pool)},
		spec:        spec,
		published:   published,
		corrections: corrections.Service{Pool: pool, Published: published},
		pages:       &inertia.Inertia{Root: layout, Assets: &inertia.Assets{Public: public}, SSRURL: settings.SSRURL},
		pictures:    pictures,
		sessions:    sessions,
		logins:      newAttempts(5, time.Minute),
		public:      http.Dir(public),
	}, nil
}

// Handler is the whole site.
func (s *Server) Handler() http.Handler {
	router := chi.NewRouter()
	router.Use(middleware.Recoverer, secureHeaders)
	router.NotFound(s.fileOrNotFound)
	router.MethodNotAllowed(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	})

	router.Get("/up", func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("ok")) })

	// The dictionary is public and read-only: these pages use no sessions or cookies.
	router.Get("/", s.home)
	router.Get("/word/{slug}", s.word)
	router.Get("/favorites", s.favorites)
	router.Get("/about", s.about)
	router.Get("/privacy", s.privacy)
	router.Get("/developers", s.developers)
	router.Get("/random", s.random)
	router.Get("/sitemap.xml", s.sitemapIndex)
	router.Get("/sitemap/{page}", s.sitemap)
	router.Get("/analytics.js", s.analytics)
	router.Get("/og", s.sitePicture)
	router.Get("/og/{slug}", s.wordPicture)

	router.Route("/api/v1", s.apiRoutes)
	router.Route("/admin", s.adminRoutes)

	return router
}

func (s *Server) apiRoutes(router chi.Router) {
	// Generous for a person typing (one suggestion request per pause), a ceiling for scripts.
	router.Use(cors, httprate.LimitBy(120, time.Minute,
		func(r *http.Request) (string, error) { return clientIP(r), nil },
		httprate.WithLimitHandler(func(w http.ResponseWriter, _ *http.Request) {
			apiError(w, http.StatusTooManyRequests, "Too Many Attempts.")
		}),
	))
	router.NotFound(func(w http.ResponseWriter, _ *http.Request) { apiError(w, http.StatusNotFound, "Not Found") })

	router.Get("/search", s.apiSearch)
	router.Get("/words", s.apiWords)
	router.Get("/words/{id}", s.apiWord)
	router.Get("/suggest", s.apiSuggest)
	router.Get("/translate", s.apiTranslate)
	router.Get("/spellcheck", s.apiSpellcheck)
	router.Get("/random", s.apiRandom)
	router.Get("/stats", s.apiStats)
	router.Get("/changes", s.apiChanges)
	router.Get("/openapi.json", s.apiSpec)
}

func secureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "SAMEORIGIN")
		next.ServeHTTP(w, r)
	})
}

// cors lets any website read the public API.
func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		header := w.Header()
		header.Set("Access-Control-Allow-Origin", "*")
		header.Set("Access-Control-Expose-Headers", "x-ratelimit-limit, x-ratelimit-remaining, retry-after")
		if r.Method == http.MethodOptions {
			header.Set("Access-Control-Allow-Methods", "GET")
			header.Set("Access-Control-Allow-Headers", "*")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// fileOrNotFound serves the files in public/, and the "not found" page for everything else.
func (s *Server) fileOrNotFound(w http.ResponseWriter, r *http.Request) {
	name := path.Clean(r.URL.Path)
	if (r.Method == http.MethodGet || r.Method == http.MethodHead) && name != "/hot" {
		if file, err := s.public.Open(name); err == nil {
			defer func() { _ = file.Close() }()
			if info, err := file.Stat(); err == nil && !info.IsDir() {
				http.ServeContent(w, r, info.Name(), info.ModTime(), file)
				return
			}
		}
	}
	s.notFound(w, r)
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	s.errorPage(w, r, http.StatusNotFound, "Not Found")
}

func (s *Server) serverError(w http.ResponseWriter, r *http.Request, err error) {
	logFailure(r, err)
	s.errorPage(w, r, http.StatusInternalServerError, "Server Error")
}

func (s *Server) errorPage(w http.ResponseWriter, r *http.Request, status int, message string) {
	// Never kept: during a deploy a new page can ask for a file before the server that answers has it, and a cached
	// "not found" would break that page for hours.
	w.Header().Set("Cache-Control", "no-store")
	s.render(w, r, "Error", inertia.Props{"error": map[string]any{"status": status, "message": message}},
		head.Page{Title: message, Robots: "noindex, follow", Error: true}, status)
}

func (s *Server) site() head.Site { return head.Site{Name: s.config.Name, URL: s.config.URL} }

// render shows a public page.
func (s *Server) render(w http.ResponseWriter, r *http.Request, component string, props inertia.Props, tags head.Page, status int) {
	if props == nil {
		props = inertia.Props{}
	}
	props["name"] = s.config.Name
	s.pages.Render(w, r, inertia.Response{
		Component: component,
		Props:     props,
		Head:      s.site().Tags(tags, r.URL.Path),
		Status:    status,
	})
}

// clientIP is the visitor's address. Behind the reverse proxy (Docker networks use these private ranges) it is the last
// address in X-Forwarded-For that is not a proxy of ours.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if !isProxy(host) {
		return host
	}
	forwarded := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	for i := len(forwarded) - 1; i >= 0; i-- {
		if address := strings.TrimSpace(forwarded[i]); address != "" {
			host = address
			if !isProxy(address) {
				break
			}
		}
	}
	return host
}

func isProxy(host string) bool {
	address, err := netip.ParseAddr(host)
	return err == nil && (address.IsPrivate() || address.IsLoopback())
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	if err := encoder.Encode(body); err != nil {
		slog.Warn("could not send a response", "error", err)
	}
}

// number reads a non-negative whole number.
func number(text string) (int64, bool) {
	value, err := strconv.ParseInt(text, 10, 64)
	return value, err == nil && value >= 0
}

// idOfSlug reads the id at the start of a slug such as "41204-buku".
func idOfSlug(slug string) (int64, bool) {
	id, _, _ := strings.Cut(slug, "-")
	return number(id)
}
