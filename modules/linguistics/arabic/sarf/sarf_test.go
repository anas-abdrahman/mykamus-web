package sarf

import (
	"errors"
	"strings"
	"testing"

	"app/modules/linguistics/arabic"
)

// golden is a verb as a sarf book writes it. Past and present list the fourteen persons in the order of Persons,
// imperative the six of the second person. These are the cases an Arabic teacher should check first.
type golden struct {
	headword                  string
	form                      int
	root                      string
	past, present, imperative string
	active, passive, noun     string
}

var goldens = []golden{
	{
		headword: "كَتَبَ - يَكْتُبُ", form: 1, root: "ك ت ب",
		past:       "كَتَبَ كَتَبَا كَتَبُوا كَتَبَتْ كَتَبَتَا كَتَبْنَ كَتَبْتَ كَتَبْتُمَا كَتَبْتُمْ كَتَبْتِ كَتَبْتُمَا كَتَبْتُنَّ كَتَبْتُ كَتَبْنَا",
		present:    "يَكْتُبُ يَكْتُبَانِ يَكْتُبُونَ تَكْتُبُ تَكْتُبَانِ يَكْتُبْنَ تَكْتُبُ تَكْتُبَانِ تَكْتُبُونَ تَكْتُبِينَ تَكْتُبَانِ تَكْتُبْنَ أَكْتُبُ نَكْتُبُ",
		imperative: "اُكْتُبْ اُكْتُبَا اُكْتُبُوا اُكْتُبِي اُكْتُبَا اُكْتُبْنَ",
		active:     "كَاتِب", passive: "مَكْتُوب",
	},
	{
		headword: "ضَرَبَ - يَضْرِبُ", form: 1, root: "ض ر ب",
		past:       "ضَرَبَ ضَرَبَا ضَرَبُوا ضَرَبَتْ ضَرَبَتَا ضَرَبْنَ ضَرَبْتَ ضَرَبْتُمَا ضَرَبْتُمْ ضَرَبْتِ ضَرَبْتُمَا ضَرَبْتُنَّ ضَرَبْتُ ضَرَبْنَا",
		present:    "يَضْرِبُ يَضْرِبَانِ يَضْرِبُونَ تَضْرِبُ تَضْرِبَانِ يَضْرِبْنَ تَضْرِبُ تَضْرِبَانِ تَضْرِبُونَ تَضْرِبِينَ تَضْرِبَانِ تَضْرِبْنَ أَضْرِبُ نَضْرِبُ",
		imperative: "اِضْرِبْ اِضْرِبَا اِضْرِبُوا اِضْرِبِي اِضْرِبَا اِضْرِبْنَ",
		active:     "ضَارِب", passive: "مَضْرُوب",
	},
	{
		headword: "فَتَحَ - يَفْتَحُ", form: 1, root: "ف ت ح",
		imperative: "اِفْتَحْ اِفْتَحَا اِفْتَحُوا اِفْتَحِي اِفْتَحَا اِفْتَحْنَ",
		active:     "فَاتِح", passive: "مَفْتُوح",
	},
	{
		headword: "عَلِمَ - يَعْلَمُ", form: 1, root: "ع ل م",
		past:    "عَلِمَ عَلِمَا عَلِمُوا عَلِمَتْ عَلِمَتَا عَلِمْنَ عَلِمْتَ عَلِمْتُمَا عَلِمْتُمْ عَلِمْتِ عَلِمْتُمَا عَلِمْتُنَّ عَلِمْتُ عَلِمْنَا",
		present: "يَعْلَمُ يَعْلَمَانِ يَعْلَمُونَ تَعْلَمُ تَعْلَمَانِ يَعْلَمْنَ تَعْلَمُ تَعْلَمَانِ تَعْلَمُونَ تَعْلَمِينَ تَعْلَمَانِ تَعْلَمْنَ أَعْلَمُ نَعْلَمُ",
	},
	{
		headword: "حَسِبَ - يَحْسِبُ", form: 1, root: "ح س ب",
		imperative: "اِحْسِبْ اِحْسِبَا اِحْسِبُوا اِحْسِبِي اِحْسِبَا اِحْسِبْنَ",
	},
	{
		headword: "كَرُمَ - يَكْرُمُ", form: 1, root: "ك ر م",
		past: "كَرُمَ كَرُمَا كَرُمُوا كَرُمَتْ كَرُمَتَا كَرُمْنَ كَرُمْتَ كَرُمْتُمَا كَرُمْتُمْ كَرُمْتِ كَرُمْتُمَا كَرُمْتُنَّ كَرُمْتُ كَرُمْنَا",
	},
	// The last root letter is the letter of the ending: written once, with a shadda.
	{
		headword: "سَكَنَ - يَسْكُنُ", form: 1, root: "س ك ن",
		past:       "سَكَنَ سَكَنَا سَكَنُوا سَكَنَتْ سَكَنَتَا سَكَنَّ سَكَنْتَ سَكَنْتُمَا سَكَنْتُمْ سَكَنْتِ سَكَنْتُمَا سَكَنْتُنَّ سَكَنْتُ سَكَنَّا",
		present:    "يَسْكُنُ يَسْكُنَانِ يَسْكُنُونَ تَسْكُنُ تَسْكُنَانِ يَسْكُنَّ تَسْكُنُ تَسْكُنَانِ تَسْكُنُونَ تَسْكُنِينَ تَسْكُنَانِ تَسْكُنَّ أَسْكُنُ نَسْكُنُ",
		imperative: "اُسْكُنْ اُسْكُنَا اُسْكُنُوا اُسْكُنِي اُسْكُنَا اُسْكُنَّ",
	},
	{
		headword: "سَكَتَ - يَسْكُتُ", form: 1, root: "س ك ت",
		past: "سَكَتَ سَكَتَا سَكَتُوا سَكَتَتْ سَكَتَتَا سَكَتْنَ سَكَتَّ سَكَتُّمَا سَكَتُّمْ سَكَتِّ سَكَتُّمَا سَكَتُّنَّ سَكَتُّ سَكَتْنَا",
	},
	{
		headword: "عَلَّمَ - يُعَلِّمُ", form: 2, root: "ع ل م",
		past:       "عَلَّمَ عَلَّمَا عَلَّمُوا عَلَّمَتْ عَلَّمَتَا عَلَّمْنَ عَلَّمْتَ عَلَّمْتُمَا عَلَّمْتُمْ عَلَّمْتِ عَلَّمْتُمَا عَلَّمْتُنَّ عَلَّمْتُ عَلَّمْنَا",
		present:    "يُعَلِّمُ يُعَلِّمَانِ يُعَلِّمُونَ تُعَلِّمُ تُعَلِّمَانِ يُعَلِّمْنَ تُعَلِّمُ تُعَلِّمَانِ تُعَلِّمُونَ تُعَلِّمِينَ تُعَلِّمَانِ تُعَلِّمْنَ أُعَلِّمُ نُعَلِّمُ",
		imperative: "عَلِّمْ عَلِّمَا عَلِّمُوا عَلِّمِي عَلِّمَا عَلِّمْنَ",
		active:     "مُعَلِّم", passive: "مُعَلَّم", noun: "تَعْلِيم",
	},
	{
		headword: "قَاتَلَ - يُقَاتِلُ", form: 3, root: "ق ت ل",
		imperative: "قَاتِلْ قَاتِلَا قَاتِلُوا قَاتِلِي قَاتِلَا قَاتِلْنَ",
		active:     "مُقَاتِل", passive: "مُقَاتَل", noun: "مُقَاتَلَة",
	},
	{
		headword: "أَخْرَجَ - يُخْرِجُ", form: 4, root: "خ ر ج",
		present:    "يُخْرِجُ يُخْرِجَانِ يُخْرِجُونَ تُخْرِجُ تُخْرِجَانِ يُخْرِجْنَ تُخْرِجُ تُخْرِجَانِ تُخْرِجُونَ تُخْرِجِينَ تُخْرِجَانِ تُخْرِجْنَ أُخْرِجُ نُخْرِجُ",
		imperative: "أَخْرِجْ أَخْرِجَا أَخْرِجُوا أَخْرِجِي أَخْرِجَا أَخْرِجْنَ",
		active:     "مُخْرِج", passive: "مُخْرَج", noun: "إِخْرَاج",
	},
	{
		headword: "تَعَلَّمَ - يَتَعَلَّمُ", form: 5, root: "ع ل م",
		imperative: "تَعَلَّمْ تَعَلَّمَا تَعَلَّمُوا تَعَلَّمِي تَعَلَّمَا تَعَلَّمْنَ",
		active:     "مُتَعَلِّم", passive: "مُتَعَلَّم", noun: "تَعَلُّم",
	},
	{
		headword: "تَبَادَلَ - يَتَبَادَلُ", form: 6, root: "ب د ل",
		active: "مُتَبَادِل", passive: "مُتَبَادَل", noun: "تَبَادُل",
	},
	{
		headword: "اِنْكَسَرَ - يَنْكَسِرُ", form: 7, root: "ك س ر",
		imperative: "اِنْكَسِرْ اِنْكَسِرَا اِنْكَسِرُوا اِنْكَسِرِي اِنْكَسِرَا اِنْكَسِرْنَ",
		active:     "مُنْكَسِر", passive: "مُنْكَسَر", noun: "اِنْكِسَار",
	},
	{
		headword: "اِجْتَمَعَ - يَجْتَمِعُ", form: 8, root: "ج م ع",
		past:       "اِجْتَمَعَ اِجْتَمَعَا اِجْتَمَعُوا اِجْتَمَعَتْ اِجْتَمَعَتَا اِجْتَمَعْنَ اِجْتَمَعْتَ اِجْتَمَعْتُمَا اِجْتَمَعْتُمْ اِجْتَمَعْتِ اِجْتَمَعْتُمَا اِجْتَمَعْتُنَّ اِجْتَمَعْتُ اِجْتَمَعْنَا",
		imperative: "اِجْتَمِعْ اِجْتَمِعَا اِجْتَمِعُوا اِجْتَمِعِي اِجْتَمِعَا اِجْتَمِعْنَ",
		active:     "مُجْتَمِع", passive: "مُجْتَمَع", noun: "اِجْتِمَاع",
	},
	{
		headword: "اِسْتَخْرَجَ", form: 10, root: "خ ر ج",
		present:    "يَسْتَخْرِجُ يَسْتَخْرِجَانِ يَسْتَخْرِجُونَ تَسْتَخْرِجُ تَسْتَخْرِجَانِ يَسْتَخْرِجْنَ تَسْتَخْرِجُ تَسْتَخْرِجَانِ تَسْتَخْرِجُونَ تَسْتَخْرِجِينَ تَسْتَخْرِجَانِ تَسْتَخْرِجْنَ أَسْتَخْرِجُ نَسْتَخْرِجُ",
		imperative: "اِسْتَخْرِجْ اِسْتَخْرِجَا اِسْتَخْرِجُوا اِسْتَخْرِجِي اِسْتَخْرِجَا اِسْتَخْرِجْنَ",
		active:     "مُسْتَخْرِج", passive: "مُسْتَخْرَج", noun: "اِسْتِخْرَاج",
	},
}

