package evaluation

import (
	"slices"
	"testing"

	"app/models"
	"app/modules/linguistics/engine"
	englishmorphology "app/modules/linguistics/english/morphology"
	malaymorphology "app/modules/linguistics/malay/morphology"
)

func TestGold(t *testing.T) {
	cases, err := Gold(engine.Morphology)
	if err != nil {
		t.Fatal(err)
	}
	if len(cases) != 444 {
		t.Fatalf("got %d morphology cases, want 444", len(cases))
	}
	for _, checked := range cases {
		if checked.Language != models.LanguageMalay && checked.Language != models.LanguageEnglish {
			t.Errorf("%q has language %q", checked.Input, checked.Language)
		}
		if !slices.Contains([]engine.Feature{engine.FeatureRoot, malaymorphology.FeatureAffixes,
			malaymorphology.FeatureReduplication, englishmorphology.FeatureForm}, checked.Feature) {
			t.Errorf("%q asks for %q, which no morphology engine gives", checked.Input, checked.Feature)
		}
		if checked.Input == "" || checked.Want == "" {
			t.Errorf("an empty case: %+v", checked)
		}
	}
	if sarfCases, err := Gold(engine.Sarf); err != nil || len(sarfCases) != 672 {
		t.Errorf("sarf: %d cases, %v; want 672", len(sarfCases), err)
	}
	if nahwuCases, err := Gold(engine.Nahwu); err != nil || len(nahwuCases) != 84 {
		t.Errorf("nahwu: %d cases, %v; want 84", len(nahwuCases), err)
	}
	for name, want := range map[engine.Name]int{engine.Balaghah: 100, engine.Spelling: 137, engine.Syntax: 337} {
		if cases, err := Gold(name); err != nil || len(cases) != want {
			t.Errorf("%s: %d cases, %v; want %d", name, len(cases), err, want)
		}
	}
	if _, err := Gold("unknown"); err == nil {
		t.Error("an engine without a gold set must fail to read one")
	}
}

func TestMeasure(t *testing.T) {
	cases := []Case{
		{Language: models.LanguageMalay, Input: "menulis", Want: "tulis"},
		{Language: models.LanguageMalay, Input: "menteri", Want: "menteri"},
	}
	score := Measure(cases, func(checked Case) string { return "tulis" })
	if score.Total != 2 || score.Right != 1 || len(score.Misses) != 1 || score.Misses[0].Got != "tulis" {
		t.Fatalf("got %+v", score)
	}
	if score.Accuracy() != 0.5 {
		t.Errorf("accuracy %v, want 0.5", score.Accuracy())
	}
	if (Score{}).Accuracy() != 0 {
		t.Error("nothing measured must score nothing")
	}
}

// fixedEngine reads every text as one word with the given features.
type fixedEngine struct {
	language models.Language
	features map[engine.Feature]string
}

func (fixed fixedEngine) Language() models.Language { return fixed.language }
func (fixedEngine) Name() engine.Name               { return engine.Morphology }
func (fixed fixedEngine) Analyze(text string) engine.Result {
	return engine.Result{Readings: []engine.Reading{{Text: text, Features: fixed.features}}}
}

func TestAnswer(t *testing.T) {
	answer := Answer(fixedEngine{models.LanguageMalay, map[engine.Feature]string{engine.FeatureRoot: "tulis"}})
	if got := answer(Case{Language: models.LanguageMalay, Input: "menulis", Feature: engine.FeatureRoot}); got != "tulis" {
		t.Errorf("got %q, want tulis", got)
	}
	if got := answer(Case{Language: models.LanguageEnglish, Input: "writing", Feature: engine.FeatureRoot}); got != "" {
		t.Errorf("no English engine was given, got %q", got)
	}
}

// An engine that reads a sentence answers for each of its parts, Missing for a part without the feature.
func TestAnswerOfSeveralParts(t *testing.T) {
	sentence := sentenceEngine{models.LanguageArabic, []map[engine.Feature]string{
		{"role": "fail"}, {}, {"role": "majrur"},
	}}
	if got := Answer(sentence)(Case{Language: models.LanguageArabic, Feature: "role"}); got != "fail - majrur" {
		t.Errorf("got %q", got)
	}
}

// sentenceEngine reads every text as parts with the given features.
type sentenceEngine struct {
	language models.Language
	parts    []map[engine.Feature]string
}

func (sentence sentenceEngine) Language() models.Language { return sentence.language }
func (sentenceEngine) Name() engine.Name                  { return engine.Nahwu }
func (sentence sentenceEngine) Analyze(text string) engine.Result {
	result := engine.Result{}
	for _, features := range sentence.parts {
		result.Readings = append(result.Readings, engine.Reading{Features: features})
	}
	return result
}

func TestCheckFlags(t *testing.T) {
	cases := []Case{{Want: "- mistake -"}, {Want: "- -"}, {Want: "mistake -"}}
	answers := map[string]string{"- mistake -": "- mistake mistake", "- -": "- -", "mistake -": "- -"}
	checks := CheckFlags(cases, func(checked Case) string { return answers[checked.Want] }, "mistake")
	if checks != (Checks{Flagged: 2, FlaggedRight: 1, Mistakes: 2}) {
		t.Errorf("got %+v", checks)
	}
}

func TestChecks(t *testing.T) {
	ready := Checks{Flagged: 100, FlaggedRight: 99, Mistakes: 120}
	if !ready.Ready() {
		t.Errorf("precision %v and recall %v should be ready", ready.Precision(), ready.Recall())
	}
	tooEager := Checks{Flagged: 100, FlaggedRight: 95, Mistakes: 100}
	if tooEager.Ready() {
		t.Error("95% precision is below the bar")
	}
	tooShy := Checks{Flagged: 10, FlaggedRight: 10, Mistakes: 100}
	if tooShy.Ready() {
		t.Error("10% recall is below the bar")
	}
	if (Checks{}).Ready() {
		t.Error("an engine that flags nothing is not ready")
	}
}
