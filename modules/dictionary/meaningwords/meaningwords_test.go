package meaningwords

import (
	"slices"
	"testing"
)

func TestSuffixStems(t *testing.T) {
	if got := SuffixStems("penukaran"); !slices.Equal(got, []string{"penukar"}) {
		t.Errorf("penukaran: got %v", got)
	}
	if got := SuffixStems("clauses"); !slices.Equal(got, []string{"clause"}) {
		t.Errorf("clauses: got %v", got)
	}
	if got := SuffixStems("kasi"); len(got) != 0 {
		t.Errorf("a stem shorter than ShortestStem is kept out, got %v", got)
	}
}

func TestStopWordsAddTheCallersOwn(t *testing.T) {
	words := StopWords("hal")
	if !words["dan"] || !words["hal"] || words["rumah"] {
		t.Errorf("unexpected set: dan=%v hal=%v rumah=%v", words["dan"], words["hal"], words["rumah"])
	}
}
