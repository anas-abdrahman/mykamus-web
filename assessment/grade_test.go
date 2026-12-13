package assessment

import "testing"

func TestGrade(t *testing.T) {
	choices := []Option{{ID: 1, Position: 0, IsCorrect: true, Match: "buku"}, {ID: 2, Position: 1, IsCorrect: true, Match: "pena"}, {ID: 3, Position: 2}}
	blanks := map[int][]string{0: {"كِتَابٌ"}, 1: {"Book"}}

	cases := []struct {
		name     string
		question Question
		response Response
		part     float64
		marked   bool
	}{
		{"one choice", Question{Type: MultipleChoice, Options: choices[1:]}, Response{Options: []int64{2}}, 1, true},
		{"wrong choice", Question{Type: TrueFalse, Options: choices[1:]}, Response{Options: []int64{3}}, 0, true},
		{"all right ones", Question{Type: MultipleSelect, Options: choices}, Response{Options: []int64{2, 1}}, 1, true},
		{"one missing", Question{Type: MultipleSelect, Options: choices}, Response{Options: []int64{1}}, 0, true},
		{"order", Question{Type: Ordering, Options: choices}, Response{Order: []int64{1, 2, 3}}, 1, true},
		{"wrong order", Question{Type: Ordering, Options: choices}, Response{Order: []int64{2, 1, 3}}, 0, true},
		{"half the pairs", Question{Type: Matching, Language: "ms", Options: choices[:2]}, Response{Pairs: map[string]string{"1": "Buku "}}, 0.5, true},
		{"harakat do not matter", Question{Type: FillBlank, Language: "ar", Accepted: blanks}, Response{Blanks: []string{"كتاب"}}, 0.5, true},
		{"accepted translation", Question{Type: Translation, Language: "en", Accepted: map[int][]string{0: {"A book."}}}, Response{Text: "a book"}, 1, true},
		{"left empty", Question{Type: ShortAnswer}, Response{}, 0, true},
		{"worded differently", Question{Type: ShortAnswer, Accepted: map[int][]string{0: {"A book"}}}, Response{Text: "It is a book"}, 0, false},
	}
	for _, c := range cases {
		if part, marked := Grade(c.question, c.response); part != c.part || marked != c.marked {
			t.Errorf("%s: (%v, %v), want (%v, %v)", c.name, part, marked, c.part, c.marked)
		}
	}
}
