package morphology

import (
	"slices"
	"testing"

	"app/models"
	"app/modules/linguistics/engine"
)

// The words a dictionary's meanings use, and how often: a root is only kept when the meanings use it.
var malayCounts = map[string]int{
	"aman": 40, "keamanan": 30, "pengamanan": 3, "mengamankan": 4, "berani": 25, "keberanian": 12, "damai": 15,
	"perdamaian": 20, "kedamaian": 10, "tahu": 30, "ketahuan": 2, "pengetahuan": 25, "menteri": 50, "teri": 1,
	"ajar": 10, "pelajar": 20, "pengajaran": 15, "ubah": 21, "rubah": 6, "mengubah": 15, "perubahan": 20,
	"kubah": 3, "tulis": 8, "menulis": 30, "nanti": 9, "anti": 12, "menanti": 4, "makan": 40, "makanan": 30,
	"kata": 50, "perkataan": 20, "berkata": 10, "selamat": 30, "keselamatan": 25,
}

func TestMalay(t *testing.T) {
	stemmer := NewStemmer(malayCounts).Prepare()
	for word, want := range map[string]string{
		"keamanan": "aman", "pengamanan": "aman", "mengamankan": "aman", "keberanian": "berani",
		"perdamaian": "damai", "kedamaian": "damai", "pengetahuan": "tahu", "menteri": "menteri", "pelajar": "ajar",
		"pengajaran": "ajar", "mengubah": "ubah", "perubahan": "ubah", "menulis": "tulis", "menanti": "nanti",
		"makanan": "makan", "perkataan": "kata", "keselamatan": "selamat", "Keamanan": "aman", "rubah": "rubah",
		"mengamankannya": "aman",
	} {
		if got := stemmer.Stem(word); got != want {
			t.Errorf("%s: %s, want %s", word, got, want)
		}
	}
}

// Words that only look built on a shorter word stay as they are, and Malay's rules for putting affixes together hold.
func TestMalayRules(t *testing.T) {
	counts := map[string]int{
		// A root the meanings never use alone, shown by its family.
		"merampas": 36, "perampas": 7, "perampasan": 3, "dirampas": 4, "rampasan": 5,
		// Words that are no prefix and root.
		"kepala": 179, "pala": 2, "perang": 128, "rang": 1, "berperang": 9, "peperangan": 8, "memerangi": 5,
		"diperangi": 3, "perdana": 20, "dana": 15, "abadi": 24, "abad": 7, "teman": 60, "man": 25,
		// meN-…-kan, never meN-…-an; meng- before a vowel, not men- before g.
		"mengatakan": 30, "kata": 400, "katak": 5, "berkata": 10, "perkataan": 20,
		"mengubah": 38, "ubah": 1, "kubah": 9, "gubah": 3, "berubah": 40, "perubahan": 30, "diubah": 10,
		"menggubah": 4,
		"tua":       100, "ketua": 80,
	}
	stemmer := NewStemmer(counts).Prepare()
	for word, want := range map[string]string{
		"merampas": "rampas", "perampas": "rampas", "perampasan": "rampas", "kepala": "kepala", "perang": "perang",
		"perdana": "perdana", "abadi": "abadi", "teman": "teman", "mengatakan": "kata", "mengubah": "ubah",
		"perubahan": "ubah", "berubah": "ubah", "ketua": "tua",
	} {
		if got := stemmer.Stem(word); got != want {
			t.Errorf("%s: %s, want %s", word, got, want)
		}
	}
}

// The stemmer is the Malay morphology engine: it reads the root of each word of a text.
func TestAnalyze(t *testing.T) {
	var analyzer engine.Engine = NewStemmer(malayCounts).Prepare()
	result := analyzer.Analyze("Pelajar menulis, demi keamanan.")
	if result.Language != models.LanguageMalay || result.Engine != engine.Morphology {
		t.Fatalf("got %s %s", result.Language, result.Engine)
	}
	roots := []string{}
	for _, reading := range result.Readings {
		roots = append(roots, reading.Features[engine.FeatureRoot])
	}
	if want := []string{"ajar", "tulis", "demi", "aman"}; !slices.Equal(roots, want) {
		t.Errorf("roots %q, want %q", roots, want)
	}
}
