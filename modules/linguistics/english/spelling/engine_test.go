package spelling

import (
	"testing"

	"app/modules/linguistics/engine"
	"app/modules/linguistics/english/morphology"
)

// counts stand for how often the dictionary's meanings use each word.
var counts = map[string]int{
	"the": 200, "she": 50, "he": 50, "they": 40, "to": 150, "a": 150, "colour": 20, "travel": 10, "travelled": 3,
	"stop": 20, "stopped": 3, "make": 30, "making": 8, "study": 15, "studying": 4, "stud": 2, "run": 30, "ran": 6,
	"child": 20, "children": 10, "pale": 6, "paling": 2, "plane": 8, "planed": 1, "plan": 20, "car": 30,
	"is": 100, "bus": 10, "went": 20, "london": 5, "hard": 20, "every": 30, "day": 40, "until": 20, "night": 20,
}

// suggestionsOf is the suggestion for each word of a text flagged as a mistake, and "" for a word not flagged.
func suggestionsOf(result engine.Result) []string {
	suggestions := make([]string, len(result.Readings))
	for index, reading := range result.Readings {
		if reading.Features[engine.FeatureMistake] == engine.HasMistake {
			suggestions[index] = reading.Features[engine.FeatureSuggestion]
		}
	}
	return suggestions
}

func TestAnalyze(t *testing.T) {
	english := NewEngine(morphology.NewStemmer(counts).Prepare())
	for _, test := range []struct {
		text string
		want []string
		rule engine.Rule
	}{
		{"Untill the night", []string{"Until", "", ""}, RuleMisspelling},
		{"The color is hard", []string{"", "colour", "", ""}, RuleBritish},
		{"Organize the bus", []string{"Organise", "", ""}, RuleBritish},
		{"She traveled to London", []string{"", "travelled", "", ""}, RuleBritish},
		{"He runned every day", []string{"", "ran", "", ""}, RuleInflection},
		{"The childs ran", []string{"", "children", ""}, RuleInflection},
		{"The car stoped", []string{"", "", "stopped"}, RuleInflection},
		{"She is makeing a plan", []string{"", "", "making", "", ""}, RuleInflection},
		{"They are studing hard", []string{"", "", "studying", ""}, RuleInflection},
	} {
		result := english.Analyze(test.text)
		got := suggestionsOf(result)
		if len(got) != len(test.want) {
			t.Errorf("%s: %d words, want %d", test.text, len(got), len(test.want))
			continue
		}
		for index := range got {
			if got[index] != test.want[index] {
				t.Errorf("%s: word %d %q, want %q", test.text, index, got[index], test.want[index])
			}
		}
		if len(result.Findings) != 1 || result.Findings[0].Rule != test.rule || result.Findings[0].Explanation == "" {
			t.Errorf("%s: findings %+v, want one of %s", test.text, result.Findings, test.rule)
		}
	}
}

func TestRightWordsAreNotFlagged(t *testing.T) {
	english := NewEngine(morphology.NewStemmer(counts).Prepare())
	for _, text := range []string{
		"She travelled to London",
		"The colour is hard",
		"The children ran",
		"The car stopped",
		// paling is a form of pale, not traveled-like American English.
		"She is paling",
		// planed is a form of plane, not a slip of planned.
		"The plane planed",
		// A name in the middle of a sentence is not checked.
		"She went to Studing",
	} {
		if result := english.Analyze(text); len(result.Findings) > 0 {
			t.Errorf("%s: flagged %+v", text, result.Findings)
		}
	}
}
