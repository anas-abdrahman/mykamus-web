package engine

import (
	"slices"
	"testing"
)

func TestWords(t *testing.T) {
	text := "Kanak-kanak itu, menulis-! كَتَبَ الطَّالِبُ"
	got := []string{}
	for _, span := range Words(text) {
		got = append(got, TextOf(text, span))
	}
	want := []string{"Kanak-kanak", "itu", "menulis", "كَتَبَ", "الطَّالِبُ"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestMistakes(t *testing.T) {
	result := Result{Findings: []Finding{{Kind: KindNote}, {Kind: KindMistake, Suggestion: "menulis"}}}
	if mistakes := result.Mistakes(); len(mistakes) != 1 || mistakes[0].Suggestion != "menulis" {
		t.Errorf("got %v", mistakes)
	}
}
