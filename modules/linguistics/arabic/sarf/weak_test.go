package sarf

import "testing"

// The kind of each verb is named for the page.
func TestKinds(t *testing.T) {
	for headword, want := range map[string]string{
		"كَتَبَ - يَكْتُبُ": Sound, "قَرَأَ - يَقْرَأُ": Hamzah, "آمَنَ - يُؤْمِنُ": Hamzah, "وَعَدَ - يَعِدُ": Mithal,
		"قَالَ - يَقُولُ": Ajwaf, "دَعَا - يَدْعُو": Naqis,
	} {
		verb, err := Parse(headword)
		if err != nil {
			t.Errorf("%s: %v", headword, err)
			continue
		}
		table, _ := Conjugate(verb)
		if table.Kind != want {
			t.Errorf("%s: kind %s, want %s", headword, table.Kind, want)
		}
	}
}
