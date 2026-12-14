package commands

import (
	"context"
	"encoding/csv"
	"os"
	"strconv"
	"strings"

	"go.laravel.com/console"

	"app/modules/dictionary"
)

// SearchEvalFile is the set of searches and the words that should answer them, chosen by people. Each line is a
// language, a search and the Arabic words, without marks, that are right answers (several written with |).
const SearchEvalFile = "tests/testdata/search-eval.csv"

// EvaluateSearch measures the search against SearchEvalFile: how often a right answer is first, in the first three, and
// the mean reciprocal rank. A change to the search is better when these go up.
type EvaluateSearch struct{}

// Name is what you type to run the command.
func (*EvaluateSearch) Name() string { return "dictionary:search-eval" }

// Description is shown by the list command.
func (*EvaluateSearch) Description() string {
	return "Measure the search against the searches people chose, and list the ones it gets wrong"
}

// Run searches each line and reports.
func (*EvaluateSearch) Run(ctx context.Context, terminal *console.Console) error {
	file, err := os.Open(SearchEvalFile)
	if err != nil {
		return err
	}
	defer file.Close()
	lines, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return err
	}
	words, err := (&dictionary.Published{}).Current(ctx)
	if err != nil {
		return err
	}
	const searched = 10
	first, inThree, reciprocal, asked := 0, 0, 0.0, 0
	for _, line := range lines[1:] {
		language, query := dictionary.Language(line[0]), line[1]
		right := map[string]bool{}
		for _, answer := range strings.Split(line[2], "|") {
			right[dictionary.NormalizeArabic(answer)] = true
		}
		results, _ := words.Grouped(query, language, 0, searched)
		rank := 0
		for position, entry := range results {
			if answersWith(words, entry, right) {
				rank = position + 1
				break
			}
		}
		asked++
		if rank == 1 {
			first++
		}
		if rank >= 1 && rank <= 3 {
			inThree++
		}
		if rank > 0 {
			reciprocal += 1 / float64(rank)
		}
		if rank != 1 {
			shown := []string{}
			for _, entry := range results[:min(3, len(results))] {
				shown = append(shown, entry.Arabic)
			}
			place := "not in the first 10"
			if rank > 0 {
				place = "at " + strconv.Itoa(rank)
			}
			terminal.Infof("  %s %q: right answer %s; first: %s", language, query, place, strings.Join(shown, " | "))
		}
	}
	terminal.Successf("%d searches: right answer first %.0f%%, in the first three %.0f%%, mean reciprocal rank %.2f.",
		asked, percent(first, asked), percent(inThree, asked), reciprocal/float64(max(asked, 1)))
	return nil
}

// answersWith says whether a result, or one of its senses, is written as a right answer.
func answersWith(words *dictionary.Dictionary, entry *dictionary.Entry, right map[string]bool) bool {
	written := []string{entry.Arabic}
	for _, sense := range words.SensesOf(entry.ID) {
		if found := words.Find(sense.ID); found != nil {
			written = append(written, found.Arabic)
		}
	}
	for _, headword := range written {
		for _, part := range strings.FieldsFunc(headword, func(character rune) bool {
			return strings.ContainsRune("،,-()[]", character)
		}) {
			if right[dictionary.NormalizeArabic(strings.TrimSpace(part))] {
				return true
			}
		}
	}
	return false
}
