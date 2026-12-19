package syntax

import (
	"strings"
	"testing"

	"app/modules/linguistics/engine"
	"app/modules/linguistics/english/morphology"
)

// counts stand for how often the dictionary's meanings use each word, and verbs for the verbs they give.
var (
	counts = map[string]int{
		"write": 30, "writes": 3, "writing": 8, "written": 6, "like": 30, "likes": 4, "liked": 3, "play": 20,
		"plays": 3, "played": 4, "playing": 3, "finish": 10, "finished": 4, "work": 30, "works": 6, "worked": 3,
		"rain": 10, "rains": 1, "letter": 20, "letters": 6, "football": 3, "apple": 10, "hour": 10, "book": 30,
		"university": 5, "umbrella": 3, "school": 20, "house": 20, "know": 20, "help": 20, "helps": 3,
	}
	verbs = wordSet("write like play finish work rain go eat see know help")
)

func newEngine() *Engine { return NewEngine(morphology.NewStemmer(counts).Prepare(), verbs) }

// featureOf is a feature of each word of a text, joined with spaces, - for a word without it.
func featureOf(result engine.Result, feature engine.Feature) string {
	values := make([]string, len(result.Readings))
	for index, reading := range result.Readings {
		values[index] = reading.Features[feature]
		if values[index] == "" {
			values[index] = "-"
		}
	}
	return strings.Join(values, " ")
}

func TestTense(t *testing.T) {
	english := newEngine()
	for _, test := range []struct {
		text, tense, voice string
	}{
		{"She writes letters", "- present_simple -", "- active -"},
		{"She wrote letters", "- past_simple -", "- active -"},
		{"She is writing", "- present_continuous present_continuous", "- active active"},
		{"She was writing", "- past_continuous past_continuous", "- active active"},
		{"She has written", "- present_perfect present_perfect", "- active active"},
		{"She had written", "- past_perfect past_perfect", "- active active"},
		{"She has been writing", "- present_perfect_continuous present_perfect_continuous " +
			"present_perfect_continuous", "- active active active"},
		{"She will write", "- future_simple future_simple", "- active active"},
		{"She will be writing", "- future_continuous future_continuous future_continuous",
			"- active active active"},
		{"She will have written", "- future_perfect future_perfect future_perfect", "- active active active"},
		{"The letter was written", "- - past_simple past_simple", "- - passive passive"},
		{"The letter is being written", "- - present_continuous present_continuous present_continuous",
			"- - passive passive passive"},
		{"The letter has been written", "- - present_perfect present_perfect present_perfect",
			"- - passive passive passive"},
		{"She can write", "- modal modal", "- active active"},
		{"She didn't play", "- past_simple past_simple", "- active active"},
		{"Have you finished", "present_perfect - present_perfect", "active - active"},
		{"I'm writing", "present_continuous present_continuous", "active active"},
		{"She's been writing", "present_perfect_continuous present_perfect_continuous " +
			"present_perfect_continuous", "active active active"},
	} {
		result := english.Analyze(test.text)
		if got := featureOf(result, FeatureTense); got != test.tense {
			t.Errorf("%s: tense %q, want %q", test.text, got, test.tense)
		}
		if got := featureOf(result, engine.FeatureVoice); got != test.voice {
			t.Errorf("%s: voice %q, want %q", test.text, got, test.voice)
		}
	}
}

func TestClass(t *testing.T) {
	result := newEngine().Analyze("She has not written the letter to him")
	want := "pronoun auxiliary negation verb determiner - preposition pronoun"
	if got := featureOf(result, engine.FeatureClass); got != want {
		t.Errorf("class %q, want %q", got, want)
	}
}

func TestMistakes(t *testing.T) {
	english := newEngine()
	for _, test := range []struct {
		text, mistake, suggestion string
		rule                      engine.Rule
	}{
		{"He play football", "- mistake -", "- plays -", RuleAgreement},
		{"She always like apples", "- - mistake -", "- - likes -", RuleAgreement},
		{"They likes football", "- mistake -", "- like -", RuleAgreement},
		{"They was writing", "- mistake -", "- were -", RuleAgreement},
		{"I is here", "- mistake -", "- am -", RuleAgreement},
		{"He don't know", "- mistake -", "- doesn't -", RuleAgreement},
		{"It rain every day", "- mistake - -", "- rains - -", RuleAgreement},
		{"She reads and he have a book", "- - - - mistake - -", "- - - - has - -", RuleAgreement},
		{"She ate a apple", "- - mistake -", "- - an -", RuleArticle},
		{"It took an hour and an book", "- - - - - mistake -", "- - - - - a -", RuleArticle},
		{"A umbrella", "mistake -", "An -", RuleArticle},
		{"She can writes", "- - mistake", "- - write", RuleModal},
		{"She will went", "- - mistake", "- - go", RuleModal},
		{"She must has", "- - mistake", "- - have", RuleModal},
		{"You must to go", "- mistake mistake -", "- must - -", RuleModalTo},
		{"She didn't went", "- - mistake", "- - go", RuleDo},
		{"Does she likes it", "- - mistake -", "- - like -", RuleDo},
		{"She has went", "- - mistake", "- - gone", RulePerfect},
		{"They had ate", "- - mistake", "- - eaten", RulePerfect},
		{"This is more better", "- - mistake mistake", "- - better -", RuleComparison},
	} {
		result := english.Analyze(test.text)
		if got := featureOf(result, engine.FeatureMistake); got != test.mistake {
			t.Errorf("%s: mistake %q, want %q", test.text, got, test.mistake)
		}
		if got := featureOf(result, engine.FeatureSuggestion); got != test.suggestion {
			t.Errorf("%s: suggestion %q, want %q", test.text, got, test.suggestion)
		}
		mistakes := 0
		for _, finding := range result.Findings {
			if finding.Kind == engine.KindMistake {
				mistakes++
				if finding.Rule != test.rule || finding.Explanation == "" {
					t.Errorf("%s: rule %s, want %s", test.text, finding.Rule, test.rule)
				}
			}
		}
		if mistakes != 1 {
			t.Errorf("%s: %d mistakes, want 1", test.text, mistakes)
		}
	}
}

func TestRightSentencesAreNotFlagged(t *testing.T) {
	english := newEngine()
	for _, text := range []string{
		"He plays football",
		"They like football",
		"Does she like it",
		"She has gone to school",
		"Let it go",
		"He and she play football",
		"You and I are friends",
		"Ali and he play football",
		"We ask that he write",
		"If I were you",
		"An hour, a university, an umbrella and a unique house",
		"She could have written",
		"He put the book on the table",
		"I need you to help",
		"He need not go",
		"The will of the people",
		"If you can, he helps",
		"She ought to go",
		"It's a better house",
	} {
		for _, finding := range english.Analyze(text).Findings {
			if finding.Kind == engine.KindMistake {
				t.Errorf("%s: flagged %+v", text, finding)
			}
		}
	}
}
