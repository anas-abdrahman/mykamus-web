package morphology

import (
	"testing"

	"app/modules/linguistics/engine"
)

// counts stand for how often the dictionary's meanings use each word.
var counts = map[string]int{
	"book": 30, "books": 10, "walk": 20, "walked": 5, "stop": 20, "stopped": 3, "study": 15, "studied": 2,
	"go": 40, "goes": 3, "big": 30, "bigger": 4, "biggest": 2, "large": 20, "largest": 3, "kind": 30, "kindness": 4,
	"quick": 20, "quickly": 10, "panic": 5, "panicked": 1, "run": 30, "runner": 2,
	"teacher": 15, "teach": 10, "happy": 20, "happiest": 1, "travel": 10,
	"travelling": 3, "lie": 8, "lying": 2,
}

func TestRead(t *testing.T) {
	english := NewEngine(NewStemmer(counts).Prepare())
	for _, test := range []struct {
		word, root, forms string
	}{
		{"books", "book", "third_person/plural"}, {"walked", "walk", "past/past_participle"},
		{"stopped", "stop", "past/past_participle"}, {"studied", "study", "past/past_participle"},
		{"goes", "go", "third_person"}, {"went", "go", "past"}, {"gone", "go", "past_participle"},
		{"has", "have", "third_person"}, {"children", "child", "plural"}, {"better", "good", "comparative"},
		{"read", "read", "base/past/past_participle"}, {"sheep", "sheep", "base/plural"},
		{"learnt", "learn", "past/past_participle"}, {"learned", "learn", "past/past_participle"},
		{"biggest", "big", "superlative"}, {"largest", "large", "superlative"}, {"happiest", "happy", "superlative"},
		{"panicked", "panic", "past/past_participle"}, {"travelling", "travel", "present_participle"},
		{"lying", "lie", "present_participle"}, {"kindness", "kind", "derived"}, {"quickly", "quick", "derived"},
		// A comparative in -er is not guessed: bigger and runner cannot be told apart without the kind of word.
		{"teacher", "teacher", "base"},
		{"bigger", "bigger", "base"}, {"runner", "runner", "base"},
	} {
		analysis := english.Read(test.word)
		features := analysis.features()
		if features[engine.FeatureRoot] != test.root || features[FeatureForm] != test.forms {
			t.Errorf("%s: %s %s, want %s %s", test.word, features[engine.FeatureRoot], features[FeatureForm],
				test.root, test.forms)
		}
	}
}

func TestAnalyze(t *testing.T) {
	result := NewEngine(NewStemmer(counts).Prepare()).Analyze("She went home and stopped")
	if len(result.Readings) != 5 {
		t.Fatalf("%d readings", len(result.Readings))
	}
	went, stopped := result.Readings[1], result.Readings[4]
	if went.Confidence != engine.Certain || stopped.Confidence != engine.Likely {
		t.Errorf("went %s, stopped %s", went.Confidence, stopped.Confidence)
	}
	explained := map[engine.Rule]bool{}
	for _, finding := range result.Findings {
		explained[finding.Rule] = finding.Explanation != ""
	}
	if !explained[RuleIrregular] || !explained[RuleDouble] {
		t.Errorf("explained rules: %v", explained)
	}
	if kindness := NewEngine(NewStemmer(counts).Prepare()).Read("kindness"); kindness.Suffix != "-ness" {
		t.Errorf("kindness: suffix %q", kindness.Suffix)
	}
}
