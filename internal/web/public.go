package web

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"mykamus/internal/dictionary"
	"mykamus/internal/head"
	"mykamus/internal/inertia"
)

const (
	pageSize    = 30
	sitemapSize = 40_000
)

type alternative struct {
	Code  dictionary.Language `json:"code"`
	Label string              `json:"label"`
	Count int                 `json:"count"`
}

var languageLabels = []alternative{
	{Code: dictionary.Arabic, Label: "Arab"},
	{Code: dictionary.Malay, Label: "Melayu"},
	{Code: dictionary.English, Label: "English"},
}

// chosenLanguage is Arabic for Arabic script, otherwise what was asked for, otherwise Malay.
func chosenLanguage(query, requested string) dictionary.Language {
	if dictionary.IsArabic(query) {
		return dictionary.Arabic
	}
	if language, ok := dictionary.ParseLanguage(requested); ok {
		return language
	}
	return dictionary.Malay
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	words := s.published.Current()
	query := strings.TrimSpace(r.URL.Query().Get("query"))

	language := dictionary.Arabic
	if query != "" || r.URL.Query().Has("language") {
		language = chosenLanguage(query, r.URL.Query().Get("language"))
	}

	results, total := []*dictionary.Entry{}, 0
	alternatives, suggestions := []alternative{}, []string{}
	var nextOffset *int
	var tags head.Page

	if query == "" {
		tags = head.Page{
			ExactTitle: "MyKamus — Arabic · Malay · English Dictionary",
			// Lets Google show a search box for the site in its results.
			Schema: map[string]any{
				"@context": "https://schema.org",
				"@type":    "WebSite",
				"name":     "MyKamus",
				"url":      s.config.URL + "/",
				"potentialAction": map[string]any{
					"@type":       "SearchAction",
					"target":      s.config.URL + "/?query={search_term_string}",
					"query-input": "required name=search_term_string",
				},
			},
		}
	} else {
		tags = head.Page{Title: query, Robots: "noindex, follow"}
		results, total = words.Search(query, language, 0, pageSize)
		if total > pageSize {
			next := pageSize
			nextOffset = &next
		}
		if total == 0 {
			// The other languages in which the same text does match.
			for _, other := range languageLabels {
				if other.Code == language {
					continue
				}
				if _, count := words.Search(query, other.Code, 0, 0); count > 0 {
					other.Count = count
					alternatives = append(alternatives, other)
				}
			}
			suggestions = words.DidYouMean(query, language, 3)
		}
	}

	s.render(w, r, "Home", inertia.Props{
		"language":     language,
		"query":        query,
		"results":      results,
		"result_count": total,
		"next_offset":  nextOffset,
		"alternatives": alternatives,
		"suggestions":  suggestions,
	}, tags, http.StatusOK)
}

func (s *Server) entryOfSlug(r *http.Request) *dictionary.Entry {
	id, ok := idOfSlug(chi.URLParam(r, "slug"))
	if !ok {
		return nil
	}
	return s.published.Current().Find(id)
}

func (s *Server) word(w http.ResponseWriter, r *http.Request) {
	entry := s.entryOfSlug(r)
	if entry == nil {
		s.notFound(w, r)
		return
	}

	title := entry.Title()
	meanings := fmt.Sprintf("Malay: %s. English: %s.", entry.Malay, entry.English)

	s.render(w, r, "Word", inertia.Props{"entry": entry}, head.Page{
		Title:       title + " — " + entry.Malay,
		Description: title + " — " + meanings,
		Image: head.Image{
			Path: "/og/" + entry.Slug,
			Alt:  fmt.Sprintf("%s: %s in Malay, %s in English", title, entry.Malay, entry.English),
		},
		// The word as a dictionary entry, so search engines understand what the page is.
		Schema: map[string]any{
			"@context":    "https://schema.org",
			"@type":       "DefinedTerm",
			"name":        title,
			"description": meanings,
			"inLanguage":  "ar",
			"url":         s.config.URL + "/word/" + entry.Slug,
			"inDefinedTermSet": map[string]any{
				"@type": "DefinedTermSet",
				"name":  "MyKamus Arabic–Malay–English dictionary",
				"url":   s.config.URL + "/",
			},
		},
	}, http.StatusOK)
}

