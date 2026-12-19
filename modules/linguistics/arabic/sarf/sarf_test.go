package sarf

import (
	"errors"
	"strings"
	"testing"

	"app/modules/linguistics/arabic"
)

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
