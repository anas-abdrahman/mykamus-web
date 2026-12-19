package morphology

import "testing"

func TestEnglish(t *testing.T) {
	stemmer := NewStemmer(map[string]int{
		"book": 30, "books": 10, "write": 20, "writing": 10, "study": 10, "studies": 4, "peace": 20, "peaceful": 3,
		"teacher": 15, "teachers": 5, "kindness": 4, "kind": 30,
	}).Prepare()
	for word, want := range map[string]string{
		"books": "book", "writing": "write", "studies": "study", "teachers": "teacher", "kindness": "kind",
		"peace": "peace",
	} {
		if got := stemmer.Stem(word); got != want {
			t.Errorf("%s: %s, want %s", word, got, want)
		}
	}
}
