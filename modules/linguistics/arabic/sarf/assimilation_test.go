package sarf

import "testing"

func TestFormEightAssimilation(t *testing.T) {
	for headword, passive := range map[string]string{
		"اِصْطَبَرَ - يَصْطَبِرُ": "اُصْطُبِرَ", "اِضْطَرَّ - يَضْطَرُّ": "اُضْطُرَّ", "اِتَّخَذَ - يَتَّخِذُ": "اُتُّخِذَ",
	} {
		verb, err := Parse(headword)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		table, _ := Conjugate(verb)
		expectSameForms(t, headword+" passive", passive, table.PassivePast[0].Text)
	}
}
