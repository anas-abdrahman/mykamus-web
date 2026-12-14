// Package api is the public, key-less JSON API (/api/v1). openapi.json describes it for developers.
package api

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"
	"unicode/utf8"

	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/database/queries"
	"app/database/repository"
	"app/handlers/words"
	"app/modules/dictionary"
	"app/modules/linguistics/arabic/wordforms"
	"app/services"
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

// word is an entry as the API returns it: the dictionary fields plus the address of its page.
type word struct {
	*dictionary.Entry
	URL string `json:"url"`
}

// site is what a request needs to answer: the dictionary and the address of this site.
type site struct {
	words *dictionary.Dictionary
	url   string
}

func load(r *web.Request) (site, *web.Response) {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return site{}, web.Fail(err)
	}
	return site{words, config.From(r).App.URL}, nil
}

func (s site) wordOf(entry *dictionary.Entry) word {
	return word{Entry: entry, URL: s.url + "/word/" + entry.Slug}
}

func (s site) wordsOf(entries []*dictionary.Entry) []word {
	words := make([]word, len(entries))
	for i, entry := range entries {
		words[i] = s.wordOf(entry)
	}
	return words
}

func failure(status int, message string) *web.Response {
	return web.JSON(map[string]string{"message": message}).WithStatus(status)
}

func cached(seconds int, body any) *web.Response {
	return web.JSON(body).WithHeader("Cache-Control", fmt.Sprintf("public, max-age=%d", seconds))
}

// wordQuery reads the required "query" and its language, guessed from the script when not said.
func wordQuery(r *web.Request, languageParameter string) (string, dictionary.Language, *web.Response) {
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	if query == "" {
		return "", "", failure(http.StatusUnprocessableEntity, "The `query` parameter is required.")
	}

	if !r.URL.Query().Has(languageParameter) {
		return query, dictionary.ChosenLanguage(query, ""), nil
	}
	language, ok := dictionary.ParseLanguage(r.URL.Query().Get(languageParameter))
	if !ok {
		return "", "", badLanguage()
	}
	return query, language, nil
}

func badLanguage() *web.Response {
	return failure(http.StatusUnprocessableEntity, "The `language` parameter must be `ar`, `ms` or `en`.")
}

// limitOf keeps the "limit" parameter between 1 and most.
func limitOf(r *web.Request, fallback, most int) int {
	limit, ok := dictionary.Number(r.URL.Query().Get("limit"))
	if !ok {
		return fallback
	}
	return int(min(max(limit, 1), int64(most)))
}

// Search returns one page of matching words.
func Search(r *web.Request) *web.Response {
	s, failed := load(r)
	if failed != nil {
		return failed
	}
	query, language, failed := wordQuery(r, "language")
	if failed != nil {
		return failed
	}
	limit := limitOf(r, searchLimit, searchMostLimit)
	offset64, _ := dictionary.Number(r.URL.Query().Get("offset"))
	offset := int(min(offset64, 1_000_000))

	// With group=1, a phrase whose word was found too is left out of the list, and each word brings its first phrases,
	// as the web's results show them. Without it the list is as it always was, for the apps that read it.
	grouped := r.URL.Query().Get("group") == "1"
	entries, total := s.words.Search(query, language, offset, limit)
	if grouped {
		entries, total = s.words.Grouped(query, language, offset, limit)
	}
	var next *int
	if offset+limit < total {
		following := offset + limit
		next = &following
	}

	answer := struct {
		Query      string              `json:"query"`
		Language   dictionary.Language `json:"language"`
		Total      int                 `json:"total"`
		Limit      int                 `json:"limit"`
		Offset     int                 `json:"offset"`
		NextOffset *int                `json:"next_offset"`
		Results    []word              `json:"results"`
		Examples   map[int64]examples  `json:"examples,omitempty"`
		// Relevance is, for a grouped search, how near each result is to the search, in percent.
		Relevance map[int64]dictionary.Match `json:"relevance,omitempty"`
		// Similar are, for a grouped search, the meanings the dictionary gives together with the one searched.
		Similar []dictionary.Synonym `json:"similar,omitempty"`
	}{query, language, total, limit, offset, next, s.wordsOf(entries), nil, nil, nil}
	if grouped {
		answer.Similar = s.words.Synonyms(query, language)
		answer.Relevance = s.words.Relevance(entries, query, language)
		answer.Examples = map[int64]examples{}
		for id, found := range s.words.ExamplesOf(entries, query, language, examplesShown) {
			answer.Examples[id] = examples{found.Total, s.wordsOf(found.Items)}
		}
	}
	return cached(fiveMinutes, answer)
}

// examplesShown is how many phrases a grouped result brings under its word.
const examplesShown = 2

