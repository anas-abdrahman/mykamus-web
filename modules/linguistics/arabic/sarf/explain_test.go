package sarf

import (
	"fmt"
	"slices"
	"testing"

	"app/modules/linguistics/arabic"
)

// allForms lists every form written in a table.
func allForms(table Table) []string {
	forms := []string{table.Active, table.Passive, table.Noun, table.Place, table.MimiMasdar, table.Instance,
		table.Manner, table.Elative}
	for _, cells := range [][]Cell{table.Past, table.Present, table.Imperative, table.Subjunctive, table.Jussive,
		table.PassivePast, table.PassivePresent, table.Emphatic.Present, table.Emphatic.PresentLight,
		table.Emphatic.Imperative, table.Emphatic.ImperativeLight} {
		for _, cell := range cells {
			forms = append(forms, cell.Text)
		}
	}
	return forms
}

// Every example a note gives is a form of the verb's own table, so what a note says can be seen above it.
func TestNotesShowFormsOfTheirOwnTable(t *testing.T) {
	headwords := []string{}
	for _, list := range [][]golden{goldens, weakGoldens, weakDerivedGoldens, mudaafGoldens, lafifGoldens,
		quadriliteralGoldens, assimilationGoldens, irregularGoldens} {
		for _, expected := range list {
			headwords = append(headwords, expected.headword)
		}
	}
	for _, headword := range headwords {
		verb, err := Parse(headword)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		table, _ := Conjugate(verb)
		if len(table.Notes) < 4 {
			t.Errorf("%s: only %d notes", headword, len(table.Notes))
		}
		forms := allForms(table)
		for _, note := range table.Notes {
			if note.Rule == "" || note.Text == "" {
				t.Errorf("%s: a note without rule or text: %+v", headword, note)
			}
			for _, example := range note.Examples {
				if example.After != "" && !slices.Contains(forms, example.After) {
					t.Errorf("%s, %s: example %s is not in the table", headword, note.Rule, example.After)
				}
			}
		}
	}
}

func rulesOf(t *testing.T, headword string) []string {
	t.Helper()
	verb, err := Parse(headword)
	if err != nil {
		t.Fatalf("%s: %v", headword, err)
	}
	table, _ := Conjugate(verb)
	rules := []string{}
	for _, note := range table.Notes {
		rules = append(rules, note.Rule)
	}
	return rules
}

// Each kind of verb is explained by its own rule.
func TestEachKindHasItsNote(t *testing.T) {
	for headword, rule := range map[string]string{
		"قَرَأَ - يَقْرَأُ": "Hamzah (mahmuz)", "وَعَدَ - يَعِدُ": "Mithal: wau gugur", "قَالَ - يَقُولُ": "Ajwaf: huruf tengah illah",
		"دَعَا - يَدْعُو": "Naqis: huruf akhir illah", "مَدَّ - يَمُدُّ": "Mudha'af: idgham",
		"اِصْطَبَرَ - يَصْطَبِرُ": "Ibdal wazan اِفْتَعَلَ", "دَحْرَجَ - يُدَحْرِجُ": "Ruba'i",
		"اِسْتَخْرَجَ - يَسْتَخْرِجُ": "Makna wazan",
	} {
		if rules := rulesOf(t, headword); !slices.Contains(rules, rule) {
			t.Errorf("%s: no note %q in %v", headword, rule, rules)
		}
	}
	// قَالَ shows its original form قَوَلَ.
	verb, _ := Parse("قَالَ - يَقُولُ")
	table, _ := Conjugate(verb)
	for _, note := range table.Notes {
		if note.Rule == "Ajwaf: huruf tengah illah" && note.Examples[0].Before != arabic.Normal("قَوَلَ") {
			t.Errorf("قَالَ comes from %s", note.Examples[0].Before)
		}
	}
}

func TestPrintNotesOfOneVerb(t *testing.T) {
	if !testing.Verbose() {
		t.Skip("run with -v to read the notes")
	}
	verb, _ := Parse("قَالَ - يَقُولُ")
	table, _ := Conjugate(verb)
	for _, note := range table.Notes {
		fmt.Printf("■ %s\n  %s\n", note.Rule, note.Text)
		for _, example := range note.Examples {
			fmt.Printf("    %s → %s\n", example.Before, example.After)
		}
	}
}
