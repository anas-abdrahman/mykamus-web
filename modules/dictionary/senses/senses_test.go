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
	for _, apart := range []int64{10, 11, 50, 51, 60, 61} {
		if _, grouped := byMain[apart]; grouped {
			t.Errorf("%d grouped", apart)
		}
	}
	if len(groups) != 4 {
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
