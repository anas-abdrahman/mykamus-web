package sarf

import (
	"strings"
	"testing"

	"app/modules/linguistics/arabic"
)

func TestEmphaticNun(t *testing.T) {
	cases := []struct{ headword, heavy, light, imperative string }{
		{"كَتَبَ - يَكْتُبُ",
			"يَكْتُبَنَّ يَكْتُبَانِّ يَكْتُبُنَّ تَكْتُبَنَّ تَكْتُبَانِّ يَكْتُبْنَانِّ تَكْتُبَنَّ تَكْتُبَانِّ تَكْتُبُنَّ تَكْتُبِنَّ تَكْتُبَانِّ تَكْتُبْنَانِّ أَكْتُبَنَّ نَكْتُبَنَّ",
			"يَكْتُبَنْ يَكْتُبُنْ تَكْتُبَنْ تَكْتُبَنْ تَكْتُبُنْ تَكْتُبِنْ أَكْتُبَنْ نَكْتُبَنْ",
			"اُكْتُبَنَّ اُكْتُبَانِّ اُكْتُبُنَّ اُكْتُبِنَّ اُكْتُبَانِّ اُكْتُبْنَانِّ"},
		{"دَعَا - يَدْعُو",
			"يَدْعُوَنَّ يَدْعُوَانِّ يَدْعُنَّ تَدْعُوَنَّ تَدْعُوَانِّ يَدْعُونَانِّ تَدْعُوَنَّ تَدْعُوَانِّ تَدْعُنَّ تَدْعِنَّ تَدْعُوَانِّ تَدْعُونَانِّ أَدْعُوَنَّ نَدْعُوَنَّ",
			"", "اُدْعُوَنَّ اُدْعُوَانِّ اُدْعُنَّ اُدْعِنَّ اُدْعُوَانِّ اُدْعُونَانِّ"},
		{"سَعَى - يَسْعَى",
			"يَسْعَيَنَّ يَسْعَيَانِّ يَسْعَوُنَّ تَسْعَيَنَّ تَسْعَيَانِّ يَسْعَيْنَانِّ تَسْعَيَنَّ تَسْعَيَانِّ تَسْعَوُنَّ تَسْعَيِنَّ تَسْعَيَانِّ تَسْعَيْنَانِّ أَسْعَيَنَّ نَسْعَيَنَّ",
			"", ""},
		{"قَالَ - يَقُولُ", "", "", "قُولَنَّ قُولَانِّ قُولُنَّ قُولِنَّ قُولَانِّ قُلْنَانِّ"},
		{"أَكْرَمَ - يُكْرِمُ", "", "", "أَكْرِمَنَّ أَكْرِمَانِّ أَكْرِمُنَّ أَكْرِمِنَّ أَكْرِمَانِّ أَكْرِمْنَانِّ"},
	}
	join := func(cells []Cell) string {
		texts := []string{}
		for _, cell := range cells {
			texts = append(texts, cell.Text)
		}
		return strings.Join(texts, " ")
	}
	for _, expected := range cases {
		verb, err := Parse(expected.headword)
		if err != nil {
			t.Fatalf("%s: %v", expected.headword, err)
		}
		table, _ := Conjugate(verb)
		for _, check := range []struct{ name, got, want string }{
			{"heavy", join(table.Emphatic.Present), expected.heavy},
			{"light", join(table.Emphatic.PresentLight), expected.light},
			{"imperative", join(table.Emphatic.Imperative), expected.imperative},
		} {
			if check.want != "" && check.got != arabic.Normal(check.want) {
				t.Errorf("%s %s:\n got %s\nwant %s", expected.headword, check.name, check.got, check.want)
			}
		}
	}
}
