package dictionary

import (
	"slices"
	"testing"

	"app/models"
)

func record(id int64, spelling string, content models.Content) Record {
	return Record{Entry: models.Entry{ID: id, Spelling: spelling}, Terms: Terms(id, content)}
}

func sample() *Dictionary {
	return New([]Record{
		record(1, "كتاب", models.Content{Arabic: "كِتَاب", Malay: "Buku, Kitab", English: "Book"}),
		record(2, "المدرسة", models.Content{Arabic: "اَلْمَدْرَسَة", Malay: "Sekolah", English: "School"}),
		record(3, "اقصى", models.Content{Arabic: "أَقْصَى", Malay: "Maksimum", English: "Maximum"}),
		record(4, "مكتبة", models.Content{Arabic: "مَكْتَبَة", Malay: "Perpustakaan, kedai buku", English: "Library; bookshop"}),
		record(5, "سفر", models.Content{Arabic: "سِفْر", Malay: "Kitab", English: "Scripture"}),
	})
}

func ids(entries []*Entry) []int64 {
	found := []int64{}
	for _, entry := range entries {
		found = append(found, entry.ID)
	}
	return found
}

func TestSearch(t *testing.T) {
	words := sample()
	cases := []struct {
		query    string
		language Language
		want     []int64
	}{
		{"buku", Malay, []int64{1, 4}},      // a whole meaning comes before a word inside one
		{"BOOK", English, []int64{1, 4}},    // case does not matter
		{"المكتبة", Arabic, []int64{4}},     // nor the article
		{"مدرسه", Arabic, []int64{2}},       // nor how people type the letters
		{"اقصي", Arabic, []int64{3}},        //
		{"tiada apa-apa", Malay, []int64{}}, //
		{"", Malay, []int64{}},              //
	}
	for _, c := range cases {
		got, total := words.Search(c.query, c.language, 0, 10)
		if !slices.Equal(ids(got), c.want) || total != len(c.want) {
			t.Errorf("Search(%q, %s) = %v (%d), want %v", c.query, c.language, ids(got), total, c.want)
		}
	}

	page, total := words.Search("buku", Malay, 1, 10)
	if total != 2 || !slices.Equal(ids(page), []int64{4}) {
		t.Errorf("second page = %v of %d", ids(page), total)
	}
}

func TestDidYouMean(t *testing.T) {
	if got := sample().DidYouMean("maksmum", Malay, 3); !slices.Contains(got, "Maksimum") {
		t.Errorf("got %v", got)
	}
}

func TestSlug(t *testing.T) {
	words := sample()
	if got := words.Find(1).Slug; got != "1-buku" {
		t.Errorf("slug = %q", got)
	}
	if got := slug(7, "", "Ice cream (cold)"); got != "7-ice-cream-cold" {
		t.Errorf("slug = %q", got)
	}
	if words.Find(99) != nil {
		t.Error("found an entry that does not exist")
	}
}

func TestSuggest(t *testing.T) {
	if got := sample().Suggest("bu", Malay, 5); !slices.Equal(got, []string{"Buku", "Perpustakaan"}) {
		t.Errorf("got %v", got)
	}
}

// An Arabic search shows a word's example phrases only on the cards whose own headword it names.
func TestWrittenAs(t *testing.T) {
	for _, check := range []struct {
		headword, query string
		want            bool
	}{
		{"عِلْم", "علم", true},
		{"صَرْف", "علم", false},
		{"كَتَبَ - يَكْتُبُ", "كتب", true},
		{"كَتَبَ - يَكْتُبُ", "يكتب", true},
		{"قَلَعَ، قَلَّعَ", "قلع", true},
		{"الْمَرْأَة", "مرأة", true},
		{"أَلَمَّ بِـ", "ألم", true},
		{"اِبْتَعَدَ (عن)", "عن", false},
	} {
		entry := &Entry{Arabic: check.headword}
		if got := entry.writtenAs(check.query); got != check.want {
			t.Errorf("%s by %s: %v, want %v", check.headword, check.query, got, check.want)
		}
	}
}

// An Arabic search meets words from their start, after the article or a joined letter, and never looks in a field label.
func TestArabicMatch(t *testing.T) {
	for _, check := range []struct {
		headword, query string
		tier            int
		found           bool
	}{
		{"سَلَام", "سلام", 0, true},
		{"السَّلَامُ عَلَيْكُم", "سلام", 1, true},
		{"سَلَامَة", "سلام", 2, true},
		{"وَسَلَام", "سلام", 3, true},
		{"غُسْل [شريعة إسلامية]", "سلام", 0, false},
		{"إِسْلَامِيّ", "سلام", insideWord, true},
	} {
		tier, found := matchTier(arabicSearchText("", check.headword), check.query, Arabic)
		if found != check.found || found && tier != check.tier {
			t.Errorf("%s by %s: %d %v, want %d %v", check.headword, check.query, tier, found, check.tier, check.found)
		}
	}
}
