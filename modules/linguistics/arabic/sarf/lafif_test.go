package sarf

import "testing"

func TestLafifVerbs(t *testing.T) {
	// The tall alif of يَحْيَا stays in the subjunctive and drops in the jussive, as the alif maqsura of يَسْعَى does.
	verb, err := Parse("حَيِيَ - يَحْيَا")
	if err != nil {
		t.Fatal(err)
	}
	table, _ := Conjugate(verb)
	if got := cellOf(table.Subjunctive, "3ms"); got != "يَحْيَا" {
		t.Errorf("subjunctive of حَيِيَ: %s", got)
	}
	if got := cellOf(table.Jussive, "3ms"); got != "يَحْيَ" {
		t.Errorf("jussive of حَيِيَ: %s", got)
	}
	for _, headword := range []string{"وَقَى - يَقِي", "رَوَى - يَرْوِي", "اِسْتَوْلَى - يَسْتَوْلِي"} {
		verb, err := Parse(headword)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		if table, _ := Conjugate(verb); table.Kind != Lafif {
			t.Errorf("%s: kind %s, want %s", headword, table.Kind, Lafif)
		}
	}
}
