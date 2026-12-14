package sarf

import "testing"

// The passive as sarf books write it. A single form checks the first person listed (هُوَ); a full row all fourteen.
var passiveGoldens = []struct {
	headword      string
	past, present string
}{
	{
		headword: "كَتَبَ - يَكْتُبُ",
		past:     "كُتِبَ كُتِبَا كُتِبُوا كُتِبَتْ كُتِبَتَا كُتِبْنَ كُتِبْتَ كُتِبْتُمَا كُتِبْتُمْ كُتِبْتِ كُتِبْتُمَا كُتِبْتُنَّ كُتِبْتُ كُتِبْنَا",
		present:  "يُكْتَبُ يُكْتَبَانِ يُكْتَبُونَ تُكْتَبُ تُكْتَبَانِ يُكْتَبْنَ تُكْتَبُ تُكْتَبَانِ تُكْتَبُونَ تُكْتَبِينَ تُكْتَبَانِ تُكْتَبْنَ أُكْتَبُ نُكْتَبُ",
	},
	{headword: "عَلَّمَ - يُعَلِّمُ", past: "عُلِّمَ", present: "يُعَلَّمُ"},
	{headword: "قَاتَلَ - يُقَاتِلُ", past: "قُوتِلَ", present: "يُقَاتَلُ"},
	{headword: "أَخْرَجَ - يُخْرِجُ", past: "أُخْرِجَ", present: "يُخْرَجُ"},
	{headword: "تَعَلَّمَ - يَتَعَلَّمُ", past: "تُعُلِّمَ", present: "يُتَعَلَّمُ"},
	{headword: "تَبَادَلَ - يَتَبَادَلُ", past: "تُبُودِلَ", present: "يُتَبَادَلُ"},
	{headword: "اِجْتَمَعَ - يَجْتَمِعُ", past: "اُجْتُمِعَ", present: "يُجْتَمَعُ"},
	{headword: "اِسْتَخْرَجَ - يَسْتَخْرِجُ", past: "اُسْتُخْرِجَ", present: "يُسْتَخْرَجُ"},
	{
		headword: "قَالَ - يَقُولُ",
		past:     "قِيلَ قِيلَا قِيلُوا قِيلَتْ قِيلَتَا قِلْنَ قِلْتَ قِلْتُمَا قِلْتُمْ قِلْتِ قِلْتُمَا قِلْتُنَّ قِلْتُ قِلْنَا",
		present:  "يُقَالُ يُقَالَانِ يُقَالُونَ تُقَالُ تُقَالَانِ يُقَلْنَ تُقَالُ تُقَالَانِ تُقَالُونَ تُقَالِينَ تُقَالَانِ تُقَلْنَ أُقَالُ نُقَالُ",
	},
	{headword: "أَقَامَ - يُقِيمُ", past: "أُقِيمَ", present: "يُقَامُ"},
	{headword: "اِخْتَارَ - يَخْتَارُ", past: "اُخْتِيرَ", present: "يُخْتَارُ"},
	{headword: "اِسْتَقَامَ - يَسْتَقِيمُ", past: "اُسْتُقِيمَ", present: "يُسْتَقَامُ"},
	{
		headword: "دَعَا - يَدْعُو",
		past:     "دُعِيَ دُعِيَا دُعُوا دُعِيَتْ دُعِيَتَا دُعِينَ دُعِيتَ دُعِيتُمَا دُعِيتُمْ دُعِيتِ دُعِيتُمَا دُعِيتُنَّ دُعِيتُ دُعِينَا",
		present:  "يُدْعَى يُدْعَيَانِ يُدْعَوْنَ تُدْعَى تُدْعَيَانِ يُدْعَيْنَ تُدْعَى تُدْعَيَانِ تُدْعَوْنَ تُدْعَيْنَ تُدْعَيَانِ تُدْعَيْنَ أُدْعَى نُدْعَى",
	},
	{headword: "أَعْطَى - يُعْطِي", past: "أُعْطِيَ", present: "يُعْطَى"},
	{headword: "اِشْتَرَى - يَشْتَرِي", past: "اُشْتُرِيَ", present: "يُشْتَرَى"},
	{headword: "وَعَدَ - يَعِدُ", past: "وُعِدَ", present: "يُوعَدُ"},
	{headword: "أَخَذَ - يَأْخُذُ", past: "أُخِذَ", present: "يُؤْخَذُ"},
	{headword: "سَأَلَ - يَسْأَلُ", past: "سُئِلَ", present: "يُسْأَلُ"},
	{headword: "قَرَأَ - يَقْرَأُ", past: "قُرِئَ", present: "يُقْرَأُ"},
	{
		headword: "مَدَّ - يَمُدُّ",
		past:     "مُدَّ مُدَّا مُدُّوا مُدَّتْ مُدَّتَا مُدِدْنَ مُدِدْتَ مُدِدْتُمَا مُدِدْتُمْ مُدِدْتِ مُدِدْتُمَا مُدِدْتُنَّ مُدِدْتُ مُدِدْنَا",
		present:  "يُمَدُّ يُمَدَّانِ يُمَدُّونَ تُمَدُّ تُمَدَّانِ يُمْدَدْنَ تُمَدُّ تُمَدَّانِ تُمَدُّونَ تُمَدِّينَ تُمَدَّانِ تُمْدَدْنَ أُمَدُّ نُمَدُّ",
	},
	{headword: "أَحَبَّ - يُحِبُّ", past: "أُحِبَّ", present: "يُحَبُّ"},
	{headword: "اِسْتَمَرَّ - يَسْتَمِرُّ", past: "اُسْتُمِرَّ", present: "يُسْتَمَرُّ"},
	{headword: "وَقَى - يَقِي", past: "وُقِيَ", present: "يُوقَى"},
	{headword: "رَوَى - يَرْوِي", past: "رُوِيَ", present: "يُرْوَى"},
}

func TestThePassive(t *testing.T) {
	for _, expected := range passiveGoldens {
		verb, err := Parse(expected.headword)
		if err != nil {
			t.Fatalf("%s: %v", expected.headword, err)
		}
		table, err := Conjugate(verb)
		if err != nil {
			t.Fatalf("%s: %v", expected.headword, err)
		}
		if len(table.PassivePast) != 14 || len(table.PassivePresent) != 14 {
			t.Errorf("%s: %d passive past and %d present forms", expected.headword, len(table.PassivePast),
				len(table.PassivePresent))
			continue
		}
		check := func(what, want string, cells []Cell) {
			if len([]rune(want)) > 0 && !containsSpace(want) {
				expectSameForms(t, expected.headword+" "+what, want, cells[0].Text)
				return
			}
			expectSameForms(t, expected.headword+" "+what, want, cellTexts(cells))
		}
		check("passive past", expected.past, table.PassivePast)
		check("passive present", expected.present, table.PassivePresent)
	}
	// Form 7 takes no object, so has no passive.
	verb, _ := Parse("اِنْكَسَرَ - يَنْكَسِرُ")
	if table, _ := Conjugate(verb); len(table.PassivePast) != 0 {
		t.Errorf("form 7 has a passive: %v", cellTexts(table.PassivePast))
	}
}

func containsSpace(text string) bool {
	for _, character := range text {
		if character == ' ' {
			return true
		}
	}
	return false
}
