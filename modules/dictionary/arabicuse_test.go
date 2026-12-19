package dictionary

import (
	"testing"

	"app/models"
)

// Two spellings of the same letters are one word unless their marks say otherwise.
func TestSpellingsAgree(t *testing.T) {
	for _, pair := range []struct {
		first, second string
		agree         bool
	}{
		{"قَدِيم", "قَدِيْم", true},  // a sukun on a long vowel is often left out
		{"حَوْل", "حَوْلَ", true},    // the last vowel is the case
		{"حَوْل", "حَوَّلَ", false},  // a year, to turn
		{"خَلَق", "خُلُق", false},    // worn, character
		{"خَلَق", "خَلْق", false},    // worn, creation
		{"كَتَبَ", "كتب", true},      // without marks it may be either
		{"القَدِيم", "قَدِيم", true}, // as the article is taken off
	} {
		first, second := spellingOf(pair.first).withoutArticle(), spellingOf(pair.second).withoutArticle()
		if got := first.agrees(second); got != pair.agree {
			t.Errorf("%s and %s agree: %v", pair.first, pair.second, got)
		}
	}
}

// A word's use is counted by the spellings that are it: حَوْل (a year) is not used as often as حَوَّلَ (to turn), and a
// spelling without marks says nothing.
func TestCommonnessCountsTheWordTheMarksSay(t *testing.T) {
	words := New([]Record{
		record(1, "حول", models.Content{Arabic: "حَوْل", English: "Year"}),
		record(2, "حول", models.Content{Arabic: "حَوَّلَ", English: "To Turn"}),
		record(3, "حول", models.Content{Arabic: "حَوَّلَ اِتِّجَاهَهُ", English: "To Turn Away"}),
		record(4, "حول", models.Content{Arabic: "حَوَّلَ الأَمْوَال", English: "To Transfer Money"}),
		record(5, "حول", models.Content{Arabic: "حول العالم", English: "Around The World"}),
	})
	// حَوْل is written once and حَوَّلَ three times, a quarter each.
	if used := words.commonness(words.Find(1)); used != 2 {
		t.Errorf("حَوْل: %d", used)
	}
	if used := words.commonness(words.Find(2)); used != 3 {
		t.Errorf("حَوَّلَ: %d", used)
	}
}

// A later sense that gives in English what the first sense gives only in Malay is the first sense in English.
func TestSenseThatRepeatsTheFirstIsFirst(t *testing.T) {
	words := New([]Record{
		record(1, "قديم", models.Content{Arabic: "قَدِيْم", Malay: "Yang Tua, Kuno"}),
		record(2, "قديم", models.Content{Arabic: "قَدِيْم", Malay: "Yang Lama, Kuno", English: "Old, Ancient"}),
		record(3, "عادي", models.Content{Arabic: "عَادِيّ", Malay: "Yang Biasa"}),
		record(4, "عادي", models.Content{Arabic: "عَادِيّ", Malay: "Yang Lama, Purba", English: "Old, Ancient"}),
	})
	words.withSenses([]senseRow{{1, 1, 1}, {2, 1, 2}, {3, 3, 1}, {4, 3, 2}}, nil)
	if place := words.senseIn(words.Find(2), English); place != 1 {
		t.Errorf("قَدِيْم, old: %d", place)
	}
	if place := words.senseIn(words.Find(4), English); place != 2 {
		t.Errorf("عَادِيّ, old: %d", place)
	}
	if place := words.senseIn(words.Find(2), Malay); place != 2 {
		t.Errorf("قَدِيْم, lama: %d", place)
	}
}
