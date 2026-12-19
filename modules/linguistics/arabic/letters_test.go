package arabic

import "testing"

func TestSplitAndJoin(t *testing.T) {
	letters := Split("كَتَبَ")
	if len(letters) != 3 || letters[0].Character != Kaf || !letters[0].HasMark(Fatha) || letters[2].VowelMark() != Fatha {
		t.Fatalf("Split: %+v", letters)
	}
	if got := Join(letters); got != "كَتَبَ" {
		t.Errorf("Join: %q", got)
	}
	// Marks written before any letter belong to none, and marks come out in the order Normal gives.
	if got := Join(Split("ـَ")); got != "" {
		t.Errorf("a mark alone: %q", got)
	}
	if got := Join(Split("شَّ")); got != Normal("شَّ") {
		t.Errorf("order of marks: %q", got)
	}
}

func TestLetterMarks(t *testing.T) {
	sukun := Letter{Character: Lam, Marks: []rune{Sukun}}
	if sukun.VowelMark() != 0 || sukun.OwnMark() != Sukun {
		t.Errorf("sukun: vowel %q own %q", sukun.VowelMark(), sukun.OwnMark())
	}
	if !(Letter{Character: Waw}).IsLongVowel() || sukun.IsLongVowel() || (Letter{Character: Waw, Marks: []rune{Fatha}}).IsLongVowel() {
		t.Error("IsLongVowel")
	}
}

func TestIsPhrase(t *testing.T) {
	for headword, want := range map[string]bool{"كَتَبَ": false, "كَتَبَ (عَلَى)": true, "كَتَبَ، دَوَّنَ": true, "كَتَبَ - يَكْتُبُ": true} {
		if got := IsPhrase(headword); got != want {
			t.Errorf("IsPhrase(%q) = %v", headword, got)
		}
	}
	if IsPhrase("كَتَبَ-") || !IsPhraseOrFormList("كَتَبَ-") {
		t.Error("a hyphen is a form list, not a phrase")
	}
}

func TestComposeAndUnknownWeakText(t *testing.T) {
	if got := Compose(Kaf, Fatha, "تَب"); got != "كَتَب" {
		t.Errorf("Compose: %q", got)
	}
	if UnknownWeakText != "و/ي" {
		t.Errorf("UnknownWeakText: %q", UnknownWeakText)
	}
}
