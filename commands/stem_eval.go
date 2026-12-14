package commands

import (
	"context"
	"encoding/csv"
	"os"

	"go.laravel.com/console"

	"app/modules/dictionary"
)

// StemEvalFile pairs Malay and English words with the root a reader would name, and words that must stay as they are
// (menteri is not teri, kepala is not pala).
const StemEvalFile = "tests/testdata/stem-eval.csv"

// EvaluateStems measures the roots found from this dictionary's meanings against StemEvalFile.
type EvaluateStems struct{}

// Name is what you type to run the command.
func (*EvaluateStems) Name() string { return "dictionary:stem-eval" }

// Description is shown by the list command.
func (*EvaluateStems) Description() string {
	return "Measure the Malay and English roots against the words people chose, and list the ones they get wrong"
}

// Run finds the root of each word and reports.
func (*EvaluateStems) Run(ctx context.Context, terminal *console.Console) error {
	file, err := os.Open(StemEvalFile)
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
	right := 0
	for _, line := range lines[1:] {
		language, word, want := dictionary.Language(line[0]), line[1], line[2]
		if got := words.Root(word, language); got == want {
			right++
		} else {
			terminal.Infof("  %s %s: %s, want %s", language, word, got, want)
		}
	}
	terminal.Successf("%d words: %d right (%.0f%%).", len(lines)-1, right, percent(right, len(lines)-1))
	return nil
}
