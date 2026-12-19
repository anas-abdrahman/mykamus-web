package admin

import (
	"slices"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/modules/dictionary"
	"app/modules/dictionary/editorial"
	"app/modules/linguistics/arabic/tasrifcheck"
	"app/services"
)

const problemLinesPerPage = 50

type problemLine struct {
	ID       int64  `json:"id"`
	Arabic   string `json:"arabic"`
	Malay    string `json:"malay"`
	Reason   string `json:"reason"`
	HasDraft bool   `json:"has_draft"`
}

// TasrifProblems lists the entries whose verb the rules of sarf refuse because of how the entry is written, by kind,
// so an admin can open each one and correct it.
func TasrifProblems(r *web.Request) *web.Response {
	kind := r.URL.Query().Get("kind")
	if !slices.Contains(tasrifcheck.Kinds, kind) {
		kind = tasrifcheck.Kinds[0]
	}
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	problems := services.From(r).TasrifProblems.Problems(words, func() []tasrifcheck.Entry {
		entries := make([]tasrifcheck.Entry, 0, words.Len())
		for position := range words.Len() {
			entry := words.At(uint64(position))
			entries = append(entries, tasrifcheck.Entry{ID: entry.ID, Headword: entry.Arabic, Malay: entry.Malay})
		}
		return entries
	})
	withDrafts, err := editorial.EntriesWithDrafts(r)
	if err != nil {
		return web.Fail(err)
	}

	counts := map[string]int{}
	chosen := []tasrifcheck.Problem{}
	for _, problem := range problems {
		counts[problem.Kind]++
		if problem.Kind == kind {
			chosen = append(chosen, problem)
		}
	}
	lastPage := max(1, (len(chosen)+problemLinesPerPage-1)/problemLinesPerPage)
	number, _ := dictionary.Number(r.URL.Query().Get("page"))
	page := int(min(max(number, 1), int64(lastPage)))
	start := min((page-1)*problemLinesPerPage, len(chosen))

	lines := []problemLine{}
	for _, problem := range chosen[start:min(start+problemLinesPerPage, len(chosen))] {
		lines = append(lines, problemLine{problem.ID, problem.Headword, problem.Malay, problem.Reason, withDrafts[problem.ID]})
	}
	head.Merge(r, head.Head{Title: "Tasrif problems"})
	return inertia.Render("admin/TasrifProblems", inertia.Props{
		"kind": kind, "kinds": tasrifcheck.Kinds, "counts": counts, "lines": lines, "page": page, "last_page": lastPage,
	})
}
