package sarf

import (
	"testing"

	"app/modules/linguistics/arabic"
)

func TestWonder(t *testing.T) {
	for headword, want := range map[string]Wonder{
		"كَرُمَ - يَكْرُمُ":           {"مَا أَكْرَمَهُ", "أَكْرِمْ بِهِ"},
		"طَالَ - يَطُولُ":             {"مَا أَطْوَلَهُ", "أَطْوِلْ بِهِ"},
		"دَعَا - يَدْعُو":             {"مَا أَدْعَاهُ", "أَدْعِ بِهِ"},
		"شَدَّ - يَشُدُّ":             {"مَا أَشَدَّهُ", "أَشْدِدْ بِهِ"},
		"اِسْتَخْرَجَ - يَسْتَخْرِجُ": {"مَا أَشَدَّ اِسْتِخْرَاجَهُ", "أَشْدِدْ بِاسْتِخْرَاجِهِ"},
		"تَرْجَمَ - يُتَرْجِمُ":       {"مَا أَشَدَّ تَرْجَمَتَهُ", "أَشْدِدْ بِتَرْجَمَتِهِ"},
	} {
		verb, err := Parse(headword)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		table, _ := Conjugate(verb)
		if table.Wonder == nil {
			t.Errorf("%s: none", headword)
			continue
		}
		if table.Wonder.First != arabic.Normal(want.First) || table.Wonder.Second != arabic.Normal(want.Second) {
			t.Errorf("%s: %+v, want %+v", headword, *table.Wonder, want)
		}
	}
}
