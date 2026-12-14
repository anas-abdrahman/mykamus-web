package sarf

import (
	"testing"

	"app/modules/linguistics/arabic"
)

func TestCategory(t *testing.T) {
	for headword, want := range map[string][2]string{
		"نَصَرَ - يَنْصُرُ":           {"Thulathi mujarrad", "نَصَرَ"},
		"عَلِمَ - يَعْلَمُ":           {"Thulathi mujarrad", "عَلِمَ"},
		"قَالَ - يَقُولُ":             {"Thulathi mujarrad", "نَصَرَ"},
		"أَكْرَمَ - يُكْرِمُ":         {"Thulathi mazid satu huruf", ""},
		"اِجْتَمَعَ - يَجْتَمِعُ":     {"Thulathi mazid dua huruf", ""},
		"اِسْتَغْفَرَ - يَسْتَغْفِرُ": {"Thulathi mazid tiga huruf", ""},
		"دَحْرَجَ - يُدَحْرِجُ":       {"Ruba'i mujarrad", ""},
		"اِطْمَأَنَّ - يَطْمَئِنُّ":   {"Ruba'i mazid dua huruf", ""},
	} {
		verb, err := Parse(headword)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		table, _ := Conjugate(verb)
		if table.Category != want[0] || table.Bab != arabic.Normal(want[1]) {
			t.Errorf("%s: %q %q, want %q %q", headword, table.Category, table.Bab, want[0], want[1])
		}
	}
}
