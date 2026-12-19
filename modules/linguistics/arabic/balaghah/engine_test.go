package balaghah

import (
	"strings"
	"testing"

	"app/modules/linguistics/arabic/wordforms"
	"app/modules/linguistics/engine"
)

// fakeVerbs stand for the dictionary's verbs: each written word, without its marks, with the kind of form it is.
type fakeVerbs map[string]int

func (verbs fakeVerbs) Find(word string, _ int) []wordforms.Match {
	if kind, found := verbs[bareOf(word)]; found {
		return []wordforms.Match{{Kind: wordforms.KindName(kind)}}
	}
	return nil
}

var verbs = fakeVerbs{"اكتب": wordforms.Imperative, "افلح": wordforms.Past, "جاء": wordforms.Past,
	"تدرس": wordforms.Present, "كتب": wordforms.Past, "ذهب": wordforms.Past}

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

func TestStyles(t *testing.T) {
	balaghah := New(verbs)
	for _, test := range []struct {
		text, style, sentence string
	}{
		{"هَلْ كَتَبْتَ الدَّرْسَ؟", "istifham - -", "insya - -"},
		{"مَنْ جَاءَ؟", "istifham -", "insya -"},
		{"أَكَتَبْتَ الدَّرْسَ؟", "istifham -", "insya -"},
		{"يَا مُحَمَّدُ", "nida -", "insya -"},
		{"لَيْتَ الشَّبَابَ يَعُودُ", "tamanni - -", "insya - -"},
		{"لَعَلَّ اللَّهَ يَرْحَمُنَا", "tarajji - -", "insya - -"},
		{"لَا تَكْذِبْ", "nahy nahy", "insya -"},
		{"وَلَا تَقْرَبُوا الزِّنَا", "nahy nahy -", "insya - -"},
		{"اُكْتُبِ الدَّرْسَ", "amr -", "insya -"},
		{"لِيُنْفِقْ ذُو سَعَةٍ", "amr - -", "insya - -"},
		{"الْعِلْمُ نُورٌ", "- -", "khabar_ibtidai -"},
		{"إِنَّ الْعِلْمَ نُورٌ", "taukid - -", "khabar_talabi - -"},
		{"إِنَّ الْعِلْمَ لَنُورٌ", "taukid - taukid", "khabar_inkari - -"},
		{"لَقَدْ جَاءَ الْحَقُّ", "taukid - -", "khabar_inkari - -"},
		{"قَدْ أَفْلَحَ الْمُؤْمِنُونَ", "taukid - -", "khabar_talabi - -"},
		{"إِنَّمَا الْمُؤْمِنُونَ إِخْوَةٌ", "qasr - -", "khabar_ibtidai - -"},
		{"وَمَا مُحَمَّدٌ إِلَّا رَسُولٌ", "qasr - qasr -", "khabar_ibtidai - - -"},
		{"الْعِلْمُ كَالنُّورِ", "- tasybih", "khabar_ibtidai -"},
		{"كَأَنَّ الْقَمَرَ مِصْبَاحٌ", "tasybih tasybih -", "khabar_ibtidai - -"},
		{"يُحْيِي وَيُمِيتُ", "tibaq tibaq", "khabar_ibtidai -"},
		{"الَّذِينَ يَعْلَمُونَ وَالَّذِينَ لَا يَعْلَمُونَ", "- tibaq - - tibaq", "khabar_ibtidai - - - -"},
		{"الْخَيْلُ مَعْقُودٌ بِنَوَاصِيهَا الْخَيْرُ", "jinas - - jinas", "khabar_ibtidai - - -"},
		{"وَهُمْ يَنْهَوْنَ عَنْهُ وَيَنْأَوْنَ عَنْهُ", "- jinas - jinas -", "khabar_ibtidai - - - -"},
		{"اللَّهُمَّ أَعْطِ مُنْفِقًا خَلَفًا، وَأَعْطِ مُمْسِكًا تَلَفًا", "- - tibaq jinas+saja - tibaq jinas+saja",
			"khabar_ibtidai - - - - - -"},
	} {
		result := balaghah.Analyze(test.text)
		if got := featureOf(result, FeatureStyle); got != test.style {
			t.Errorf("%s: style %q, want %q", test.text, got, test.style)
		}
		if got := featureOf(result, FeatureSentence); got != test.sentence {
			t.Errorf("%s: sentence %q, want %q", test.text, got, test.sentence)
		}
	}
}

func TestPartsOfTasybih(t *testing.T) {
	result := New(verbs).Analyze("كَأَنَّ الْقَمَرَ مِصْبَاحٌ")
	if got := featureOf(result, FeaturePart); got != "adat musyabbah_bih -" {
		t.Errorf("parts %q", got)
	}
}

func TestPlainSentencesShowNoStyle(t *testing.T) {
	balaghah := New(verbs)
	for _, text := range []string{
		"ذَهَبَ الطَّالِبُ إِلَى الْمَدْرَسَةِ",
		"كَتَبَ الطَّالِبُ الدَّرْسَ",
		"إِنْ تَدْرُسْ تَنْجَحْ",
		"لَا يَكْذِبُ الْمُؤْمِنُ",
		"جَاءَ الْقَوْمُ إِلَّا زَيْدًا",
	} {
		result := balaghah.Analyze(text)
		if got := featureOf(result, FeatureStyle); strings.Trim(got, "- ") != "" {
			t.Errorf("%s: styles %q", text, got)
		}
		for _, finding := range result.Findings {
			if finding.Kind == engine.KindMistake {
				t.Errorf("%s: a mistake %+v", text, finding)
			}
		}
	}
}
