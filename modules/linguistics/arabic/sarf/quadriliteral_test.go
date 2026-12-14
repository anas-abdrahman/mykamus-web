package sarf

import "testing"

// Four-letter roots and form 9, as sarf books write them.
var quadriliteralGoldens = []golden{
	{
		headword: "دَحْرَجَ - يُدَحْرِجُ", form: FormQuadriliteral, root: "د ح ر ج",
		past:       "دَحْرَجَ دَحْرَجَا دَحْرَجُوا دَحْرَجَتْ دَحْرَجَتَا دَحْرَجْنَ دَحْرَجْتَ دَحْرَجْتُمَا دَحْرَجْتُمْ دَحْرَجْتِ دَحْرَجْتُمَا دَحْرَجْتُنَّ دَحْرَجْتُ دَحْرَجْنَا",
		present:    "يُدَحْرِجُ يُدَحْرِجَانِ يُدَحْرِجُونَ تُدَحْرِجُ تُدَحْرِجَانِ يُدَحْرِجْنَ تُدَحْرِجُ تُدَحْرِجَانِ تُدَحْرِجُونَ تُدَحْرِجِينَ تُدَحْرِجَانِ تُدَحْرِجْنَ أُدَحْرِجُ نُدَحْرِجُ",
		imperative: "دَحْرِجْ دَحْرِجَا دَحْرِجُوا دَحْرِجِي دَحْرِجَا دَحْرِجْنَ",
		active:     "مُدَحْرِج", passive: "مُدَحْرَج", noun: "دَحْرَجَة",
	},
	{
		headword: "تَرْجَمَ - يُتَرْجِمُ", form: FormQuadriliteral, root: "ت ر ج م",
		active: "مُتَرْجِم", passive: "مُتَرْجَم", noun: "تَرْجَمَة",
	},
	{
		headword: "زَلْزَلَ", form: FormQuadriliteral, root: "ز ل ز ل",
		imperative: "زَلْزِلْ زَلْزِلَا زَلْزِلُوا زَلْزِلِي زَلْزِلَا زَلْزِلْنَ",
	},
	{
		headword: "وَسْوَسَ - يُوَسْوِسُ", form: FormQuadriliteral, root: "و س و س",
		active: "مُوَسْوِس",
	},
	{
		headword: "طَمْأَنَ - يُطَمْئِنُ", form: FormQuadriliteral, root: "ط م ء ن",
		present: "يُطَمْئِنُ يُطَمْئِنَانِ يُطَمْئِنُونَ تُطَمْئِنُ تُطَمْئِنَانِ يُطَمْئِنَّ تُطَمْئِنُ تُطَمْئِنَانِ تُطَمْئِنُونَ تُطَمْئِنِينَ تُطَمْئِنَانِ تُطَمْئِنَّ أُطَمْئِنُ نُطَمْئِنُ",
	},
	{
		headword: "تَدَحْرَجَ - يَتَدَحْرَجُ", form: FormQuadriliteralReflexive, root: "د ح ر ج",
		past:       "تَدَحْرَجَ تَدَحْرَجَا تَدَحْرَجُوا تَدَحْرَجَتْ تَدَحْرَجَتَا تَدَحْرَجْنَ تَدَحْرَجْتَ تَدَحْرَجْتُمَا تَدَحْرَجْتُمْ تَدَحْرَجْتِ تَدَحْرَجْتُمَا تَدَحْرَجْتُنَّ تَدَحْرَجْتُ تَدَحْرَجْنَا",
		present:    "يَتَدَحْرَجُ يَتَدَحْرَجَانِ يَتَدَحْرَجُونَ تَتَدَحْرَجُ تَتَدَحْرَجَانِ يَتَدَحْرَجْنَ تَتَدَحْرَجُ تَتَدَحْرَجَانِ تَتَدَحْرَجُونَ تَتَدَحْرَجِينَ تَتَدَحْرَجَانِ تَتَدَحْرَجْنَ أَتَدَحْرَجُ نَتَدَحْرَجُ",
		imperative: "تَدَحْرَجْ تَدَحْرَجَا تَدَحْرَجُوا تَدَحْرَجِي تَدَحْرَجَا تَدَحْرَجْنَ",
		active:     "مُتَدَحْرِج", noun: "تَدَحْرُج",
	},
	{
		headword: "اِحْمَرَّ - يَحْمَرُّ", form: 9, root: "ح م ر",
		past:       "اِحْمَرَّ اِحْمَرَّا اِحْمَرُّوا اِحْمَرَّتْ اِحْمَرَّتَا اِحْمَرَرْنَ اِحْمَرَرْتَ اِحْمَرَرْتُمَا اِحْمَرَرْتُمْ اِحْمَرَرْتِ اِحْمَرَرْتُمَا اِحْمَرَرْتُنَّ اِحْمَرَرْتُ اِحْمَرَرْنَا",
		present:    "يَحْمَرُّ يَحْمَرَّانِ يَحْمَرُّونَ تَحْمَرُّ تَحْمَرَّانِ يَحْمَرِرْنَ تَحْمَرُّ تَحْمَرَّانِ تَحْمَرُّونَ تَحْمَرِّينَ تَحْمَرَّانِ تَحْمَرِرْنَ أَحْمَرُّ نَحْمَرُّ",
		imperative: "اِحْمَرَّ اِحْمَرَّا اِحْمَرُّوا اِحْمَرِّي اِحْمَرَّا اِحْمَرِرْنَ",
		active:     "مُحْمَرّ", noun: "اِحْمِرَار",
	},
}

func TestQuadriliteralAndFormNine(t *testing.T) {
	checkGoldens(t, quadriliteralGoldens)
	verb, err := Parse("دَحْرَجَ - يُدَحْرِجُ")
	if err != nil {
		t.Fatal(err)
	}
	table, _ := Conjugate(verb)
	expectSameForms(t, "دَحْرَجَ passive", "دُحْرِجَ", table.PassivePast[0].Text)
	expectSameForms(t, "دَحْرَجَ passive", "يُدَحْرَجُ", table.PassivePresent[0].Text)
	expectSameForms(t, "دَحْرَجَ jussive", "يُدَحْرِجْ", table.Jussive[0].Text)
	for _, intransitive := range []string{"تَدَحْرَجَ - يَتَدَحْرَجُ", "اِحْمَرَّ - يَحْمَرُّ"} {
		verb, _ := Parse(intransitive)
		if table, _ := Conjugate(verb); len(table.PassivePast) != 0 || table.Passive != "" && verb.Form == 9 {
			t.Errorf("%s has a passive", intransitive)
		}
	}
	// A noun written like a four-letter verb is not read as one without a final fatha.
	if _, err := Parse("جَوْهَر"); err == nil {
		t.Error("جَوْهَر was read as a verb")
	}
}
