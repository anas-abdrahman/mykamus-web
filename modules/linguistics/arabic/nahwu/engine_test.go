package nahwu

import (
	"testing"

	"app/models"
	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/wordforms"
	"app/modules/linguistics/engine"
	"app/modules/linguistics/evaluation"
)

// goldVerbs are the verbs of the gold set's sentences, as the dictionary writes them.
var goldVerbs = wordforms.Build([]wordforms.Entry{
	{ID: 1, Headword: "ذَهَبَ - يَذْهَبُ"}, {ID: 2, Headword: "كَتَبَ - يَكْتُبُ"}, {ID: 3, Headword: "قَرَأَ - يَقْرَأُ"},
	{ID: 4, Headword: "فَهِمَ - يَفْهَمُ"}, {ID: 5, Headword: "شَرِبَ - يَشْرَبُ"}, {ID: 6, Headword: "فَتَحَ - يَفْتَحُ"},
	{ID: 7, Headword: "خَرَجَ - يَخْرُجُ"}, {ID: 8, Headword: "جَلَسَ - يَجْلِسُ"}, {ID: 9, Headword: "سَلَّمَ - يُسَلِّمُ"},
})

func goldCases(t *testing.T) []evaluation.Case {
	t.Helper()
	cases, err := evaluation.Gold(engine.Nahwu)
	if err != nil {
		t.Fatal(err)
	}
	return cases
}

// Every role and state of the gold set is read as a teacher reads it.
func TestGoldRolesAndStates(t *testing.T) {
	answer := evaluation.Answer(New(goldVerbs))
	for _, checked := range goldCases(t) {
		if checked.Feature == engine.FeatureMistake {
			continue
		}
		if got := answer(checked); got != checked.Want {
			t.Errorf("%s %s: %s, want %s", checked.Input, checked.Feature, got, checked.Want)
		}
	}
}

// The mistakes the engine calls are real: it is ready to be shown to learners, and misses only the fatha it leaves
// alone on purpose.
func TestGoldMistakes(t *testing.T) {
	mistakes := []evaluation.Case{}
	for _, checked := range goldCases(t) {
		if checked.Feature == engine.FeatureMistake {
			mistakes = append(mistakes, checked)
		}
	}
	checks := evaluation.CheckFlags(mistakes, evaluation.Answer(New(goldVerbs)), engine.HasMistake)
	if checks.Precision() != 1 || checks.Mistakes != 6 || checks.FlaggedRight != 5 || !checks.Ready() {
		t.Errorf("got %+v: precision %.2f, recall %.2f", checks, checks.Precision(), checks.Recall())
	}
}

func TestIrabAndExplanation(t *testing.T) {
	result := New(goldVerbs).Analyze("ذَهَبَ الطَّالِبُ إِلَى الْمَدْرَسَةِ")
	want := []string{
		"فِعْلٌ مَاضٍ مَبْنِيٌّ عَلَى الْفَتْحِ",
		"فَاعِلٌ مَرْفُوعٌ وَعَلَامَةُ رَفْعِهِ الضَّمَّةُ الظَّاهِرَةُ عَلَى آخِرِهِ",
		"حَرْفُ جَرٍّ مَبْنِيٌّ عَلَى السُّكُونِ لَا مَحَلَّ لَهُ مِنَ الْإِعْرَابِ",
		"اسْمٌ مَجْرُورٌ بِـ(إِلَى) وَعَلَامَةُ جَرِّهِ الْكَسْرَةُ الظَّاهِرَةُ عَلَى آخِرِهِ",
	}
	for index, reading := range result.Readings {
		if reading.Features[FeatureIrab] != want[index] {
			t.Errorf("%s: %s, want %s", reading.Text, reading.Features[FeatureIrab], want[index])
		}
	}
	if result.Findings[0].Rule != RuleSentence || result.Findings[0].Explanation !=
		"Jumlah fi'liyyah (ayat kerja): ayat bermula dengan fi'il ذَهَبَ." {
		t.Errorf("sentence note: %+v", result.Findings[0])
	}
	if want := "Fa'il الطَّالِبُ: pelaku bagi fi'il sebelumnya, jadi marfu'; tandanya dhammah."; result.Findings[2].Explanation != want {
		t.Errorf("got %q, want %q", result.Findings[2].Explanation, want)
	}

	plural := New(goldVerbs).Analyze("الْمُعَلِّمُونَ حَاضِرُونَ").Readings[0]
	if want := "مُبْتَدَأٌ مَرْفُوعٌ وَعَلَامَةُ رَفْعِهِ الْوَاوُ لِأَنَّهُ جَمْعُ مُذَكَّرٍ سَالِمٌ"; plural.Features[FeatureIrab] != want {
		t.Errorf("got %s, want %s", plural.Features[FeatureIrab], want)
	}
	demonstrative := New(goldVerbs).Analyze("هَذَا كِتَابٌ").Readings[0]
	if want := "اسْمُ إِشَارَةٍ مَبْنِيٌّ عَلَى السُّكُونِ فِي مَحَلِّ رَفْعٍ مُبْتَدَأٌ"; demonstrative.Features[FeatureIrab] != want {
		t.Errorf("got %s, want %s", demonstrative.Features[FeatureIrab], want)
	}
	hidden := New(goldVerbs).Analyze("كَتَبْتُ الرِّسَالَةَ").Readings[0]
	if want := "فِعْلٌ مَاضٍ مَبْنِيٌّ عَلَى السُّكُونِ وَالْفَاعِلُ ضَمِيرٌ مُتَّصِلٌ"; hidden.Features[FeatureIrab] != want {
		t.Errorf("got %s, want %s", hidden.Features[FeatureIrab], want)
	}
}

