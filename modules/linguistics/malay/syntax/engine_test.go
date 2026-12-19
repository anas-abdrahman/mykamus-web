package syntax

import (
	"strings"
	"testing"

	"app/modules/linguistics/engine"
	"app/modules/linguistics/malay/morphology"
)

// counts stand for how often the dictionary's meanings use each word.
var counts = map[string]int{
	"tulis": 30, "menulis": 53, "ditulis": 22, "penulis": 10, "baca": 13, "membaca": 37, "dibaca": 9, "buku": 40,
	"guru": 30, "murid": 20, "rumah": 40, "cantik": 20, "bersih": 15, "kebersihan": 10, "kerja": 50, "bekerja": 74,
	"baiki": 5, "pergi": 40, "datang": 30, "tidur": 20, "makan": 40, "surat": 20, "hantar": 10, "dihantar": 4,
	"kanak": 2, "kanak-kanak": 30, "besar": 30,
}

func newEngine() *Engine { return NewEngine(morphology.NewStemmer(counts).Prepare()) }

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

func TestReadings(t *testing.T) {
	malay := newEngine()
	for _, test := range []struct {
		text    string
		feature engine.Feature
		want    string
	}{
		{"Dia sedang menulis surat", engine.FeatureClass, "pronoun auxiliary verb -"},
		{"Penulis itu bekerja di rumah", engine.FeatureClass, "noun - verb preposition -"},
		{"Buku itu ditulis oleh guru", engine.FeatureVoice, "- - passive - -"},
		{"Guru menulis buku", engine.FeatureVoice, "- active -"},
		{"Dia sudah makan", FeatureAspect, "- completed completed"},
		{"Dia sedang menulis surat", FeatureAspect, "- ongoing ongoing -"},
		{"Dia akan datang", FeatureAspect, "- future future"},
		{"Dia belum tidur", FeatureAspect, "- not_yet not_yet"},
		{"Dia pernah tidak tidur", FeatureAspect, "- experienced - experienced"},
	} {
		if got := featureOf(malay.Analyze(test.text), test.feature); got != test.want {
			t.Errorf("%s %s: %q, want %q", test.text, test.feature, got, test.want)
		}
	}
}

func TestMistakes(t *testing.T) {
	malay := newEngine()
	for _, test := range []struct {
		text, mistake, suggestion string
		rule                      engine.Rule
	}{
		{"Rumah itu sangat cantik sekali", "- - mistake mistake mistake", "- - sangat cantik - -",
			RuleDoubleIntensifier},
		{"Dia paling cantik sekali", "- mistake mistake mistake", "- paling cantik - -", RuleDoubleIntensifier},
		{"Banyak buku-buku di rumah", "- mistake - -", "- buku - -", RulePluralDoubled},
		{"Para guru-guru datang", "- mistake -", "- guru -", RulePluralDoubled},
		{"Mereka-mereka datang", "mistake -", "Mereka -", RulePronounDoubled},
		{"Buku itu dibaca oleh saya", "- - mistake mistake mistake", "- - saya baca - -", RulePassivePronoun},
		{"Surat itu dihantar oleh kami", "- - mistake mistake mistake", "- - kami hantar - -", RulePassivePronoun},
		{"Rumah itu lebih besar dari rumah saya", "- - - - mistake - -", "- - - - daripada - -", RuleDaripada},
		{"Dia lebih dari guru", "- - mistake -", "- - daripada -", RuleDaripada},
		{"Surat dari saya", "- mistake -", "- daripada -", RuleDaripada},
	} {
		result := malay.Analyze(test.text)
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
	malay := newEngine()
	for _, text := range []string{
		"Rumah itu sangat cantik",
		"Rumah itu cantik sekali",
		"Dia sangat rajin, sekali gus pandai",
		"Cuba sekali lagi",
		"Banyak buku di rumah",
		"Semua kanak-kanak datang",
		"Buku itu saya baca",
		"Buku itu dibaca oleh guru",
		"Dia datang dari rumah",
		"Dia pergi dari pagi",
		"Surat daripada saya",
	} {
		for _, finding := range malay.Analyze(text).Findings {
			if finding.Kind == engine.KindMistake {
				t.Errorf("%s: flagged %+v", text, finding)
			}
		}
	}
}
