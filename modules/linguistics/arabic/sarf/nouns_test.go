package sarf

import "testing"

// The pattern and the nouns made by rule, as sarf books write them. An empty field is not checked.
var nounGoldens = []struct {
	headword                         string
	pattern, place, instance, manner string
	elative, elativeFeminine         string
}{
	{headword: "كَتَبَ - يَكْتُبُ", pattern: "فَعَلَ - يَفْعُلُ", place: "مَكْتَب", instance: "كَتْبَة", manner: "كِتْبَة", elative: "أَكْتَب", elativeFeminine: "كُتْبَى"},
	{headword: "جَلَسَ - يَجْلِسُ", pattern: "فَعَلَ - يَفْعِلُ", place: "مَجْلِس", instance: "جَلْسَة", manner: "جِلْسَة"},
	{headword: "فَتَحَ - يَفْتَحُ", pattern: "فَعَلَ - يَفْعَلُ", place: "مَفْتَح"},
	{headword: "عَلِمَ - يَعْلَمُ", pattern: "فَعِلَ - يَفْعَلُ", place: "مَعْلَم"},
	{headword: "حَسِبَ - يَحْسِبُ", pattern: "فَعِلَ - يَفْعِلُ"},
	{headword: "كَرُمَ - يَكْرُمُ", pattern: "فَعُلَ - يَفْعُلُ", elative: "أَكْرَم", elativeFeminine: "كُرْمَى"},
	{headword: "أَكَلَ - يَأْكُلُ", place: "مَأْكَل", elative: "آكَل"},
	{headword: "وَعَدَ - يَعِدُ", pattern: "فَعَلَ - يَفْعِلُ", place: "مَوْعِد", instance: "وَعْدَة"},
	{headword: "وَضَعَ - يَضَعُ", place: "مَوْضِع"},
	{headword: "قَالَ - يَقُولُ", pattern: "فَعَلَ - يَفْعُلُ", place: "مَقَال", instance: "قَوْلَة"},
	{headword: "قَامَ - يَقُومُ", place: "مَقَام"},
	{headword: "سَارَ - يَسِيرُ", pattern: "فَعَلَ - يَفْعِلُ", place: "مَسِير"},
	{headword: "خَافَ - يَخَافُ", pattern: "فَعِلَ - يَفْعَلُ", place: "مَخَاف"},
	{headword: "طَالَ - يَطُولُ", elative: "أَطْوَل", elativeFeminine: "طُولَى"},
	{headword: "طَابَ - يَطِيبُ", elative: "أَطْيَب", elativeFeminine: "طُوبَى"},
	{headword: "رَمَى - يَرْمِي", place: "مَرْمًى", instance: "رَمْيَة"},
	{headword: "دَعَا - يَدْعُو", place: "مَدْعًى", instance: "دَعْوَة"},
	{headword: "عَلَا - يَعْلُو", elative: "أَعْلَى"},
	{headword: "مَدَّ - يَمُدُّ", place: "مَمَدّ", instance: "مَدَّة", manner: "مِدَّة"},
	{headword: "شَدَّ - يَشُدُّ", elative: "أَشَدّ"},
	{headword: "أَكْرَمَ - يُكْرِمُ", pattern: "أَفْعَلَ - يُفْعِلُ", place: "مُكْرَم", instance: "إِكْرَامَة"},
	{headword: "اِسْتَخْرَجَ - يَسْتَخْرِجُ", pattern: "اِسْتَفْعَلَ - يَسْتَفْعِلُ", place: "مُسْتَخْرَج", instance: "اِسْتِخْرَاجَة"},
	{headword: "اِجْتَمَعَ - يَجْتَمِعُ", pattern: "اِفْتَعَلَ - يَفْتَعِلُ", place: "مُجْتَمَع"},
	{headword: "اِصْطَبَرَ - يَصْطَبِرُ", pattern: "اِفْتَعَلَ - يَفْتَعِلُ"},
	{headword: "اِحْمَرَّ - يَحْمَرُّ", pattern: "اِفْعَلَّ - يَفْعَلُّ"},
	{headword: "دَحْرَجَ - يُدَحْرِجُ", pattern: "فَعْلَلَ - يُفَعْلِلُ", place: "مُدَحْرَج"},
	{headword: "تَدَحْرَجَ - يَتَدَحْرَجُ", pattern: "تَفَعْلَلَ - يَتَفَعْلَلُ"},
}

func TestNounsAndPatterns(t *testing.T) {
	for _, expected := range nounGoldens {
		verb, err := Parse(expected.headword)
		if err != nil {
			t.Fatalf("%s: %v", expected.headword, err)
		}
		table, err := Conjugate(verb)
		if err != nil {
			t.Fatalf("%s: %v", expected.headword, err)
		}
		for _, check := range []struct{ what, want, got string }{
			{"pattern", expected.pattern, table.Pattern},
			{"place", expected.place, table.Place},
			{"instance", expected.instance, table.Instance},
			{"manner", expected.manner, table.Manner},
			{"elative", expected.elative, table.Elative},
			{"elative feminine", expected.elativeFeminine, table.ElativeFeminine},
		} {
			if check.want == "" {
				continue
			}
			expectSameForms(t, expected.headword+" "+check.what, check.want, check.got)
		}
	}
	// No rule makes these, so none is written.
	verb, _ := Parse("قَالَ - يَقُولُ")
	if table, _ := Conjugate(verb); table.Manner != "" {
		t.Errorf("قَالَ got a noun of manner by rule: %s", table.Manner)
	}
}
