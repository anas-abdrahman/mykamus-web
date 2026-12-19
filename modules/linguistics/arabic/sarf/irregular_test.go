package sarf

import "testing"

func TestIrregularVerbs(t *testing.T) {
	for headword, forms := range map[string][3]string{
		// jussive, passive past, passive present
		"رَأَى - يَرَى":   {"يَرَ", "رُئِيَ", "يُرَى"},
		"جَاءَ - يَجِيءُ": {"يَجِئْ", "جِيءَ", "يُجَاءُ"},
		"أَتَى - يَأْتِي": {"يَأْتِ", "أُتِيَ", "يُؤْتَى"},
	} {
		verb, err := Parse(headword)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		table, _ := Conjugate(verb)
		expectSameForms(t, headword+" jussive", forms[0], table.Jussive[0].Text)
		expectSameForms(t, headword+" passive past", forms[1], table.PassivePast[0].Text)
		expectSameForms(t, headword+" passive present", forms[2], table.PassivePresent[0].Text)
	}
}