// examples are the first phrases of a word and how many it has.
type examples struct {
	Total int    `json:"total"`
	Items []word `json:"items"`
}

// Word returns one entry by its id.
func Word(r *web.Request) *web.Response {
	s, failed := load(r)
	if failed != nil {
		return failed
	}
	id, ok := dictionary.Number(r.PathValue("id"))
	entry := s.words.Find(id)
	if !ok || entry == nil {
		return failure(http.StatusNotFound, "Not Found")
	}
	return cached(oneHour, s.wordOf(entry))
}

// Tasrif conjugates one word, by the rules of sarf, when it is a verb they cover and tasrif is switched on. No teacher
// has checked the tables yet, which the answer says so an app can say it too.
func Tasrif(r *web.Request) *web.Response {
	s, failed := load(r)
	if failed != nil {
		return failed
	}
	id, ok := dictionary.Number(r.PathValue("id"))
	entry := s.words.Find(id)
	if !ok || entry == nil {
		return failure(http.StatusNotFound, "Not Found")
	}
	table := words.Tasrif(r, entry)
	if table == nil {
		return failure(http.StatusNotFound, "No tasrif for this word")
	}
	return cached(oneHour, map[string]any{"word": s.wordOf(entry), "checked_by_teacher": false, "tasrif": table})
}

// mostWordForms is the most verbs one written form is answered with.
const mostWordForms = 12

// WordForms finds the verbs a written form comes from: تَعَلَّمْتُمْ is the past of تَعَلَّمَ for أَنْتُمْ. It answers 404 while
// tasrif is switched off, as the tables it reads from are not checked by a teacher yet.
func WordForms(r *web.Request) *web.Response {
	if !services.From(r).Tasrif {
		return failure(http.StatusNotFound, "Not Found")
	}
	s, failed := load(r)
	if failed != nil {
		return failed
	}
	query := strings.TrimSpace(r.URL.Query().Get("query"))
	if query == "" || utf8.RuneCountInString(query) > 40 {
		return failure(http.StatusUnprocessableEntity, "Write one Arabic word of at most 40 letters in query.")
	}
	index := services.From(r).WordForms.Index(s.words, func() []wordforms.Entry { return words.FormEntries(s.words) })
	type result struct {
		wordforms.Match
		Word word `json:"word"`
	}
	results := []result{}
	for _, match := range index.Find(query, mostWordForms) {
		if entry := s.words.Find(match.EntryID); entry != nil {
			results = append(results, result{match, s.wordOf(entry)})
		}
	}
	return cached(oneHour, map[string]any{"query": query, "checked_by_teacher": false, "results": results})
}

// Related lists the words verified as synonym, feminine form, plural and so on of one word.
func Related(r *web.Request) *web.Response {
	s, failed := load(r)
	if failed != nil {
		return failed
	}
	id, ok := dictionary.Number(r.PathValue("id"))
	if !ok || s.words.Find(id) == nil {
		return failure(http.StatusNotFound, "Not Found")
	}
	related, err := words.Related(r, s.words, id)
	if err != nil {
		return web.Fail(err)
	}

	type relatedWord struct {
		Relation string `json:"relation"`
		Word     word   `json:"word"`
	}
	results := make([]relatedWord, len(related))
	for i, one := range related {
		results[i] = relatedWord{one.Relation, s.wordOf(one.Word)}
	}
	body := map[string]any{"results": results}
	// Where to suggest a correction, only while the community takes them; the Android app shows its button by this.
	if services.From(r).Community {
		body["suggest_url"] = fmt.Sprintf("%s/community/words/%d/suggest", s.url, id)
	}
	return cached(fiveMinutes, body)
}

