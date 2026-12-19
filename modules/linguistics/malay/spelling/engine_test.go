package spelling

import (
	"testing"

	"app/modules/linguistics/engine"
	"app/modules/linguistics/malay/morphology"
)

// counts stand for how often the dictionary's meanings use each word.
var counts = map[string]int{
	"tulis": 30, "menulis": 53, "ditulis": 22, "beri": 6, "memberi": 520, "diberi": 89, "gudang": 34,
	"menggudang": 1, "digudang": 3, "rumah": 40, "kerja": 50, "bekerja": 74, "berkerja": 4, "sangkut": 10,
	"menyangkut": 5, "angkut": 8, "mengangkut": 20, "saya": 90, "pergi": 40, "ke": 100, "di": 200, "sini": 30,
	"apa": 50, "buku": 40, "dia": 60, "tidak": 80, "datang": 30, "walaupun": 10, "hujan": 15, "pun": 20,
}

// mistakesOf is the suggestion, marked with !, for each word flagged as a mistake, and "" for a word not flagged.
func mistakesOf(result engine.Result) []string {
	suggestions := make([]string, len(result.Readings))
	for index, reading := range result.Readings {
		if reading.Features[engine.FeatureMistake] == engine.HasMistake {
			suggestions[index] = reading.Features[engine.FeatureSuggestion] + "!"
		}
	}
	return suggestions
}

func TestAnalyze(t *testing.T) {
	malay := NewEngine(morphology.NewStemmer(counts).Prepare())
	for _, test := range []struct {
		text string
		want []string
		rule engine.Rule
	}{
		{"Saya pergi kesini", []string{"", "", "ke sini!"}, RulePlace},
		{"Disini rumah saya", []string{"Di sini!", "", ""}, RulePlace},
		{"Buku itu di tulis dia", []string{"", "", "ditulis!", "!", ""}, RulePassive},
		{"Apa kah dia datang", []string{"Apakah!", "!", "", ""}, RuleParticle},
		{"Walau pun hujan dia datang", []string{"Walaupun!", "!", "", "", ""}, RulePun},
		{"Dia berkerja di rumah", []string{"", "bekerja!", "", ""}, RuleAffix},
		{"Saya mentulis buku", []string{"", "menulis!", ""}, RuleAffix},
		{"Dia samada datang", []string{"", "sama ada!", ""}, RuleCommon},
		{"Karena hujan", []string{"Kerana!", ""}, RuleCommon},
	} {
		result := malay.Analyze(test.text)
		got := mistakesOf(result)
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
	malay := NewEngine(morphology.NewStemmer(counts).Prepare())
	for _, text := range []string{
		"Saya pergi ke sini",
		"Buku itu ditulis dia",
		"Dia bekerja di rumah",
		// di gudang is a place: gudang is mostly a noun (menggudang 1, gudang 34).
		"Buku itu di gudang",
		// menyangkut is meN- sangkut, not a slip of mengangkut.
		"Dia menyangkut buku",
		"Walaupun hujan dia pun datang",
		"Apa-apa pun datang",
	} {
		if result := malay.Analyze(text); len(result.Findings) > 0 {
			t.Errorf("%s: flagged %+v", text, result.Findings)
		}
	}
}
