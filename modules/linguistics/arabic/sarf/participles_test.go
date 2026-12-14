package sarf

import (
	"testing"

	"app/modules/linguistics/arabic"
)

func TestDecline(t *testing.T) {
	for participle, want := range map[string]Declension{
		"كَاتِب":     {"كَاتِبٌ", "كَاتِبَانِ", "كَاتِبُونَ", "كَاتِبَةٌ", "كَاتِبَتَانِ", "كَاتِبَاتٌ"},
		"مُسْتَمِرّ": {"مُسْتَمِرٌّ", "مُسْتَمِرَّانِ", "مُسْتَمِرُّونَ", "مُسْتَمِرَّةٌ", "مُسْتَمِرَّتَانِ", "مُسْتَمِرَّاتٌ"},
		"دَاعٍ":      {"دَاعٍ", "دَاعِيَانِ", "دَاعُونَ", "دَاعِيَةٌ", "دَاعِيَتَانِ", "دَاعِيَاتٌ"},
		"مُعْطًى":    {"مُعْطًى", "مُعْطَيَانِ", "مُعْطَوْنَ", "مُعْطَاةٌ", "مُعْطَاتَانِ", "مُعْطَيَاتٌ"},
		"مَدْعُوّ":   {"مَدْعُوٌّ", "مَدْعُوَّانِ", "مَدْعُوُّونَ", "مَدْعُوَّةٌ", "مَدْعُوَّتَانِ", "مَدْعُوَّاتٌ"},
		"قَارِئ":     {"قَارِئٌ", "قَارِئَانِ", "قَارِئُونَ", "قَارِئَةٌ", "قَارِئَتَانِ", "قَارِئَاتٌ"},
	} {
		got := decline(arabic.Normal(participle))
		if got == nil {
			t.Errorf("%s: none", participle)
			continue
		}
		normal := func(word string) string { return arabic.Normal(word) }
		wanted := Declension{normal(want.Singular), normal(want.Dual), normal(want.Plural), normal(want.Feminine),
			normal(want.FeminineDual), normal(want.FemininePlural)}
		if *got != wanted {
			t.Errorf("%s:\n got %+v\nwant %+v", participle, *got, wanted)
		}
	}
}
