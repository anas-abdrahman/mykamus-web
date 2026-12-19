package morphology

import (
	"testing"

	"app/models"
	"app/modules/linguistics/engine"
)

// The words of a small dictionary, enough for the stemmer to find these roots.
var engineCounts = map[string]int{
	"tulis": 30, "menulis": 20, "menuliskan": 3, "penulis": 10, "ajar": 10, "pelajar": 20, "belajar": 15,
	"pelajaran": 12, "aman": 40, "keamanan": 30, "kanak": 2, "lari": 20, "berlari": 10, "sayur": 15,
	"sayuran": 4, "lauk": 6, "kerja": 50, "bekerja": 20, "pekerjaan": 15, "buku": 40, "rumah": 40,
}

func TestRead(t *testing.T) {
	malay := NewEngine(NewStemmer(engineCounts).Prepare())
	for word, want := range map[string]struct {
		root, affixes string
		reduplication Reduplication
	}{
		"menuliskan":    {"tulis", "meN- -kan", ""},
		"Penulis":       {"tulis", "peN-", ""},
		"belajar":       {"ajar", "ber-", ""},
		"pelajaran":     {"ajar", "per- -an", ""},
		"keamanannya":   {"aman", "ke- -an -nya", ""},
		"bekerja":       {"kerja", "ber-", ""},
		"pekerjaan":     {"kerja", "per- -an", ""},
		"bukunyalah":    {"buku", "-nya -lah", ""},
		"rumah":         {"rumah", "", ""},
		"kanak-kanak":   {"kanak", "", Full},
		"berlari-lari":  {"lari", "ber-", Full},
		"sayur-sayuran": {"sayur", "-an", Full},
		"lauk-pauk":     {"lauk", "", Rhyming},
	} {
		analysis := malay.Read(word)
		if !analysis.Explained || analysis.Root != want.root || analysis.Affixes.String() != want.affixes ||
			analysis.Reduplication != want.reduplication {
			t.Errorf("%s: %+v, want %+v", word, analysis, want)
		}
	}
}

func TestEngineAnalyze(t *testing.T) {
	var malay engine.Engine = NewEngine(NewStemmer(engineCounts).Prepare())
	result := malay.Analyze("Pelajar menuliskan buku.")
	if result.Language != models.LanguageMalay || result.Engine != engine.Morphology || len(result.Readings) != 3 {
		t.Fatalf("got %+v", result)
	}
	writes := result.Readings[1]
	if writes.Text != "menuliskan" || writes.Features[engine.FeatureRoot] != "tulis" ||
		writes.Features[FeatureAffixes] != "meN- -kan" || writes.Features[FeaturePrefix] != "meN-" ||
		writes.Features[FeatureSuffix] != "-kan" || writes.Confidence != engine.Likely {
		t.Errorf("got %+v", writes)
	}
	if _, hasPrefix := result.Readings[2].Features[FeaturePrefix]; hasPrefix {
		t.Errorf("buku has no prefix: %+v", result.Readings[2])
	}
	notes := 0
	for _, finding := range result.Findings {
		if finding.Span == writes.Span {
			notes++
		}
	}
	if notes != 3 || len(result.Mistakes()) != 0 {
		t.Errorf("menuliskan: %d notes, %d mistakes; want 3 notes and no mistakes", notes, len(result.Mistakes()))
	}

	// A word written against the rules (t not swallowed) is read with its root alone, and said to be unknown.
	misspelt := malay.Analyze("pentulis")
	reading := misspelt.Readings[0]
	if reading.Features[engine.FeatureRoot] != "tulis" || reading.Confidence != engine.Unknown ||
		len(misspelt.Findings) != 1 || misspelt.Findings[0].Rule != RuleUnexplained {
		t.Errorf("got %+v", misspelt)
	}
}