// cellTexts writes the forms of a row with spaces between them.
func cellTexts(cells []Cell) string {
	forms := make([]string, len(cells))
	for index, cell := range cells {
		forms[index] = cell.Text
	}
	return strings.Join(forms, " ")
}

// expectSameForms compares the forms the rules wrote with the ones a sarf book writes, form by form.
func expectSameForms(t *testing.T, what, expected, written string) {
	t.Helper()
	if expected == "" {
		return
	}
	expectedForms, writtenForms := strings.Fields(arabic.Normal(expected)), strings.Fields(written)
	if len(expectedForms) != len(writtenForms) {
		t.Errorf("%s: %d forms, want %d: %s", what, len(writtenForms), len(expectedForms), written)
		return
	}
	for index := range expectedForms {
		if expectedForms[index] != writtenForms[index] {
			t.Errorf("%s, form %d: %s, want %s", what, index+1, writtenForms[index], expectedForms[index])
		}
	}
}

func TestGoldenVerbs(t *testing.T) {
	checkGoldens(t, goldens)
}

// checkGoldens conjugates each golden headword and compares every form with the sarf book.
func checkGoldens(t *testing.T, goldens []golden) {
	t.Helper()
	for _, expected := range goldens {
		verb, err := Parse(expected.headword)
		if err != nil {
			t.Errorf("%s: %v", expected.headword, err)
			continue
		}
		table, err := Conjugate(verb)
		if err != nil {
			t.Errorf("%s: %v", expected.headword, err)
			continue
		}
		if table.Form != expected.form || table.Root != expected.root {
			t.Errorf("%s: form %d root %s, want form %d root %s",
				expected.headword, table.Form, table.Root, expected.form, expected.root)
		}
		expectSameForms(t, expected.headword+" past", expected.past, cellTexts(table.Past))
		expectSameForms(t, expected.headword+" present", expected.present, cellTexts(table.Present))
		expectSameForms(t, expected.headword+" imperative", expected.imperative, cellTexts(table.Imperative))
		expectSameForms(t, expected.headword+" active participle", expected.active, table.Active)
		expectSameForms(t, expected.headword+" passive participle", expected.passive, table.Passive)
		expectSameForms(t, expected.headword+" verbal noun", expected.noun, table.Noun)
		if expected.form == 1 && table.Noun != "" {
			t.Errorf("%s: a verbal noun of form 1 was made by rule: %s", expected.headword, table.Noun)
		}
	}
}

