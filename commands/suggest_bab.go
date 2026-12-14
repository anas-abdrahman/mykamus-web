package commands

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/modules/linguistics/arabic/babguess"
)

// SuggestionsFolder is where the suggestions are written, for a teacher to review. Nothing here reaches visitors.
const SuggestionsFolder = "storage/app/private/sarf"

// SuggestBab suggests the present of the bare triliteral verbs whose entries leave it out, so a teacher can choose.
// It only reads the dictionary.
type SuggestBab struct{}

// Name is what you type to run the command.
func (SuggestBab) Name() string { return "sarf:suggest-bab" }

// Description is shown by the list command.
func (SuggestBab) Description() string {
	return "Suggest the present (bab) of verbs whose entries leave it out, for a teacher to review"
}

// Run reads every headword, writes the suggestions and the suspicious entries as CSV files and says how good the model
// is on the verbs whose present is known.
func (SuggestBab) Run(ctx context.Context, terminal *console.Console) error {
	entries, err := db.Select[babguess.Entry](ctx, `SELECT f.entry_id AS id, f.text AS headword, coalesce(t.text, '') AS malay
FROM lexicon.forms f
JOIN lexicon.entries e ON e.id = f.entry_id AND NOT e.hidden
LEFT JOIN translation.translations t ON t.entry_id = f.entry_id AND t.language_code = 'ms' AND t.position = 0
WHERE f.kind = 'headword'
ORDER BY f.entry_id`)
	if err != nil {
		return err
	}
	report := babguess.Review(entries)

	if err := os.MkdirAll(SuggestionsFolder, 0o755); err != nil {
		return err
	}
	suggestionsFile := filepath.Join(SuggestionsFolder, "bab-cadangan.csv")
	if err := writeSuggestions(suggestionsFile, report.Rows); err != nil {
		return err
	}
	suspiciousFile := filepath.Join(SuggestionsFolder, "bab-perlu-semak.csv")
	if err := writeSuspicious(suspiciousFile, report.Suspicious); err != nil {
		return err
	}

	bySource := map[string]int{}
	for _, row := range report.Rows {
		bySource[row.Source]++
	}
	accuracy := report.Accuracy
	terminal.Infof("Learnt from %d verbs whose present is known.", report.Known)
	terminal.Infof("Model, each known verb hidden in turn: right first %d of %d (%.0f%%), among the first two %d (%.0f%%).",
		accuracy.First, accuracy.Verbs, percent(accuracy.First, accuracy.Verbs),
		accuracy.FirstTwo, percent(accuracy.FirstTwo, accuracy.Verbs))
	terminal.Infof("Confidence, softened by a temperature of %.2f: of the %d first suggestions shown at 80%% or more, %d were right (%.0f%%).",
		accuracy.Temperature, accuracy.Confident, accuracy.ConfidentRight, percent(accuracy.ConfidentRight, accuracy.Confident))
	terminal.Infof("Suggested %d presents: %d found in another entry, %d by the rules, %d by the model.",
		len(report.Rows), bySource[babguess.ByDictionary], bySource[babguess.ByRule], bySource[babguess.ByModel])
	terminal.Successf("Wrote %s and %s (%d entries that break the throat-letter rule).",
		suggestionsFile, suspiciousFile, len(report.Suspicious))
	return nil
}

func percent(part, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return 100 * float64(part) / float64(whole)
}

func writeSuggestions(path string, rows []babguess.Row) error {
	records := [][]string{{"id_entri", "perkataan", "makna", "sumber", "cadangan_1", "keyakinan_1", "cadangan_2", "keyakinan_2"}}
	for _, row := range rows {
		record := []string{fmt.Sprint(row.ID), row.Headword, row.Malay, row.Source}
		for rank := range 2 {
			if rank < len(row.Suggestions) {
				suggestion := row.Suggestions[rank]
				record = append(record, suggestion.Present, fmt.Sprintf("%.0f%%", 100*suggestion.Probability))
			} else {
				record = append(record, "", "")
			}
		}
		records = append(records, record)
	}
	return writeCSV(path, records)
}

func writeSuspicious(path string, entries []babguess.Entry) error {
	records := [][]string{{"id_entri", "perkataan", "makna", "sebab"}}
	for _, entry := range entries {
		records = append(records, []string{fmt.Sprint(entry.ID), entry.Headword, entry.Malay,
			"فَعَلَ يَفْعَلُ tanpa huruf halqi pada 'ain atau lam: mungkin silap dalam kamus"})
	}
	return writeCSV(path, records)
}

func writeCSV(path string, records [][]string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	// A byte order mark lets spreadsheet programs open the Arabic and Malay text as UTF-8.
	if _, err := file.WriteString("\uFEFF"); err != nil {
		file.Close()
		return err
	}
	writer := csv.NewWriter(file)
	if err := writer.WriteAll(records); err != nil {
		file.Close()
		return err
	}
	return file.Close()
}
