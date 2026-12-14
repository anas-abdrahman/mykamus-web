package babguess

import (
	"errors"
	"strings"

	"app/modules/linguistics/arabic/sarf"
)

// ByDictionary says the present was found in another entry of the dictionary with the same past.
const ByDictionary = "kamus"

// Entry is a dictionary headword with its Malay meaning.
type Entry struct {
	ID       int64
	Headword string
	Malay    string
}

// Row is a headword without its present, and the presents suggested for it, most likely first.
type Row struct {
	Entry
	Source      string
	Suggestions []Suggestion
}

// Report is what Review found.
type Report struct {
	// Known is how many bare triliteral verbs gave their present, and so taught the model.
	Known int
	// Rows are the verbs without a present, with suggestions.
	Rows []Row
	// Suspicious are entries that give فَعَلَ يَفْعَلُ without a throat letter: probably a slip in the dictionary.
	Suspicious []Entry
	// Accuracy is the model measured on the known verbs, each hidden in turn.
	Accuracy Accuracy
}

// Review reads the whole dictionary: it learns from the bare triliteral verbs that give their present and suggests a
// present for those that do not. A past found in another entry with its present takes that present; otherwise the
// rules and then the model rank the possible ones.
func Review(entries []Entry) Report {
	report := Report{}
	examples := []Example{}
	foundPresents := map[string]Suggestion{}
	for _, entry := range entries {
		verb, err := sarf.Parse(entry.Headword)
		if err != nil || verb.Form != 1 {
			continue
		}
		pastText := strings.TrimSpace(strings.Split(entry.Headword, " - ")[0])
		examples = append(examples, Example{verb, pastText})
		if table, err := sarf.Conjugate(verb); err == nil {
			foundPresents[sarf.WritingKey(pastText)] = Suggestion{
				Present: table.Present[0].Text, PresentVowel: verb.PresentVowel, Probability: 1, Reason: ByDictionary, Verb: verb,
			}
		}
		if BreaksTheThroatRule(verb) {
			report.Suspicious = append(report.Suspicious, entry)
		}
	}
	report.Known = len(examples)
	report.Accuracy = Evaluate(examples)
	model := Train(examples)
	model.temperature = report.Accuracy.Temperature

	for _, entry := range entries {
		if _, err := sarf.Parse(entry.Headword); !errors.Is(err, sarf.ErrNoPresent) {
			continue
		}
		pastText := strings.TrimSpace(entry.Headword)
		verb, err := sarf.ReadPast(pastText)
		if err != nil {
			continue
		}
		if found, ok := foundPresents[sarf.WritingKey(pastText)]; ok {
			report.Rows = append(report.Rows, Row{entry, ByDictionary, []Suggestion{found}})
			continue
		}
		suggestions := model.Suggest(verb, pastText)
		if len(suggestions) == 0 {
			continue
		}
		report.Rows = append(report.Rows, Row{entry, suggestions[0].Reason, suggestions})
	}
	return report
}
