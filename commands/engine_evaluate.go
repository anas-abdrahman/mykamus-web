package commands

import (
	"cmp"
	"context"
	"maps"
	"slices"
	"strings"

	"go.laravel.com/console"

	"app/models"
	"app/modules/dictionary"
	"app/modules/linguistics/arabic/balaghah"
	"app/modules/linguistics/arabic/nahwu"
	"app/modules/linguistics/arabic/sarf"
	"app/modules/linguistics/arabic/wordforms"
	"app/modules/linguistics/engine"
	"app/modules/linguistics/evaluation"
)

// EvaluateEngines measures the language engines against their gold sets, the answers teachers have checked.
type EvaluateEngines struct{}

// Name is what you type to run the command.
func (*EvaluateEngines) Name() string { return "engine:evaluate" }

// Description is shown by the list command.
func (*EvaluateEngines) Description() string {
	return "Measure the language engines against their gold sets, and list the answers they get wrong"
}

// Run measures each engine that has a gold set and reports.
func (*EvaluateEngines) Run(ctx context.Context, terminal *console.Console) error {
	words, err := (&dictionary.Published{}).Current(ctx)
	if err != nil {
		return err
	}
	verbs := wordforms.Build(words.FormEntries())
	engines := map[engine.Name][]engine.Engine{
		engine.Sarf:       {sarf.Engine{}},
		engine.Nahwu:      {nahwu.New(verbs)},
		engine.Balaghah:   {balaghah.New(verbs)},
		engine.Morphology: {words.Morphology(models.LanguageMalay), words.Morphology(models.LanguageEnglish)},
		engine.Spelling:   {words.Spelling(models.LanguageMalay), words.Spelling(models.LanguageEnglish)},
		engine.Syntax:     {words.Syntax(models.LanguageMalay), words.Syntax(models.LanguageEnglish)},
	}
	for _, name := range []engine.Name{engine.Sarf, engine.Nahwu, engine.Balaghah, engine.Morphology, engine.Spelling,
		engine.Syntax} {
		cases, err := evaluation.Gold(name)
		if err != nil {
			return err
		}
		answer := evaluation.Answer(engines[name]...)
		readings, flags := []evaluation.Case{}, []evaluation.Case{}
		for _, checked := range cases {
			if checked.Feature == engine.FeatureMistake {
				flags = append(flags, checked)
			} else {
				readings = append(readings, checked)
			}
		}
		if len(flags) > 0 {
			checks := evaluation.CheckFlags(flags, answer, engine.HasMistake)
			terminal.Successf("%s mistakes: %d flagged, %d right, of %d; precision %.0f%%, recall %.0f%%, ready: %t.", name,
				checks.Flagged, checks.FlaggedRight, checks.Mistakes, 100*checks.Precision(), 100*checks.Recall(), checks.Ready())
		}
		score := evaluation.Measure(readings, answer)
		for _, miss := range score.Misses {
			terminal.Infof("  %s %s %s: %s, want %s", miss.Language, miss.Input, miss.Feature, miss.Got, miss.Want)
		}
		terminal.Successf("%s: %d answers, %d right (%.0f%%).", name, score.Total, score.Right, percent(score.Right, score.Total))
	}
	reportMistakesOfMeanings(terminal, words, engine.Spelling, words.Spelling)
	reportMistakesOfMeanings(terminal, words, engine.Syntax, words.Syntax)
	return nil
}

// meaningSamples is how many of the mistakes an engine finds in the dictionary's own meanings are listed.
const meaningSamples = 40

// reportMistakesOfMeanings runs an engine over the dictionary's own Malay and English meanings and lists what it
// flags: each is a slip of the dictionary to correct, or a part the engine flags wrongly, which a teacher should see
// before the engine's corrections reach learners.
func reportMistakesOfMeanings(terminal *console.Console, words *dictionary.Dictionary, name engine.Name,
	engineOf func(models.Language) engine.Engine) {
	for _, language := range []models.Language{models.LanguageMalay, models.LanguageEnglish} {
		checker := engineOf(language)
		counts := map[string]int{}
		for position := range words.Len() {
			entry := words.At(uint64(position))
			meanings := entry.Malay
			if language == models.LanguageEnglish {
				meanings = entry.English
			}
			for _, finding := range checker.Analyze(meanings).Findings {
				if finding.Kind == engine.KindMistake {
					found := engine.TextOf(meanings, finding.Span) + " → " + finding.Suggestion
					counts[found+" ("+string(finding.Rule)+")"]++
				}
			}
		}
		flagged := slices.SortedFunc(maps.Keys(counts), func(one, other string) int {
			return cmp.Or(counts[other]-counts[one], strings.Compare(one, other))
		})
		total := 0
		for _, count := range counts {
			total += count
		}
		terminal.Successf("%s of the dictionary's %s meanings: %d flagged, %d different.", name, language, total,
			len(flagged))
		for _, found := range flagged[:min(meaningSamples, len(flagged))] {
			terminal.Infof("  %d× %s", counts[found], found)
		}
	}
}
