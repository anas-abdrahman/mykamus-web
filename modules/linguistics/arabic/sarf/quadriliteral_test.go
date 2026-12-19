package sarf

import "testing"

func TestQuadriliteralAndFormNine(t *testing.T) {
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