// What the rules do not cover is refused, never guessed.
func TestRefusals(t *testing.T) {
	for headword, want := range map[string]error{
		"أَعْلَى":     ErrNeedsPresent, // also the noun "higher"
		"أَدْنَى":     ErrNeedsPresent,
		"آمَنَ":       ErrAmbiguous, // form 3 or form 4 of أ م ن: the present tells
		"رَدَّ":       ErrNoPresent, // a doubled past alone does not show its bab
		"شَدَدَ":      ErrNoPresent,
		"كَتَبَ":      ErrNoPresent, // bab unknown
		"كتب - يكتب":  ErrVowel,     // no vowels
		"مَدْرَسَة":   ErrNotVerb,
		"أَكْبَر":     ErrNotVerb, // a noun written like form 4
		"أَحْمَدُ":    ErrNotVerb,
		"كَرَّة":      ErrNotVerb, // a noun: no verb ends in ta marbuta
		"طَابَة":      ErrNotVerb,
		"عَالَم":      ErrNotVerb, // a noun written like form 3
		"اِسْتَبْرَق": ErrNotVerb, // a noun written like form 10
		"أَيّاً":      ErrNotVerb, // tanwin: a noun
		"حَتَّى":      ErrNotVerb, // a particle, written like form 2
		"قَلَم":       ErrNoPresent,
		"أَطْيَبَ":    ErrNeedsPresent, // the noun أَطْيَب is written like form 4 of a verb with a ya in the middle
		"أَخْلَى الطَّرِيقَ لِـ": ErrNotVerb,
	} {
		_, err := Parse(headword)
		if !errors.Is(err, want) {
			t.Errorf("%s: %v, want %v", headword, err, want)
		}
	}
	if _, err := Conjugate(Verb{Form: 1, Root: [3]rune{arabic.Mim, arabic.Dal, arabic.Dal}, PastVowel: arabic.Fatha, PresentVowel: arabic.Damma}); !errors.Is(err, ErrDoubled) {
		t.Errorf("doubled: %v", err)
	}
	if _, err := Conjugate(Verb{Form: 9, Root: [3]rune{arabic.Hah, arabic.Mim, arabic.Ra}}); !errors.Is(err, ErrForm) {
		t.Errorf("form 9: %v", err)
	}
}

