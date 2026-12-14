package phrases

import "testing"

func TestKind(t *testing.T) {
	// إلى، في، أو are particles: they are in many phrases.
	entries := []Entry{{1, "إلى"}, {2, "في"}, {3, "أو"}}
	for index := range 60 {
		entries = append(entries, Entry{int64(100 + index), "ذَهَبَ إلى بَيْت في أو سُوق"})
	}
	linker := NewLinker(entries)
	for headword, want := range map[string]string{
		"قَلَعَ، قَلَّعَ":                     Word,
		"فَنَّان، فَنَّانَة":                  Word,
		"صَبَّ إلى":                           Word,
		"سَلَام":                              Word,
		"كَتَبَ - يَكْتُبُ":                   Word,
		"اِبْتَعَدَ (عن)":                     Word,
		"اِتَّسَعَ لِـ":                       Word,
		"حِيْنَ ج: أَحْيَان":                  Word,
		"إلَى اليمين سلام!":                   Phrase,
		"أَلْقَى تَحِيَّةً أو سَلَاماً (على)": Phrase,
		"اِتَّخَذَ قَرَاراً":                  Phrase,
	} {
		if got := linker.Kind(headword); got != want {
			t.Errorf("%s: %s, want %s", headword, got, want)
		}
	}
}

func TestLinks(t *testing.T) {
	entries := []Entry{
		{1, "سَلَام"}, {2, "أَلْقَى"}, {3, "تَحِيَّة"}, {4, "يَمِين"}, {5, "عِلْم"}, {6, "عَلَم"},
		{10, "أَلْقَى تَحِيَّةً أو سَلَاماً (على)"}, {11, "إلَى اليمين سلام!"}, {12, "طَالِبُ العِلْمِ"},
	}
	linker := NewLinker(entries)
	linked := func(headword string) map[int64]bool {
		found := map[int64]bool{}
		for _, link := range linker.Links(headword) {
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
	more := NewLinker([]Entry{{20, "حَدَّ - يَحُدُّ"}, {21, "حَدّ"}, {22, "أَمَان"}, {23, "أَلَم"}, {24, "أَلَمَّ بِـ"},
		{25, "إِسْنَان"}, {26, "أَسْنَان"}, {30, "حَدُّ الأَمَان"}, {31, "أَلَمُ النَّسَا"}, {32, "تَسَوُّسُ الأَسْنَان"}})
	linkedIn := func(headword string) map[int64]bool {
		found := map[int64]bool{}
		for _, link := range more.Links(headword) {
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
	madda := NewLinker([]Entry{{40, "أَخَذَ - يَأْخُذُ"}, {41, "آخَذَ - يُؤَاخِذُ"}, {42, "عَاتِق"}, {43, "أَخَذَ على عاتِقِهِ"}})
	for _, link := range madda.Links("أَخَذَ على عاتِقِهِ") {
		if link.WordID == 41 {
			t.Error("أَخَذَ linked to آخَذَ")
		}
	}
	// The marks written tell عِلْم from عَلَم.
	if got := linked("طَالِبُ العِلْمِ"); !got[5] || got[6] {
		t.Errorf("knowledge: %v", got)
	}
}
