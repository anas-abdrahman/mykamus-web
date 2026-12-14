package tasrifcheck

import "testing"

func TestFind(t *testing.T) {
	entries := []Entry{
		{1, "أَبْقَى", "Mengekalkan"},
		{2, "آثَرَ", "Mengutamakan"},
		{3, "كَادَ - يَكِادُ", "Nyaris"},
		{4, "اِسْتَحَى", "Malu"},
		{5, "كَتَبَ - يَكْتُبُ", "Menulis"},
		{6, "قَلَم", "Pena"},
		{7, "أَبَرَ", "Mencucuk"},
	}
	want := map[int64]string{1: NeedsPresent, 2: TwoForms, 3: WrongMarks, 4: Irregular}
	problems := Find(entries)
	if len(problems) != len(want) {
		t.Fatalf("found %v", problems)
	}
	for _, problem := range problems {
		if want[problem.ID] != problem.Kind || problem.Reason == "" {
			t.Errorf("%s: %s (%s)", problem.Headword, problem.Kind, problem.Reason)
		}
	}
}
