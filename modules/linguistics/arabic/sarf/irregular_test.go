package sarf

import "testing"

// Verbs with a hamza and a weak letter, and رَأَى, as sarf books write them.
var irregularGoldens = []golden{
	{
		headword: "أَتَى - يَأْتِي", form: 1, root: "ء ت ي",
		past:       "أَتَى أَتَيَا أَتَوْا أَتَتْ أَتَتَا أَتَيْنَ أَتَيْتَ أَتَيْتُمَا أَتَيْتُمْ أَتَيْتِ أَتَيْتُمَا أَتَيْتُنَّ أَتَيْتُ أَتَيْنَا",
		present:    "يَأْتِي يَأْتِيَانِ يَأْتُونَ تَأْتِي تَأْتِيَانِ يَأْتِينَ تَأْتِي تَأْتِيَانِ تَأْتُونَ تَأْتِينَ تَأْتِيَانِ تَأْتِينَ آتِي نَأْتِي",
		imperative: "اِئْتِ اِئْتِيَا اِئْتُوا اِئْتِي اِئْتِيَا اِئْتِينَ",
		active:     "آتٍ", passive: "مَأْتِيّ",
	},
	{
		headword: "رَأَى - يَرَى", form: 1, root: "ر ء ي",
		past:       "رَأَى رَأَيَا رَأَوْا رَأَتْ رَأَتَا رَأَيْنَ رَأَيْتَ رَأَيْتُمَا رَأَيْتُمْ رَأَيْتِ رَأَيْتُمَا رَأَيْتُنَّ رَأَيْتُ رَأَيْنَا",
		present:    "يَرَى يَرَيَانِ يَرَوْنَ تَرَى تَرَيَانِ يَرَيْنَ تَرَى تَرَيَانِ تَرَوْنَ تَرَيْنَ تَرَيَانِ تَرَيْنَ أَرَى نَرَى",
		imperative: "رَ رَيَا رَوْا رَيْ رَيَا رَيْنَ",
		active:     "رَاءٍ", passive: "مَرْئِيّ",
	},
	{
		headword: "جَاءَ - يَجِيءُ", form: 1, root: "ج ي ء",
		past:       "جَاءَ جَاءَا جَاؤُوا جَاءَتْ جَاءَتَا جِئْنَ جِئْتَ جِئْتُمَا جِئْتُمْ جِئْتِ جِئْتُمَا جِئْتُنَّ جِئْتُ جِئْنَا",
		present:    "يَجِيءُ يَجِيئَانِ يَجِيئُونَ تَجِيءُ تَجِيئَانِ يَجِئْنَ تَجِيءُ تَجِيئَانِ تَجِيئُونَ تَجِيئِينَ تَجِيئَانِ تَجِئْنَ أَجِيءُ نَجِيءُ",
		imperative: "جِئْ جِيئَا جِيئُوا جِيئِي جِيئَا جِئْنَ",
		active:     "جَاءٍ", passive: "مَجِيء",
	},
	{headword: "شَاءَ - يَشَاءُ", form: 1, root: "ش و/ي ء", active: "شَاءٍ"},
	{
		headword: "أَسَاءَ - يُسِيءُ", form: 4, root: "س و/ي ء",
		imperative: "أَسِئْ أَسِيئَا أَسِيئُوا أَسِيئِي أَسِيئَا أَسِئْنَ",
		active:     "مُسِيء", passive: "مُسَاء", noun: "إِسَاءَة",
	},
	{headword: "اِرْتَأَى - يَرْتَئِي", form: 8, root: "ر ء و/ي", active: "مُرْتَئٍ", noun: "اِرْتِئَاء"},
	{headword: "تَأَدَّى - يَتَأَدَّى", form: 5, root: "ء د و/ي", noun: "تَأَدٍّ"},
}

func TestIrregularVerbs(t *testing.T) {
	checkGoldens(t, irregularGoldens)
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
