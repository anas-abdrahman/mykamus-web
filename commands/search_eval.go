package commands

import (
	"context"
	"encoding/csv"
	"os"
	"regexp"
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
	// The words the dictionary has, to tell a search it ranks wrong from one whose answer it lacks.
	written := map[string]bool{}
	for position := range words.Len() {
		for _, part := range headwordParts(words.At(uint64(position)).Arabic) {
			written[part] = true
		}
	}
	first, inThree, reciprocal, asked := 0, 0, 0.0, 0
	lacking := []string{}
	for _, line := range lines[1:] {
		language, query := dictionary.Language(line[0]), line[1]
		right := map[string]bool{}
		has := false
		for _, answer := range strings.Split(line[2], "|") {
			key := dictionary.NormalizeArabic(answer)
			right[key] = true
			has = has || written[key]
		}
		if !has {
			lacking = append(lacking, string(language)+" "+query+" ("+line[2]+")")
			continue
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
	if len(lacking) > 0 {
		terminal.Infof("The dictionary has no right answer for %d searches: %s", len(lacking), strings.Join(lacking, "; "))
	}
	terminal.Successf("%d searches: right answer first %.0f%%, in the first three %.0f%%, mean reciprocal rank %.2f.",
		asked, percent(first, asked), percent(inThree, asked), reciprocal/float64(max(asked, 1)))
	return nil
}

// pluralNote starts a note of the plural after a headword: بَحْر ج: أَبْحُر.
var pluralNote = regexp.MustCompile(`\s(ج|جـ|ج\.|جمع)\s*:.*$`)

// headwordParts are the words a headword is written as, as compared: each spelling, the past before its present,
// without a note of the plural or the article (الشَّمْس is شَمْس).
func headwordParts(headword string) []string {
	parts := []string{}
	for _, part := range strings.FieldsFunc(pluralNote.ReplaceAllString(headword, ""), func(character rune) bool {
		return strings.ContainsRune("،,-()[]", character)
	}) {
		key := dictionary.NormalizeArabic(strings.TrimSpace(part))
		if rest, found := strings.CutPrefix(key, "ال"); found && len([]rune(rest)) > 1 {
			key = rest
		}
		if key != "" {
			parts = append(parts, key)
		}
	}
	return parts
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
		for _, part := range headwordParts(headword) {
			if right[part] {
				return true
			}
		}
	}
	return false
}