// A mistake says why, and gives the noun written majrur.
func TestJarMistake(t *testing.T) {
	for sentence, suggestion := range map[string]string{
		"ذَهَبَ الطَّالِبُ إِلَى الْمَدْرَسَةُ": "الْمَدْرَسَةِ",
		"الْقَلَمُ فِي حَقِيبَةً":               "حَقِيبَةٍ",
		"سَلَّمْتُ عَلَى الْمُعَلِّمُونَ":       "الْمُعَلِّمِينَ",
		"جَلَسَ عَلَى الْكُرْسِيِّ":             "",
	} {
		mistakes := New(goldVerbs).Analyze(sentence).Mistakes()
		switch {
		case suggestion == "" && len(mistakes) != 0:
			t.Errorf("%s: no mistake, got %+v", sentence, mistakes)
		case suggestion != "" && (len(mistakes) != 1 || mistakes[0].Suggestion != arabic.Normal(suggestion) ||
			mistakes[0].Confidence != engine.Certain || mistakes[0].Rule != RuleJar):
			t.Errorf("%s: want %s, got %+v", sentence, suggestion, mistakes)
		}
	}
	explained := New(goldVerbs).Analyze("الطَّالِبُ فِي الْبَيْتُ").Mistakes()[0].Explanation
	if want := "Isim selepas huruf jar فِي mesti majrur; tandanya kasrah, bukan dhammah."; explained != want {
		t.Errorf("got %q, want %q", explained, want)
	}
}

// A past the dictionary cannot conjugate is still read at the start of a sentence, but not after it.
func TestBarePast(t *testing.T) {
	noVerbs := New(nil)
	readings := noVerbs.Analyze("فَهِمَ الطُّلَّابُ الدَّرْسَ").Readings
	if readings[0].Features[FeatureRole] != string(models.RoleFiilMadi) || readings[0].Confidence != engine.Likely ||
		readings[1].Features[FeatureRole] != string(models.RoleFail) || readings[2].Features[FeatureRole] != string(models.RoleMafulBih) {
		t.Errorf("got %+v", readings)
	}
	object := noVerbs.Analyze("رَأَيْتُ قَلَمَ الطَّالِبِ").Readings[1]
	if object.Features[FeatureWordType] != string(models.WordIsm) {
		t.Errorf("قَلَمَ after the verb is a noun: got %+v", object)
	}
}

func TestSegments(t *testing.T) {
	parts := segments("كَتَبَ الطَّالِبُ بِالْقَلَمِ")
	if len(parts) != 4 || parts[2].Text != "بِ" || parts[2].Jar == nil || parts[3].Text != "الْقَلَمِ" || !parts[3].Definite ||
		parts[3].Span != (engine.Span{Start: parts[2].Span.End, End: len([]rune("كَتَبَ الطَّالِبُ بِالْقَلَمِ"))}) {
		t.Errorf("got %+v", parts)
	}
	// A word that only starts with ب is not split.
	if parts := segments("بِئْرٌ"); len(parts) != 1 {
		t.Errorf("got %+v", parts)
	}
}

func TestEveryOptionIsNamed(t *testing.T) {
	options := AllOptions()
	for name, list := range map[string][]Option{
		"word types": options.WordTypes, "roles": options.Roles, "states": options.States, "signs": options.Signs,
		"sign kinds": options.SignKinds,
	} {
		if len(list) == 0 {
			t.Errorf("%s: no options", name)
		}
		for _, option := range list {
			if option.Malay == "" || option.Arabic == "" {
				t.Errorf("%s: %q has no Malay or Arabic name", name, option.Value)
			}
		}
	}
}
