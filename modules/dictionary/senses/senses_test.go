package senses

import (
	"slices"
	"testing"
)

func TestGroups(t *testing.T) {
	entries := []Entry{
		{ID: 1, Headword: "بَأْس", Malay: "Keberanian", English: "Courage"},
		{ID: 2, Headword: "بَأْس", Malay: "Kekuatan", English: "Strength"},
		{ID: 3, Headword: "بَأْس", Malay: "Bahaya; Rosak", English: "Harm"},
		{ID: 10, Headword: "عِلْم", Malay: "Ilmu"},
		{ID: 11, Headword: "عَلَم", Malay: "Bendera"},
		{ID: 20, Headword: "أَمْلاحُ الشَّمّ", Phrase: true, Malay: "Garam Hidu", English: "Smelling Salts"},
		{ID: 21, Headword: "أَمْلاحُ الشَّمّ", Phrase: true, Malay: "garam hidu", English: "Smelling Salts", Revisions: 2},
		{ID: 30, Headword: "اِحْتِقَان", Malay: "Kebuntuan", English: "Congestion"},
		{ID: 31, Headword: "اِحْتِقَان", Malay: "Kebuntuan; Kepadatan"},
		{ID: 40, Headword: "صَرْف", Malay: "Pemecatan"},
		{ID: 41, Headword: "صَرْف [لغة]", Malay: "Tasrif"},
		{ID: 50, Headword: "بند", Malay: "Artikel"},
		{ID: 51, Headword: "بَنْد", Malay: "Klausa"},
		{ID: 60, Headword: "حَجَر", Malay: "Batu"},
		{ID: 61, Headword: "حَجَر", Phrase: true, Malay: "Batu"},
		{ID: 70, Headword: "طَيَّبَ اللهُ ثَرَاه", Phrase: true, Malay: "Semoga Allah Memberi Keamanan", English: "May God Rest Him In Peace"},
		{ID: 71, Headword: "طَيَّبَ اللهُ ثَرَاهُ", Phrase: true, Malay: "Semoga Allah Memberi Keamanan", English: "May God Rest Him In Peace!"},
		{ID: 80, Headword: "حَدَّ", Malay: "Membatasi"},
		{ID: 85, Headword: "أَلَم", Malay: "Kesakitan"},
		{ID: 86, Headword: "أَلَمْ؟", Malay: "Tidakkah?"},
		{ID: 90, Headword: "كَتَبَ", Malay: "Menulis"},
		{ID: 91, Headword: "كَتَبَ - يَكْتُبُ", Malay: "Menulis, Mencatat, Menakdirkan"},
		{ID: 81, Headword: "حَدّ", Malay: "Batas"},
	}
	groups := Groups(entries)
	byMain := map[int64]Group{}
	for _, group := range groups {
		byMain[group.Main] = group
	}
	if got := byMain[1]; !slices.Equal(got.Senses, []int64{1, 2, 3}) || got.Kind != Distinct {
		t.Errorf("بَأْس: %+v", got)
	}
	// The edited copy is kept.
	if got := byMain[21]; !slices.Equal(got.Senses, []int64{21}) || got.Copies[20] != 21 || got.Kind != Copied {
		t.Errorf("copies: %+v", got)
	}
	if got := byMain[30]; got.Kind != Overlapping {
		t.Errorf("overlapping: %+v", got)
	}
	if got := byMain[40]; !slices.Equal(got.Senses, []int64{40, 41}) {
		t.Errorf("a field's sense is a sense of the word: %+v", got)
	}
	// The case vowel at the end and the punctuation do not keep two entries apart: one is a copy.
	if got := byMain[70]; got.Copies[71] != 70 {
		t.Errorf("case vowel: %+v", got)
	}
	for _, apart := range []int64{10, 11, 50, 51, 60, 61, 80, 81, 85, 86} {
		if _, grouped := byMain[apart]; grouped {
			t.Errorf("%d grouped", apart)
		}
	}
	if got := byMain[90]; !slices.Equal(got.Senses, []int64{90, 91}) {
		t.Errorf("a verb with its present: %+v", got)
	}
	if len(groups) != 6 {
		t.Errorf("%d groups", len(groups))
	}
}

// An entry a person points at is never hidden as a copy.
func TestReferencedIsKept(t *testing.T) {
	groups := Groups([]Entry{
		{ID: 1, Headword: "سَلَام", Malay: "Salam", Revisions: 3},
		{ID: 2, Headword: "سَلَام", Malay: "Salam", Referenced: true},
		{ID: 3, Headword: "سَلَام", Malay: "Salam", Referenced: true},
	})
	if len(groups) != 1 || !slices.Equal(groups[0].Senses, []int64{2, 3}) || groups[0].Copies[1] != 2 {
		t.Errorf("%+v", groups)
	}
}

// A spelling that leaves out some marks of another is the same word; one without any mark is left apart.
func TestLessMarked(t *testing.T) {
	groups := Groups([]Entry{
		{ID: 1, Headword: "أَمَان", Malay: "Keamanan"},
		{ID: 2, Headword: "أمَان", Malay: "Perlindungan"},
		{ID: 3, Headword: "طُمَأْنِينَة", Malay: "Ketenangan"},
		{ID: 4, Headword: "طُمَأْنِيْنَة", Malay: "Ketenteraman"},
		{ID: 5, Headword: "بَنْد", Malay: "Klausa"},
		{ID: 6, Headword: "بند", Malay: "Artikel"},
		// عَلم has no fatha at its end, so it is not the verb عَلِمَ: it is عَلَم.
		{ID: 7, Headword: "عَلَم", Malay: "Bendera"},
		{ID: 8, Headword: "عَلِمَ", Malay: "Mengetahui"},
		{ID: 9, Headword: "عَلم", Malay: "Tanda"},
		// عِلْم stays apart from عَلَم: its kasra and sukun disagree.
		{ID: 10, Headword: "عِلْم", Malay: "Ilmu"},
		{ID: 11, Headword: "نَوْم", Malay: "Tidur"},
		{ID: 12, Headword: "نَوَّم", Malay: "Menidurkan"},
	})
	byMain := map[int64][]int64{}
	for _, group := range groups {
		byMain[group.Main] = group.Senses
	}
	if !slices.Equal(byMain[1], []int64{1, 2}) || !slices.Equal(byMain[3], []int64{3, 4}) ||
		!slices.Equal(byMain[7], []int64{7, 9}) || len(groups) != 3 {
		t.Errorf("%+v", groups)
	}
}

func TestMergeMeanings(t *testing.T) {
	for _, check := range []struct{ first, second, want string }{
		{"Kebuntuan", "Kebuntuan; Kepadatan, Kemacetan", "Kebuntuan; Kepadatan, Kemacetan"},
		{"Hiasan", "hiasan, Perhiasan", "Hiasan; Perhiasan"},
		{"Ilmu, Pengetahuan", "Pengetahuan", "Ilmu, Pengetahuan"},
		{"", "Emas", "Emas"},
	} {
		if got := MergeMeanings(check.first, check.second); got != check.want {
			t.Errorf("%q + %q = %q, want %q", check.first, check.second, got, check.want)
		}
	}
}
