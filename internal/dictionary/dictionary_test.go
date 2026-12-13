package dictionary

import (
	"slices"
	"testing"

	"mykamus/internal/store"
)

func sample() *Dictionary {
	return New([]store.Entry{
		{ID: 1, Arabic: "كِتَاب", ArabicSearch: "كتاب", Malay: "Buku, Kitab", English: "Book"},
		{ID: 2, Arabic: "اَلْمَدْرَسَة", ArabicSearch: "المدرسة", Malay: "Sekolah", English: "School"},
		{ID: 3, Arabic: "أَقْصَى", ArabicSearch: "اقصى", Malay: "Maksimum", English: "Maximum"},
		{ID: 4, Arabic: "مَكْتَبَة", ArabicSearch: "مكتبة", Malay: "Perpustakaan, kedai buku", English: "Library; bookshop"},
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
