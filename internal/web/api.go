// The public, key-less JSON API (/api/v1). openapi.json describes it for developers.

package web

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"mykamus/internal/dictionary"
)

const (
	searchLimit, searchMostLimit   = 20, 100
	suggestLimit, suggestMostLimit = 8, 20
	translateLimit                 = 10
	mostIDs                        = 100
	changesPerPage                 = 500

	oneMinute   = 60
	fiveMinutes = 300
	oneHour     = 3600
)

//go:embed openapi.json
var openAPI []byte

// apiWord is an entry as the API returns it: the dictionary fields plus the address of its page.
type apiWord struct {
	*dictionary.Entry
	URL string `json:"url"`
}

func (s *Server) apiWordOf(entry *dictionary.Entry) apiWord {
	return apiWord{Entry: entry, URL: s.config.URL + "/word/" + entry.Slug}
}

func (s *Server) apiWordsOf(entries []*dictionary.Entry) []apiWord {
	words := make([]apiWord, len(entries))
	for i, entry := range entries {
		words[i] = s.apiWordOf(entry)
	}
	return words
}

func apiError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"message": message})
}

func cached(w http.ResponseWriter, seconds int, body any) {
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=%d", seconds))
	writeJSON(w, http.StatusOK, body)
}

// wordQuery reads the required "query" and its "language", guessed from the script when not said. It reports problems
// to the caller itself.
func wordQuery(w http.ResponseWriter, r *http.Request, languageParameter string) (string, dictionary.Language, bool) {
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	if query == "" {
		apiError(w, http.StatusUnprocessableEntity, "The `query` parameter is required.")
		return "", "", false
	}

	if !r.URL.Query().Has(languageParameter) {
		return query, chosenLanguage(query, ""), true
	}
	language, ok := dictionary.ParseLanguage(r.URL.Query().Get(languageParameter))
	if !ok {
		apiError(w, http.StatusUnprocessableEntity, "The `language` parameter must be `ar`, `ms` or `en`.")
	}
	return query, language, ok
}

// limitOf keeps the "limit" parameter between 1 and most.
func limitOf(r *http.Request, fallback, most int) int {
	limit, ok := number(r.URL.Query().Get("limit"))
	if !ok {
		return fallback
	}
	return int(min(max(limit, 1), int64(most)))
}

func (s *Server) apiSearch(w http.ResponseWriter, r *http.Request) {
	query, language, ok := wordQuery(w, r, "language")
	if !ok {
		return
	}
	limit := limitOf(r, searchLimit, searchMostLimit)
	offset64, _ := number(r.URL.Query().Get("offset"))
	offset := int(min(offset64, 1_000_000))

	entries, total := s.published.Current().Search(query, language, offset, limit)
	var next *int
	if offset+limit < total {
		following := offset + limit
		next = &following
	}

	cached(w, fiveMinutes, struct {
		Query      string              `json:"query"`
		Language   dictionary.Language `json:"language"`
		Total      int                 `json:"total"`
		Limit      int                 `json:"limit"`
		Offset     int                 `json:"offset"`
		NextOffset *int                `json:"next_offset"`
		Results    []apiWord           `json:"results"`
	}{query, language, total, limit, offset, next, s.apiWordsOf(entries)})
}

func (s *Server) apiWord(w http.ResponseWriter, r *http.Request) {
	id, ok := number(chi.URLParam(r, "id"))
	entry := s.published.Current().Find(id)
	if !ok || entry == nil {
		apiError(w, http.StatusNotFound, "Not Found")
		return
	}
	cached(w, oneHour, s.apiWordOf(entry))
}

