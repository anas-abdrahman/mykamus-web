package arabic

import "testing"

func TestNames(t *testing.T) {
	if string([]rune{Kaf, Fatha, Ta, Fatha, Ba, Fatha}) != "كَتَبَ" {
		t.Error("the names do not spell كَتَبَ")
	}
	for _, character := range []rune{Hamza, HamzaOnAlif, HamzaUnderAlif, HamzaOnWaw, HamzaOnYa} {
		if !IsHamza(character) {
			t.Errorf("%c is a hamza", character)
		}
	}
	if IsHamza(Alif) || IsHamza(AlifMadda) {
		t.Error("a bare alif or a madda is not counted as a hamza seat")
	}
	if !IsMark(Shadda) || !IsMark(Kasratan) || IsMark(Alif) || !IsVowel(Damma) || IsVowel(Sukun) {
		t.Error("marks and vowels")
	}
}

func TestNormal(t *testing.T) {
	// Shadda first, whatever order it was typed in; tatweel dropped.
	typed := string([]rune{Ain, Fatha, Lam, Fatha, Shadda, Tatweel, Mim, Fatha})
	if got, want := Normal(typed), string([]rune{Ain, Fatha, Lam, Shadda, Fatha, Mim, Fatha}); got != want {
		t.Errorf("Normal(%q) = %q, want %q", typed, got, want)
	}
}

func TestThroatLetters(t *testing.T) {
	for _, character := range []rune{Hamza, HamzaOnAlif, Hah, Kha, Ain, Ghain, Heh} {
		if !IsThroatLetter(character) {
			t.Errorf("%c is a throat letter", character)
		}
	}
	for _, character := range []rune{Kaf, Ta, Ba, Alif, Waw} {
		if IsThroatLetter(character) {
			t.Errorf("%c is not a throat letter", character)
		}
	}
}
