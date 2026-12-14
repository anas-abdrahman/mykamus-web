package sarf

import (
	"strings"
	"testing"

	"app/modules/linguistics/arabic"
)

func TestIstilahiLine(t *testing.T) {
	for headword, want := range map[string]string{
		"نَصَرَ - يَنْصُرُ":   "نَصَرَ يَنْصُرُ مَنْصَرًا فَهُوَ نَاصِرٌ وَذَاكَ مَنْصُورٌ اُنْصُرْ لَا تَنْصُرْ مَنْصَرٌ",
		"عَلَّمَ - يُعَلِّمُ": "عَلَّمَ يُعَلِّمُ تَعْلِيمًا وَمُعَلَّمًا فَهُوَ مُعَلِّمٌ وَذَاكَ مُعَلَّمٌ عَلِّمْ لَا تُعَلِّمْ مُعَلَّمٌ",
		"دَعَا - يَدْعُو":     "دَعَا يَدْعُو مَدْعًى فَهُوَ دَاعٍ وَذَاكَ مَدْعُوٌّ اُدْعُ لَا تَدْعُ مَدْعًى",
		// A masdar the entry writes is kept, and joins the line.
		"فَرِحَ - يَفْرَحُ - فَرَحًا": "فَرِحَ يَفْرَحُ فَرَحًا وَمَفْرَحًا فَهُوَ فَارِحٌ وَذَاكَ مَفْرُوحٌ اِفْرَحْ لَا تَفْرَحْ مَفْرَحٌ",
		// Mithal: the masdar mimi is مَفْعِل.
		"وَعَدَ - يَعِدُ": "وَعَدَ يَعِدُ مَوْعِدًا فَهُوَ وَاعِدٌ وَذَاكَ مَوْعُودٌ عِدْ لَا تَعِدْ مَوْعِدٌ",
	} {
		verb, err := Parse(headword)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		table, _ := Conjugate(verb)
		words := []string{}
		for _, part := range table.Line {
			if part.Lead != "" {
				words = append(words, part.Lead)
			}
			words = append(words, part.Text)
		}
		if got := arabic.Normal(strings.Join(words, " ")); got != arabic.Normal(want) {
			t.Errorf("%s:\n got %s\nwant %s", headword, got, want)
		}
	}
}

func TestHeadwordMasdar(t *testing.T) {
	for headword, want := range map[string]string{
		"فَرِحَ - يَفْرَحُ - فَرَحًا": "فَرَح", "خَرِسَ - يَخْرَسُ - خَرَسًا": "خَرَس", "كَتَبَ - يَكْتُبُ": "",
		"كَتَبَ - يَكْتُبُ - عَلَيْهِ": "",
	} {
		if got := HeadwordMasdar(headword); got != arabic.Normal(want) {
			t.Errorf("%s: %q, want %q", headword, got, want)
		}
	}
}
