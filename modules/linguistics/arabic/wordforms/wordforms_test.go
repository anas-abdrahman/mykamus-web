package wordforms

import (
	"strings"
	"testing"

	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/sarf"
)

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
	// A word written with marks no form carries is not one of them, though its letters are: شَهِيّ is not شَهَّى.
	withShaha := Build(append(dictionary, Entry{9, "شَهَّى - يُشَهِّي"}))
	if found := withShaha.Find("شَهِيّ", 10); len(found) != 0 {
		t.Errorf("شَهِيّ: %+v", found)
	}
	if found := withShaha.Find("شهي", 10); len(found) == 0 {
		t.Error("شهي without marks finds nothing")
	}
	// A hamza written is kept to: بَأْس is not بَاسّ of بَسَّ, nor بأس without marks; the seat may move with tasrif.
	withHamza := Build(append(dictionary, Entry{10, "بَسَّ - يَبُسُّ"}, Entry{11, "سَأَلَ - يَسْأَلُ"}))
	for _, word := range []string{"بَأْس", "بأس"} {
		if found := withHamza.Find(word, 10); len(found) != 0 {
			t.Errorf("%s: %+v", word, found)
		}
	}
	if found := withHamza.Find("باس", 10); len(found) == 0 {
		t.Error("باس without a hamza finds nothing")
	}
	if found := withHamza.Find("يَسْأَلُونَ", 10); len(found) == 0 {
		t.Error("يَسْأَلُونَ finds nothing")
	}
	for _, word := range []string{"", "قلم", "كتاب الله", "zzz"} {
		if found := index.Find(word, 10); len(found) != 0 {
			t.Errorf("%q: %+v", word, found)
		}
	}
}

// The words of one root are found together: its verbs by form, then the nouns they make.
func TestFamily(t *testing.T) {
	index := Build([]Entry{
		{1, "كَتَبَ - يَكْتُبُ"}, {2, "كَاتَبَ - يُكَاتِبُ"}, {3, "كَاتِب"}, {4, "مَكْتَب"}, {5, "مَكْتُوب"},
		{6, "اِكْتَتَبَ - يَكْتَتِبُ"}, {7, "قَلَم"}, {8, "عَلَّمَ - يُعَلِّمُ"}, {9, "تَعْلِيم"},
	})
	root, members := index.Family(3)
	ids := []int64{}
	for _, member := range members {
		ids = append(ids, member.EntryID)
	}
	if root != "ك ت ب" || len(ids) != 6 || ids[0] != 1 || ids[1] != 2 || ids[2] != 6 {
		t.Errorf("family of كَاتِب: %s %+v", root, members)
	}
	if root, _ := index.Family(9); root != "ع ل م" {
		t.Errorf("تَعْلِيم: root %q", root)
	}
	if root, _ := index.Family(7); root != "" {
		t.Errorf("قَلَم: root %q", root)
	}
}

// A noun on a heard pattern joins its root when the dictionary has a verb of it, weighed and named.
func TestHeardNounsJoinTheirRoot(t *testing.T) {
	index := Build([]Entry{
		{1, "كَرُمَ - يَكْرُمُ"}, {2, "كَرِيم"}, {3, "فَتَحَ - يَفْتَحُ"}, {4, "مِفْتَاح"}, {5, "جَمِيل"},
	})
	for id, want := range map[int64]string{2: "فَعِيل", 4: "مِفْعَال"} {
		root, members := index.Family(id)
		found := false
		for _, member := range members {
			if member.EntryID == id && member.Mizan == arabic.Normal(want) && member.Label != "" {
				found = true
			}
		}
		if root == "" || !found {
			t.Errorf("entry %d: %s %+v", id, root, members)
		}
	}
	// جَمِيل has no verb of its root here, so it is not given one.
	if root, _ := index.Family(5); root != "" {
		t.Errorf("جَمِيل: root %q", root)
	}
}

// A verb without a category is still labelled, and does not panic.
func TestVerbLabelWithoutCategory(t *testing.T) {
	if got := verbLabel(sarf.Table{}); got != "verb" {
		t.Errorf("empty table: %q", got)
	}
	if got := verbLabel(sarf.Table{Category: "Thulathi mujarrad", Bab: "نَصَرَ"}); got != "verb, thulathi mujarrad, bab نَصَرَ" {
		t.Errorf("full table: %q", got)
	}
}

// A verb known only from its passive, with a weak root letter the entry does not show, has no passive participle: the
// index never holds a word made of a zero letter.
func TestIndexHoldsNoZeroLetter(t *testing.T) {
	index := Build([]Entry{{1, "دُعِيَ"}, {2, "قِيلَ"}})
	if len(index.places) == 0 {
		t.Fatal("nothing indexed")
	}
	for word := range index.places {
		if strings.ContainsRune(word, arabic.UnknownWeak) {
			t.Errorf("indexed %q, which holds a zero letter", word)
		}
	}
}
