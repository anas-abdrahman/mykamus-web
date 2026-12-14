package wordforms

import "testing"

var dictionary = []Entry{
	{1, "تَعَلَّمَ - يَتَعَلَّمُ"}, {2, "عَلِمَ - يَعْلَمُ"}, {3, "عَلَّمَ - يُعَلِّمُ"}, {4, "اِسْتَغْفَرَ - يَسْتَغْفِرُ"},
	{5, "كَتَبَ - يَكْتُبُ"}, {6, "قَالَ - يَقُولُ"}, {7, "قَلَم"}, {8, "وَعَدَ - يَعِدُ"},
}

// Each word a reader may meet is found under the verb it comes from, with its tense and pronoun.
func TestFind(t *testing.T) {
	index := Build(dictionary)
	for word, want := range map[string]struct {
		entry         int64
		kind, pronoun string
	}{
		"تَعَلَّمْتُمْ":       {1, "madi", "أَنْتُمْ"},
		"تعلمتم":              {1, "madi", "أَنْتُمْ"},
		"يَسْتَغْفِرُونَ":     {4, "mudari'", "هُمْ"},
		"وَيَسْتَغْفِرُونَهُ": {4, "mudari'", "هُمْ"},
		"سَيَكْتُبُ":          {5, "mudari'", "هُوَ"},
		"قُلْ":                {6, "amr", "أَنْتَ"},
		"مَكْتُوب":            {5, "ism maf'ul", ""},
		"عُلِّمَ":             {3, "madi majhul", "هُوَ"},
		"يَعِدُكُمْ":          {8, "mudari'", "هُوَ"},
	} {
		found := index.Find(word, 10)
		hit := false
		for _, match := range found {
			if match.EntryID == want.entry && match.Kind == want.kind && match.Pronoun == want.pronoun {
				hit = true
			}
		}
		if !hit {
			t.Errorf("%s: %+v, want entry %d %s %s", word, found, want.entry, want.kind, want.pronoun)
		}
	}
	// Marks written narrow the answer: عَلِمَ is not عَلَّمَ.
	for _, match := range index.Find("عَلَّمْتُ", 10) {
		if match.EntryID == 2 {
			t.Errorf("عَلَّمْتُ found عَلِمَ: %+v", match)
		}
	}
	for _, word := range []string{"", "قلم", "كتاب الله", "zzz"} {
		if found := index.Find(word, 10); len(found) != 0 {
			t.Errorf("%q: %+v", word, found)
		}
	}
}
