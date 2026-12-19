package sarf

import (
	"testing"

	"app/modules/linguistics/arabic"
)

// Headwords written in the passive, read as the verb they are the passive of.
func TestMajhulHeadwords(t *testing.T) {
	cases := []struct {
		headword, passivePast, passivePresent, past, participle string
		form                                                    int
		activeUnknown                                           bool
	}{
		{"أُغْمِيَ عَلَيْهِ", "أُغْمِيَ", "يُغْمَى", "أَغْمَى", "مُغْمًى", 4, false},
		{"أُعْجِبَ بِـ", "أُعْجِبَ", "يُعْجَبُ", "أَعْجَبَ", "مُعْجَب", 4, false},
		{"أُصِيبَ بِـ", "أُصِيبَ", "يُصَابُ", "أَصَابَ", "مُصَاب", 4, false},
		{"اُضْطُرَّ", "اُضْطُرَّ", "يُضْطَرُّ", "اِضْطَرَّ", "مُضْطَرّ", 8, false},
		{"بُوْيِعَ", "بُويِعَ", "يُبَايَعُ", "بَايَعَ", "مُبَايَع", 3, false},
		{"أُوجِدَ", "أُوجِدَ", "يُوجَدُ", "أَوْجَدَ", "مُوجَد", 4, false},
		{"بُطِنَ - يُبْطَنُ", "بُطِنَ", "يُبْطَنُ", "", "مَبْطُون", 1, true},
		{"قِيلَ", "قِيلَ", "يُقَالُ", "", "", 1, true},
		{"دُعِيَ", "دُعِيَ", "يُدْعَى", "", "", 1, true},
	}
	for _, expected := range cases {
		verb, _, err := ParsePhrase(expected.headword)
		if err != nil {
			t.Errorf("%s: %v", expected.headword, err)
			continue
		}
		table, err := Conjugate(verb)
		if err != nil {
			t.Errorf("%s: %v", expected.headword, err)
			continue
		}
		past := ""
		if len(table.Past) > 0 {
			past = table.Past[0].Text
		}
		same := func(made, want string) bool { return made == arabic.Normal(want) }
		if table.Form != expected.form || !table.Majhul || table.ActiveUnknown != expected.activeUnknown ||
			!same(table.PassivePast[0].Text, expected.passivePast) || !same(table.PassivePresent[0].Text, expected.passivePresent) ||
			!same(past, expected.past) || !same(table.Passive, expected.participle) {
			t.Errorf("%s: form %d, active unknown %v, %s %s, past %q, participle %q", expected.headword, table.Form,
				table.ActiveUnknown, table.PassivePast[0].Text, table.PassivePresent[0].Text, past, table.Passive)
		}
		if table.Notes[0].Rule != "Entri majhul" {
			t.Errorf("%s: the first note is %s", expected.headword, table.Notes[0].Rule)
		}
	}
	// Nouns that start with a damma are not passives.
	for _, headword := range []string{"مُعَلِّم", "كُرَة", "قُرْآن", "ثُمَّ", "رُبَّ", "هُنَّ", "كُلَّ", "دُونَ", "دُوْنَ",
		"طُوْلَ", "حِيْنَ", "تِيْكَ"} {
		if _, verbText, err := ParsePhrase(headword); err == nil {
			t.Errorf("%s: read as the verb %q", headword, verbText)
		}
	}
}

// Forms and Conjugate agree on the passive participle of a verb read from its passive: it is empty when a weak root
// letter is not shown, so a caller that indexes the forms never gets a word made of a zero letter.
func TestFormsKeepPassiveParticipleOnlyWhenKnown(t *testing.T) {
	for headword, wantPassive := range map[string]string{"دُعِيَ": "", "بُطِنَ - يُبْطَنُ": "مَبْطُون"} {
		verb, _, err := ParsePhrase(headword)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		conjugated, err := Conjugate(verb)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		forms, err := Forms(verb)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		if conjugated.Passive != arabic.Normal(wantPassive) || forms.Passive != conjugated.Passive {
			t.Errorf("%s: Conjugate gives %q and Forms %q, want %q", headword, conjugated.Passive, forms.Passive, wantPassive)
		}
	}
}
