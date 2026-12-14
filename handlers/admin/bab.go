package admin

import (
	"errors"
	"net/http"
	"slices"
	"sort"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/modules/dictionary"
	"app/modules/dictionary/editorial"
	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/babguess"
	"app/services"
)

const babLinesPerPage = 30

// babSources are where a suggestion comes from, in the order the tabs are shown: found in the dictionary first, as
// it is nearly certain, then the rules, then the model.
var babSources = []string{babguess.ByDictionary, babguess.ByRule, babguess.ByModel}

// vowelNames name the vowel of a present for the page and the form.
var vowelNames = map[rune]string{arabic.Damma: "damma", arabic.Kasra: "kasra", arabic.Fatha: "fatha"}

type babChoice struct {
	Vowel       string `json:"vowel"`
	Present     string `json:"present"`
	Probability int    `json:"probability"`
}

type babLine struct {
	ID       int64       `json:"id"`
	Arabic   string      `json:"arabic"`
	Malay    string      `json:"malay"`
	Choices  []babChoice `json:"choices"`
	HasDraft bool        `json:"has_draft"`
}

type babEntry struct {
	ID     int64  `json:"id"`
	Arabic string `json:"arabic"`
	Malay  string `json:"malay"`
}

// entriesOf lists every entry of the dictionary for babguess.
func entriesOf(words *dictionary.Dictionary) []babguess.Entry {
	entries := make([]babguess.Entry, 0, words.Len())
	for position := range words.Len() {
		entry := words.At(uint64(position))
		entries = append(entries, babguess.Entry{ID: entry.ID, Headword: entry.Arabic, Malay: entry.Malay})
	}
	return entries
}

// BabReview lists the verbs whose entries give their past alone, with the presents suggested for them, so an admin
// can choose the right one.
func BabReview(r *web.Request) *web.Response {
	source := r.URL.Query().Get("source")
	if !slices.Contains(babSources, source) {
		source = babSources[0]
	}
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	report := services.From(r).BabReviews.Review(words, func() []babguess.Entry { return entriesOf(words) })
	withDrafts, err := editorial.EntriesWithDrafts(r)
	if err != nil {
		return web.Fail(err)
	}

	counts := map[string]int{}
	rows := []babguess.Row{}
	for _, row := range report.Rows {
		counts[row.Source]++
		if row.Source == source {
			rows = append(rows, row)
		}
	}
	// The surest first: a teacher can go quickly through those and spend time on the doubtful ones.
	sort.SliceStable(rows, func(first, second int) bool {
		return rows[first].Suggestions[0].Probability > rows[second].Suggestions[0].Probability
	})

	lastPage := max(1, (len(rows)+babLinesPerPage-1)/babLinesPerPage)
	number, _ := dictionary.Number(r.URL.Query().Get("page"))
	page := int(min(max(number, 1), int64(lastPage)))
	start := min((page-1)*babLinesPerPage, len(rows))

	lines := []babLine{}
	for _, row := range rows[start:min(start+babLinesPerPage, len(rows))] {
		choices := []babChoice{}
		for _, suggestion := range row.Suggestions {
			choices = append(choices, babChoice{
				Vowel: vowelNames[suggestion.PresentVowel], Present: suggestion.Present,
				Probability: int(100*suggestion.Probability + 0.5),
			})
		}
		lines = append(lines, babLine{row.ID, row.Headword, row.Malay, choices, withDrafts[row.ID]})
	}
	suspicious := []babEntry{}
	for _, entry := range report.Suspicious {
		suspicious = append(suspicious, babEntry{entry.ID, entry.Headword, entry.Malay})
	}

	head.Merge(r, head.Head{Title: "Semakan bab"})
	return inertia.Render("admin/Bab", inertia.Props{
		"source": source, "sources": babSources, "counts": counts, "lines": lines, "page": page, "last_page": lastPage,
		"suspicious": suspicious,
		"accuracy": map[string]int{
			"verbs": report.Accuracy.Verbs, "first": report.Accuracy.First, "first_two": report.Accuracy.FirstTwo,
			"confident": report.Accuracy.Confident, "confident_right": report.Accuracy.ConfidentRight,
		},
	})
}

// BabChoice is the present an admin chose for an entry.
type BabChoice struct {
	Vowel   string `json:"vowel"`
	Publish bool   `json:"publish"`
}

// Rules says what the form must hold.
func (f *BabChoice) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Vowel, rule.Required, rule.In("damma", "kasra", "fatha")))
}

// ChooseBab writes the chosen present into the entry as a draft, or publishes it when asked.
func ChooseBab(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditDictionary()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	form, err := r.Validate[BabChoice]()
	if err != nil {
		return web.Fail(err)
	}
	var vowel rune
	for candidate, name := range vowelNames {
		if name == form.Vowel {
			vowel = candidate
		}
	}
	headword, err := editorial.ChoosePresent(r, *models.CurrentUser(r), id, vowel, form.Publish)
	switch {
	case errors.Is(err, editorial.ErrHasPresent), errors.Is(err, editorial.ErrNotAllowed), errors.Is(err, editorial.ErrHasDraft):
		inertia.Flash(r, "toast", err.Error())
		return web.Back()
	case err != nil:
		return web.Fail(err)
	}
	if form.Publish {
		inertia.Flash(r, "toast", "Diterbitkan: "+headword)
	} else {
		inertia.Flash(r, "toast", "Draf disimpan: "+headword+". Buka entri untuk menyemak dan menerbitkan.")
	}
	return web.Back()
}