func TestWrittenVariantsOfTheSameVerb(t *testing.T) {
	for _, headword := range []string{"اِسْتَخْرَجَ", "إسْتَخْرَجَ", "اسْتَخْرَجَ", "اِسْتَخْرَجَ - يَسْتَخْرِجُ", "اِسْتَخْرَجَ - يَسْتَخْرِجُ"} {
		verb, err := Parse(headword)
		if err != nil || verb.Form != 10 {
			t.Errorf("%q: %+v %v", headword, verb, err)
		}
	}
	// A fatha left out before a long alif is the same verb.
	for _, headword := range []string{"اِجْتازَ", "اِخْتارَ - يَخْتارُ", "اِسْتَدْعى - يَسْتَدْعِي"} {
		if _, err := Parse(headword); err != nil {
			t.Errorf("%q: %v", headword, err)
		}
	}
	// Long vowels written with a sukun are the same verb.
	for _, headword := range []string{"قَالَ - يَقُوْلُ", "بَاعَ - يَبِيْعُ", "رَمَى - يَرْمِيْ", "دَعَا - يَدْعُوْ"} {
		if _, err := Parse(headword); err != nil {
			t.Errorf("%q: %v", headword, err)
		}
	}
	// A present that does not belong to the past is refused.
	if _, err := Parse("عَلَّمَ - يَعْلَمُ"); err == nil {
		t.Error("a mismatched present was accepted")
	}
}