func (s *Server) apiWords(w http.ResponseWriter, r *http.Request) {
	var ids []int64
	for _, part := range strings.Split(r.URL.Query().Get("ids"), ",") {
		if id, ok := number(strings.TrimSpace(part)); ok && len(ids) < mostIDs {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		apiError(w, http.StatusUnprocessableEntity, "The `ids` parameter is required: a comma-separated list of entry ids.")
		return
	}

	words := s.published.Current()
	found := []apiWord{}
	for _, id := range ids {
		if entry := words.Find(id); entry != nil {
			found = append(found, s.apiWordOf(entry))
		}
	}
	cached(w, oneHour, map[string]any{"results": found})
}

func (s *Server) apiSuggest(w http.ResponseWriter, r *http.Request) {
	query, language, ok := wordQuery(w, r, "language")
	if !ok {
		return
	}
	suggestions := []string{}
	if utf8.RuneCountInString(query) >= 2 {
		suggestions = s.published.Current().Suggest(query, language, limitOf(r, suggestLimit, suggestMostLimit))
	}

	cached(w, fiveMinutes, struct {
		Query       string              `json:"query"`
		Language    dictionary.Language `json:"language"`
		Suggestions []string            `json:"suggestions"`
	}{query, language, suggestions})
}

func (s *Server) apiTranslate(w http.ResponseWriter, r *http.Request) {
	query, from, ok := wordQuery(w, r, "from")
	if !ok {
		return
	}
	to, ok := dictionary.ParseLanguage(r.URL.Query().Get("to"))
	if !ok {
		apiError(w, http.StatusUnprocessableEntity, "The `language` parameter must be `ar`, `ms` or `en`.")
		return
	}
	if from == to {
		apiError(w, http.StatusUnprocessableEntity, "The `from` and `to` languages must be different.")
		return
	}

	type translation struct {
		Text  string  `json:"text"`
		Entry apiWord `json:"entry"`
	}
	translations := []translation{}
	seen := map[string]bool{}
	entries, _ := s.published.Current().Search(query, from, 0, translateLimit*2)
	for _, entry := range entries {
		text := entry.Text(to)
		if key := strings.ToLower(text); text != "" && !seen[key] && len(translations) < translateLimit {
			seen[key] = true
			translations = append(translations, translation{text, s.apiWordOf(entry)})
		}
	}

	cached(w, fiveMinutes, struct {
		Query        string              `json:"query"`
		From         dictionary.Language `json:"from"`
		To           dictionary.Language `json:"to"`
		Translations []translation       `json:"translations"`
	}{query, from, to, translations})
}

func (s *Server) apiSpellcheck(w http.ResponseWriter, r *http.Request) {
	query, language, ok := wordQuery(w, r, "language")
	if !ok {
		return
	}
	words := s.published.Current()
	_, total := words.Search(query, language, 0, 0)
	suggestions := []string{}
	if total == 0 {
		suggestions = words.DidYouMean(query, language, 5)
	}

	cached(w, fiveMinutes, struct {
		Query       string              `json:"query"`
		Language    dictionary.Language `json:"language"`
		Correct     bool                `json:"correct"`
		Suggestions []string            `json:"suggestions"`
	}{query, language, total > 0, suggestions})
}

func (s *Server) apiRandom(w http.ResponseWriter, _ *http.Request) {
	entry := s.published.Current().At(rand.Uint64())
	if entry == nil {
		apiError(w, http.StatusNotFound, "Not Found")
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, s.apiWordOf(entry))
}

func (s *Server) apiStats(w http.ResponseWriter, _ *http.Request) {
	type language struct {
		Code dictionary.Language `json:"code"`
		Name string              `json:"name"`
	}
	cached(w, oneHour, struct {
		Entries    int        `json:"entries"`
		Languages  []language `json:"languages"`
		APIVersion string     `json:"api_version"`
	}{
		s.published.Current().Len(),
		[]language{{dictionary.Arabic, "Arabic"}, {dictionary.Malay, "Malay"}, {dictionary.English, "English"}},
		"1",
	})
}

// apiChanges lists corrections published after the version the caller has, oldest first, so an app can keep its copy
// current.
func (s *Server) apiChanges(w http.ResponseWriter, r *http.Request) {
	after, _ := number(r.URL.Query().Get("after"))
	revisions, hasMore, err := s.corrections.Changes(r.Context(), after, changesPerPage)
	if err != nil {
		logFailure(r, err)
		apiError(w, http.StatusInternalServerError, "Server Error")
		return
	}

	type change struct {
		Version  int64  `json:"version"`
		ID       int64  `json:"id"`
		Arabic   string `json:"arabic"`
		Form     string `json:"form"`
		Malay    string `json:"malay"`
		English  string `json:"english"`
		Hidden   bool   `json:"hidden"`
		Reviewed bool   `json:"reviewed"`
	}
	latest := after
	changes := make([]change, len(revisions))
	for i, revision := range revisions {
		latest = *revision.Version
		changes[i] = change{latest, revision.EntryID, revision.Arabic, revision.Form, revision.Malay, revision.English,
			revision.Hidden, revision.ReviewerID != nil}
	}

	cached(w, oneMinute, struct {
		Version int64    `json:"version"`
		HasMore bool     `json:"has_more"`
		Results []change `json:"results"`
	}{latest, hasMore, changes})
}

// loadSpec reads the API description and puts this site's address in it.
func loadSpec(address string) (map[string]any, error) {
	var spec map[string]any
	if err := json.Unmarshal(openAPI, &spec); err != nil {
		return nil, fmt.Errorf("read openapi.json: %w", err)
	}
	spec["servers"] = []map[string]string{{"url": address, "description": "Production"}}
	return spec, nil
}

func (s *Server) apiSpec(w http.ResponseWriter, _ *http.Request) {
	cached(w, oneHour, s.spec)
}
