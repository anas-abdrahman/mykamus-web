package phrases

import (
	"testing"

	"app/models"
)

func TestKind(t *testing.T) {
	// إلى، في، أو are particles: they are in many phrases.
	entries := []Entry{{1, "إلى", ""}, {2, "في", ""}, {3, "أو", ""}}
	for index := range 60 {
		entries = append(entries, Entry{int64(100 + index), "ذَهَبَ إلى بَيْت في أو سُوق", ""})
	}
	linker := NewLinker(entries)
	for headword, want := range map[string]models.EntryKind{
		"قَلَعَ، قَلَّعَ":                     models.EntryWord,
		"فَنَّان، فَنَّانَة":                  models.EntryWord,
		"صَبَّ إلى":                           models.EntryWord,
		"سَلَام":                              models.EntryWord,
		"كَتَبَ - يَكْتُبُ":                   models.EntryWord,
		"اِبْتَعَدَ (عن)":                     models.EntryWord,
		"اِتَّسَعَ لِـ":                       models.EntryWord,
		"حِيْنَ ج: أَحْيَان":                  models.EntryWord,
		"إلَى اليمين سلام!":                   models.EntryPhrase,
		"أَلْقَى تَحِيَّةً أو سَلَاماً (على)": models.EntryPhrase,
		"اِتَّخَذَ قَرَاراً":                  models.EntryPhrase,
	} {
		if got := linker.Kind(headword); got != want {
			t.Errorf("%s: %s, want %s", headword, got, want)
		}
	}
}

func TestLinks(t *testing.T) {
	entries := []Entry{
		{1, "سَلَام", ""}, {2, "أَلْقَى", ""}, {3, "تَحِيَّة", ""}, {4, "يَمِين", ""}, {5, "عِلْم", ""}, {6, "عَلَم", ""},
		{10, "أَلْقَى تَحِيَّةً أو سَلَاماً (على)", ""}, {11, "إلَى اليمين سلام!", ""}, {12, "طَالِبُ العِلْمِ", ""},
	}
	linker := NewLinker(entries)
	linked := func(headword string) map[int64]bool {
		found := map[int64]bool{}
		for _, link := range linker.Links(Entry{Headword: headword}) {
			found[link.WordID] = true
		}
		return found
	}
	if got := linked("أَلْقَى تَحِيَّةً أو سَلَاماً (على)"); !got[1] || !got[2] || !got[3] {
		t.Errorf("salute: %v", got)
	}
	if got := linked("إلَى اليمين سلام!"); !got[1] || !got[4] {
		t.Errorf("right: %v", got)
	}
	more := NewLinker([]Entry{{20, "حَدَّ - يَحُدُّ", ""}, {21, "حَدّ", ""}, {22, "أَمَان", ""}, {23, "أَلَم", ""}, {24, "أَلَمَّ بِـ", ""},
		{25, "إِسْنَان", ""}, {26, "أَسْنَان", ""}, {30, "حَدُّ الأَمَان", ""}, {31, "أَلَمُ النَّسَا", ""}, {32, "تَسَوُّسُ الأَسْنَان", ""}})
	linkedIn := func(headword string) map[int64]bool {
		found := map[int64]bool{}
		for _, link := range more.Links(Entry{Headword: headword}) {
			found[link.WordID] = true
		}
		return found
	}
	if got := linkedIn("حَدُّ الأَمَان"); !got[21] || got[20] || !got[22] {
		t.Errorf("the noun حَدّ, not the verb: %v", got)
	}
	if got := linkedIn("أَلَمُ النَّسَا"); !got[23] || got[24] {
		t.Errorf("أَلَم, not أَلَمَّ: %v", got)
	}
	if got := linkedIn("تَسَوُّسُ الأَسْنَان"); !got[26] || got[25] {
		t.Errorf("أَسْنَان, not إِسْنَان: %v", got)
	}
	madda := NewLinker([]Entry{{40, "أَخَذَ - يَأْخُذُ", ""}, {41, "آخَذَ - يُؤَاخِذُ", ""}, {42, "عَاتِق", ""}, {43, "أَخَذَ على عاتِقِهِ", ""}})
	for _, link := range madda.Links(Entry{Headword: "أَخَذَ على عاتِقِهِ"}) {
		if link.WordID == 41 {
			t.Error("أَخَذَ linked to آخَذَ")
		}
	}
	// The marks written tell عِلْم from عَلَم.
	if got := linked("طَالِبُ العِلْمِ"); !got[5] || got[6] {
		t.Errorf("knowledge: %v", got)
	}
}

// Of entries spelt alike, the phrase links to the one it is built on, by the meanings.
func TestLinksBySense(t *testing.T) {
	entries := []Entry{
		{50, "صَرْف", "Pembubaran; Pemecatan; Pemberhentian Sementara"},
		{51, "صَرْف", "Morfologi; Kajian Tentang Pembentukan Dlm Sesuatu Bahasa; Morphology"},
		{52, "صَرْف", "Perubahan Masa; Peredaran Zaman; Vicissitudes Of Time"},
		{53, "عِلْم", "Ilmu; Pengetahuan; Knowledge"},
		{54, "أَجْنَبِيّ", "Asing; Foreign"},
		{55, "بَنْد", "Bendera; Banner; Flag"},
		{56, "بَنْد", "Klausa; Artikel; Clause; Article"},
	}
	linker := NewLinker(entries)
	linksOf := func(headword, meaning string) map[int64]models.PhraseBasis {
		found := map[int64]models.PhraseBasis{}
		for _, link := range linker.Links(Entry{Headword: headword, Meaning: meaning}) {
			found[link.WordID] = link.Basis
		}
		return found
	}
	if got := linksOf("عِلْمُ الصَّرْف", "Morfologi"); got[51] != models.BasisMeaning || got[50] != "" || got[52] != "" ||
		got[53] != models.BasisOnly {
		t.Errorf("morphology: %v", got)
	}
	// Exchange of money is a sense of صَرْف the dictionary does not give: no صَرْف is chosen.
	got := linksOf("صَرْف أَجْنَبِيّ", "Penukaran Valuta Asing")
	for id := int64(50); id <= 52; id++ {
		if got[id] != models.BasisSpelling {
			t.Errorf("exchange, %d: %v", id, got)
		}
	}
	if got[54] != models.BasisMeaning {
		t.Errorf("foreign: %v", got)
	}
	if got := linksOf("بَنْدُ الخِيَار", "Klausa Pilihan"); got[56] != models.BasisMeaning || got[55] != "" {
		t.Errorf("clause: %v", got)
	}
	if got := linksOf("بَنْدُ الخِيَار", "Klausa-klausa pilihan"); got[56] != models.BasisMeaning {
		t.Errorf("clauses: %v", got)
	}
}

func TestStems(t *testing.T) {
	for word, stem := range map[string]string{"penukaran": "tukar", "pemecatan": "pecat", "clauses": "clause",
		"pengetahuan": "ketahu", "berdecit": "decit", "pembentukan": "bentuk"} {
		found := false
		for _, one := range stemsOf(word) {
			found = found || one == stem
		}
		if !found {
			t.Errorf("%s: %v, want %s", word, stemsOf(word), stem)
		}
	}
}