func (s *Server) favorites(w http.ResponseWriter, r *http.Request) {
	tab := "favorites"
	if r.URL.Query().Get("tab") == "history" {
		tab = "history"
	}
	s.render(w, r, "Favorites", inertia.Props{"tab": tab},
		head.Page{Title: "Favorites", Robots: "noindex, follow"}, http.StatusOK)
}

func (s *Server) about(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "About", nil, head.Page{Title: "About"}, http.StatusOK)
}

func (s *Server) privacy(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "Privacy", nil, head.Page{
		Title:       "Privacy Policy",
		Description: "What the MyKamus Android app and website collect, and why.",
	}, http.StatusOK)
}

func (s *Server) developers(w http.ResponseWriter, r *http.Request) {
	s.render(w, r, "Developers", inertia.Props{"spec": s.spec, "base_url": s.config.URL}, head.Page{
		Title:       "Free dictionary API",
		Description: "A free, key-less JSON API for the MyKamus Arabic–Malay–English dictionary: search, suggestions, translation and spell-check.",
	}, http.StatusOK)
}

// random goes to a different word every time.
func (s *Server) random(w http.ResponseWriter, r *http.Request) {
	entry := s.published.Current().At(rand.Uint64())
	if entry == nil {
		s.notFound(w, r)
		return
	}
	http.Redirect(w, r, "/word/"+entry.Slug, http.StatusFound)
}

func (s *Server) sitemapIndex(w http.ResponseWriter, _ *http.Request) {
	pages := (s.published.Current().Len() + sitemapSize - 1) / sitemapSize

	var xml strings.Builder
	xml.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<sitemapindex xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	for page := 1; page <= pages; page++ {
		fmt.Fprintf(&xml, "<sitemap><loc>%s/sitemap/%d</loc></sitemap>\n", s.config.URL, page)
	}
	xml.WriteString("</sitemapindex>\n")
	writeXML(w, xml.String())
}

func (s *Server) sitemap(w http.ResponseWriter, r *http.Request) {
	words := s.published.Current()
	page, ok := number(chi.URLParam(r, "page"))
	if !ok || page < 1 || page > int64(words.Len()/sitemapSize)+1 {
		s.notFound(w, r)
		return
	}
	start := int(page-1) * sitemapSize
	if start >= words.Len() {
		s.notFound(w, r)
		return
	}

	var xml strings.Builder
	xml.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")
	if page == 1 {
		fmt.Fprintf(&xml, "<url><loc>%s/</loc></url>\n", s.config.URL)
	}
	for _, slug := range words.Slugs(start, sitemapSize) {
		fmt.Fprintf(&xml, "<url><loc>%s/word/%s</loc></url>\n", s.config.URL, slug)
	}
	xml.WriteString("</urlset>\n")
	writeXML(w, xml.String())
}

func writeXML(w http.ResponseWriter, xml string) {
	w.Header().Set("Content-Type", "application/xml; charset=utf-8")
	_, _ = w.Write([]byte(xml))
}

// jsString writes text as a JavaScript string. Encoding a string cannot fail.
func jsString(text string) []byte {
	encoded, err := json.Marshal(text)
	if err != nil {
		panic(err)
	}
	return encoded
}

// analytics loads the visitor counter (Umami) when it is set up; otherwise it does nothing.
func (s *Server) analytics(w http.ResponseWriter, _ *http.Request) {
	script := "/* no visitor counter set up */"
	if s.config.UmamiScript != "" && s.config.UmamiWebsite != "" {
		source, website := jsString(s.config.UmamiScript), jsString(s.config.UmamiWebsite)
		script = fmt.Sprintf("(function(){var s=document.createElement('script');s.defer=true;s.src=%s;s.setAttribute('data-website-id',%s);document.head.appendChild(s);})();", source, website)
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	_, _ = w.Write([]byte(script))
}

func (s *Server) sitePicture(w http.ResponseWriter, r *http.Request) {
	picture, err := s.pictures.ForSite()
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	writePNG(w, picture)
}

func (s *Server) wordPicture(w http.ResponseWriter, r *http.Request) {
	entry := s.entryOfSlug(r)
	if entry == nil {
		s.notFound(w, r)
		return
	}
	picture, err := s.pictures.ForEntry(entry)
	if err != nil {
		s.serverError(w, r, err)
		return
	}
	writePNG(w, picture)
}

func writePNG(w http.ResponseWriter, picture []byte) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(picture)
}