// A bare verb whose present lacks the vowel of its bab goes to the admin with its past, as one without a present does.
func TestBabUnknown(t *testing.T) {
	for headword, want := range map[string]string{
		"أَبَرَ":           "أَبَرَ",
		"دَحَضَ - يَدْحضُ": "دَحَضَ",
		"نَسَخَ - ينسخ":    "نَسَخَ",
		"كَلَّ - يكلّ":     "كَلَّ",
	} {
		if pastText, ok := BabUnknown(headword); !ok || pastText != want {
			t.Errorf("%s: %q %v, want %q", headword, pastText, ok, want)
		}
	}
	for _, headword := range []string{"كَتَبَ - يَكْتُبُ", "كتب - يكتب", "أَكْرَمَ", "قَلَم"} {
		if pastText, ok := BabUnknown(headword); ok {
			t.Errorf("%s: sent to the admin as %q", headword, pastText)
		}
	}
	// Marks left out are not held against a verb whose form fixes them; marks written must be right.
	for headword, want := range map[string]error{
		"أتْقَنَ - يُتْقِنُ": nil,
		"أكْرَمَ":            nil,
		"نَاوَرَ - يناور":    nil,
		"عَلِمَ - يُعَلِّمُ": ErrVowel,
		"كَادَ - يَكِادُ":    ErrVowel,
	} {
		if _, err := Parse(headword); !errors.Is(err, want) && !(want == nil && err == nil) {
			t.Errorf("%s: %v, want %v", headword, err, want)
		}
	}
}

// A fatha typed after the alif of لا belongs to the lam.
func TestFathaTypedAfterAlif(t *testing.T) {
	for _, headword := range []string{"لاَمَسَ - يُلاَمِسُ", "تَلاَعَبَ - يَتَلاَعَبُ", "لاَمَ - يَلُوْمُ"} {
		if _, err := Parse(headword); err != nil {
			t.Errorf("%s: %v", headword, err)
		}
	}
	if got := fathaBeforeAlif("لاَمَسَ"); got != "لَامَسَ" {
		t.Errorf("لاَمَسَ is written %s", got)
	}
}
