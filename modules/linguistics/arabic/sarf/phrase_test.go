package sarf

import (
	"errors"
	"testing"
)

// A headword that is a verb with its preposition or object is read as that verb.
func TestPhraseVerbs(t *testing.T) {
	for headword, want := range map[string]string{
		"اِبْتَعَدَ (عن)":           "اِبْتَعَدَ",
		"اِشْمَأَزَّ (مِنْ)":        "اِشْمَأَزَّ",
		"اِتَّسَعَ لِـ":             "اِتَّسَعَ",
		"اِتَّخَذَ قَرَاراً":        "اِتَّخَذَ",
		"دَرَسَ - يَدْرُسُ (عَلَى)": "دَرَسَ - يَدْرُسُ",
		"تَمَادَى - يَتَمَادَى فِي": "تَمَادَى - يَتَمَادَى",
		"دَرَسَ - يَدْرُسُ":         "دَرَسَ - يَدْرُسُ",
	} {
		_, verbText, err := ParsePhrase(headword)
		if err != nil || verbText != want {
			t.Errorf("%s: read %q (%v), want %q", headword, verbText, err, want)
		}
	}
	// A phrase that starts with a noun or a particle is not a verb.
	for _, headword := range []string{"حَتَّى لَوْ", "أَيّاً كان", "قَلَم رَصَاص", "كَتَبَ (عَلَيْهِ)"} {
		if _, verbText, err := ParsePhrase(headword); err == nil {
			t.Errorf("%s: read as the verb %q", headword, verbText)
		}
	}
	if _, _, err := ParsePhrase("كَتَبَ (عَلَيْهِ)"); !errors.Is(err, ErrNoPresent) {
		t.Errorf("a bare verb without its present keeps its refusal: %v", err)
	}
}
