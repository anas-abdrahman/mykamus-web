package sarf

import (
	"slices"
	"strconv"
	"testing"

	"app/models"
	"app/modules/linguistics/engine"
	"app/modules/linguistics/evaluation"
)

// goldCases are the verbs of the sarf gold set, as sarf books write them, each form a case.
func goldCases(t *testing.T) []evaluation.Case {
	t.Helper()
	cases, err := evaluation.Gold(engine.Sarf)
	if err != nil {
		t.Fatal(err)
	}
	return cases
}

// goldHeadwords are the headwords of the sarf gold set, each once, in its order.
func goldHeadwords(t *testing.T) []string {
	t.Helper()
	headwords := []string{}
	for _, checked := range goldCases(t) {
		if !slices.Contains(headwords, checked.Input) {
			headwords = append(headwords, checked.Input)
		}
	}
	return headwords
}

// Every form of every verb in the gold set is written as the sarf books write it: an Arabic teacher checks the set.
func TestGoldSet(t *testing.T) {
	score := evaluation.Measure(goldCases(t), evaluation.Answer(Engine{}))
	for _, miss := range score.Misses {
		t.Errorf("%s %s: %s, want %s", miss.Input, miss.Feature, miss.Got, miss.Want)
	}
	if score.Total < 600 {
		t.Errorf("the gold set has %d cases, want the 672 checked so far", score.Total)
	}
}

// The verbal noun of form 1 is learnt by hearing, never made by a rule.
func TestNoVerbalNounOfFormOneByRule(t *testing.T) {
	for _, headword := range goldHeadwords(t) {
		reading := Engine{}.Analyze(headword).Readings[0]
		if reading.Features[FeatureForm] == strconv.Itoa(FormOne) && reading.Features[FeatureVerbalNoun] != "" {
			t.Errorf("%s: a verbal noun of form 1 was made by rule: %s", headword, reading.Features[FeatureVerbalNoun])
		}
	}
}

func TestAnalyze(t *testing.T) {
	result := Engine{}.Analyze("كَتَبَ - يَكْتُبُ")
	if result.Language != models.LanguageArabic || result.Engine != engine.Sarf || len(result.Readings) != 1 {
		t.Fatalf("got %+v", result)
	}
	reading := result.Readings[0]
	if reading.Confidence != engine.Certain || reading.Features[engine.FeatureRoot] != "ك ت ب" ||
		reading.Features[FeatureForm] != "1" || reading.Features[FeatureBab] == "" ||
		reading.Span != (engine.Span{Start: 0, End: len([]rune("كَتَبَ - يَكْتُبُ"))}) {
		t.Errorf("got %+v", reading)
	}

	// A verb with words after it is read from the verb alone, which is where its reading points.
	text := "اِبْتَعَدَ (عن)"
	reading = Engine{}.Analyze(text).Readings[0]
	if reading.Text != "اِبْتَعَدَ" || reading.Span != (engine.Span{Start: 0, End: len([]rune("اِبْتَعَدَ"))}) {
		t.Errorf("%s: got %+v", text, reading)
	}

	// A verb the rules cannot write is refused with the reason, never guessed, and is not called a mistake.
	refused := Engine{}.Analyze("كَتَبَ")
	if len(refused.Readings) != 0 || len(refused.Findings) != 1 || len(refused.Mistakes()) != 0 ||
		refused.Findings[0].Rule != RuleRefused || refused.Findings[0].Explanation != ErrNoPresent.Reason {
		t.Errorf("got %+v", refused)
	}
}
