package admin

import (
	"context"
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/auth"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/database/queries"
	"app/database/repository"
	"app/models"
	"app/modules/dictionary"
	"app/services"
)

const (
	problemsPerPage = 50
	mostReports     = 100
)

// overview is the state of the dictionary at a glance.
type overview struct {
	Entries  int                        `json:"entries"`
	Reports  int                        `json:"reports"`
	Problems map[dictionary.Problem]int `json:"problems"`
}

func overviewOf(ctx context.Context) (overview, error) {
	words, err := services.From(ctx).Dictionary.Current(ctx)
	if err != nil {
		return overview{}, err
	}
	reports, err := repository.Queries(ctx).CountOpenReports(ctx)
	if err != nil {
		return overview{}, err
	}

	counts := map[dictionary.Problem]int{}
	for problem, entries := range words.Check() {
		counts[problem] = len(entries)
	}
	return overview{Entries: words.Len(), Reports: int(reports), Problems: counts}, nil
}

// Quality lists the entries with one kind of problem, for a person to look at.
func Quality(r *web.Request) *web.Response {
	problem := dictionary.Problem(r.URL.Query().Get("problem"))
	if !slices.Contains(dictionary.Problems, problem) {
		problem = dictionary.Problems[0]
	}
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	found := words.Check()

	counts := map[dictionary.Problem]int{}
	for kind, entries := range found {
		counts[kind] = len(entries)
	}
	total := len(found[problem])
	lastPage := max(1, (total+problemsPerPage-1)/problemsPerPage)
	number, _ := dictionary.Number(r.URL.Query().Get("page"))
	page := int(min(max(number, 1), int64(lastPage)))
	start := min((page-1)*problemsPerPage, total)

	results := []result{}
	for _, entry := range found[problem][start:min(start+problemsPerPage, total)] {
		results = append(results, result{entry.ID, entry.Arabic, entry.Malay, entry.English})
	}

	head.Merge(r, head.Head{Title: "Semakan data"})

	return inertia.Render("admin/Quality", inertia.Props{
		"problem":   problem,
		"kinds":     dictionary.Problems,
		"counts":    counts,
		"results":   results,
		"page":      page,
		"last_page": lastPage,
	})
}

// Reports lists what visitors say is wrong.
func Reports(r *web.Request) *web.Response {
	rows, err := repository.Queries(r).ListOpenReports(r, mostReports)
	if err != nil {
		return web.Fail(err)
	}
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}

	type line struct {
		models.Report
		Arabic string `json:"arabic"`
		Malay  string `json:"malay"`
	}
	reports := repository.Reports(rows)
	lines := make([]line, len(reports))
	for i, report := range reports {
		lines[i] = line{Report: report}
		if entry := words.Find(report.EntryID); entry != nil {
			lines[i].Arabic, lines[i].Malay = entry.Arabic, entry.Malay
		}
	}

	head.Merge(r, head.Head{Title: "Laporan pelawat"})

	return inertia.Render("admin/Reports", inertia.Props{"reports": lines})
}

// ResolveReport takes a report off the list once someone has dealt with it.
func ResolveReport(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ReviewDictionary()); err != nil {
		return web.Fail(err)
	}
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	changed, err := repository.Queries(r).ResolveReport(r, queries.ResolveReportParams{
		ID: id, ResolvedBy: repository.ID(models.CurrentUser(r).ID),
	})
	if err != nil {
		return web.Fail(err)
	}
	if changed == 0 {
		return web.Abort(http.StatusNotFound)
	}
	inertia.Flash(r, "toast", "Laporan "+strconv.FormatInt(id, 10)+" ditanda selesai.")
	return web.Back()
}