// Words returns several entries by their ids.
func Words(r *web.Request) *web.Response {
	s, failed := load(r)
	if failed != nil {
		return failed
	}
	var ids []int64
	for part := range strings.SplitSeq(r.URL.Query().Get("ids"), ",") {
		if id, ok := dictionary.Number(strings.TrimSpace(part)); ok && len(ids) < mostIDs {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return failure(http.StatusUnprocessableEntity, "The `ids` parameter is required: a comma-separated list of entry ids.")
	}

	found := []word{}
	for _, id := range ids {
		if entry := s.words.Find(id); entry != nil {
			found = append(found, s.wordOf(entry))
		}
	}
	return cached(oneHour, map[string]any{"results": found})
}

// Suggest completes the beginning of a word.
func Suggest(r *web.Request) *web.Response {
	s, failed := load(r)
	if failed != nil {
		return failed
	}
	query, language, failed := wordQuery(r, "language")
	if failed != nil {
		return failed
	}
	suggestions := []string{}
	if utf8.RuneCountInString(query) >= 2 {
		suggestions = s.words.Suggest(query, language, limitOf(r, suggestLimit, suggestMostLimit))
	}

	return cached(fiveMinutes, struct {
		Query       string              `json:"query"`
		Language    dictionary.Language `json:"language"`
		Suggestions []string            `json:"suggestions"`
	}{query, language, suggestions})
}

// Translate gives a word in another language.
func Translate(r *web.Request) *web.Response {
	s, failed := load(r)
	if failed != nil {
		return failed
	}
	query, from, failed := wordQuery(r, "from")
	if failed != nil {
		return failed
	}
	to, ok := dictionary.ParseLanguage(r.URL.Query().Get("to"))
	if !ok {
		return badLanguage()
	}
	if from == to {
		return failure(http.StatusUnprocessableEntity, "The `from` and `to` languages must be different.")
	}

	type translation struct {
		Text  string `json:"text"`
		Entry word   `json:"entry"`
	}
	translations := []translation{}
	seen := map[string]bool{}
	entries, _ := s.words.Search(query, from, 0, translateLimit*2)
	for _, entry := range entries {
		text := entry.Text(to)
		if key := strings.ToLower(text); text != "" && !seen[key] && len(translations) < translateLimit {
			seen[key] = true
			translations = append(translations, translation{text, s.wordOf(entry)})
		}
	}

	return cached(fiveMinutes, struct {
		Query        string              `json:"query"`
		From         dictionary.Language `json:"from"`
		To           dictionary.Language `json:"to"`
		Translations []translation       `json:"translations"`
	}{query, from, to, translations})
}

// Spellcheck says whether a word exists and what was probably meant.
func Spellcheck(r *web.Request) *web.Response {
	s, failed := load(r)
	if failed != nil {
		return failed
	}
	query, language, failed := wordQuery(r, "language")
	if failed != nil {
		return failed
	}
	_, total := s.words.Search(query, language, 0, 0)
	suggestions := []string{}
	if total == 0 {
		suggestions = s.words.DidYouMean(query, language, 5)
	}

	return cached(fiveMinutes, struct {
		Query       string              `json:"query"`
		Language    dictionary.Language `json:"language"`
		Correct     bool                `json:"correct"`
		Suggestions []string            `json:"suggestions"`
	}{query, language, total > 0, suggestions})
}

// Random returns a different word every time.
func Random(r *web.Request) *web.Response {
	s, failed := load(r)
	if failed != nil {
		return failed
	}
	entry := s.words.At(rand.Uint64())
	if entry == nil {
		return failure(http.StatusNotFound, "Not Found")
	}
	return web.JSON(s.wordOf(entry)).WithHeader("Cache-Control", "no-store")
}

// Stats describes the dictionary.
func Stats(r *web.Request) *web.Response {
	s, failed := load(r)
	if failed != nil {
		return failed
	}
	type language struct {
		Code dictionary.Language `json:"code"`
		Name string              `json:"name"`
	}
	return cached(oneHour, struct {
		Entries    int        `json:"entries"`
		Languages  []language `json:"languages"`
		APIVersion string     `json:"api_version"`
	}{
		s.words.Len(),
		[]language{{dictionary.Arabic, "Arabic"}, {dictionary.Malay, "Malay"}, {dictionary.English, "English"}},
		"1",
	})
}

// Changes lists corrections published after the version the caller has, oldest first, so an app can keep its copy
// current.
func Changes(r *web.Request) *web.Response {
	after, _ := dictionary.Number(r.URL.Query().Get("after"))
	rows, err := repository.Queries(r).ListChanges(r, queries.ListChangesParams{After: after, Most: changesPerPage + 1})
	if err != nil {
		return web.Fail(err)
	}
	revisions, err := repository.Revisions(rows)
	if err != nil {
		return web.Fail(err)
	}
	hasMore := len(revisions) > changesPerPage
	revisions = revisions[:min(len(revisions), changesPerPage)]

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
		content := revision.Content
		changes[i] = change{latest, revision.EntryID, content.Arabic, content.Form, content.Malay, content.English,
			content.Hidden, revision.ReviewerID != nil}
	}

	return cached(oneMinute, struct {
		Version int64    `json:"version"`
		HasMore bool     `json:"has_more"`
		Results []change `json:"results"`
	}{latest, hasMore, changes})
}

// Specification is the API description with this site's address in it.
func Specification(url string) (map[string]any, error) {
	var spec map[string]any
	if err := json.Unmarshal(openAPI, &spec); err != nil {
		return nil, fmt.Errorf("read openapi.json: %w", err)
	}
	spec["servers"] = []map[string]string{{"url": url, "description": "Production"}}
	return spec, nil
}

// OpenAPI serves the description.
func OpenAPI(r *web.Request) *web.Response {
	spec, err := Specification(config.From(r).App.URL)
	if err != nil {
		return web.Fail(err)
	}
	return cached(oneHour, spec)
}
