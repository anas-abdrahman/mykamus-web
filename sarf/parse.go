package sarf

import "strings"

// ErrNotVerb says the headword does not read as a verb the rules know.
var ErrNotVerb = Refusal{"Bukan kata kerja yang dikenali."}

// ErrNoPresent says a bare triliteral verb came without its present, so its bab is not known.
var ErrNoPresent = Refusal{"Bab tidak diketahui: entri perlu menulis fi'il mudari' (contoh: كَتَبَ - يَكْتُبُ)."}

type letter struct {
	r     rune
	marks []rune
}

func letters(word string) []letter {
	out := []letter{}
	for _, r := range Normal(strings.ReplaceAll(word, "ـ", "")) {
		if isMark(r) {
			if len(out) > 0 {
				out[len(out)-1].marks = append(out[len(out)-1].marks, r)
			}
			continue
		}
		out = append(out, letter{r: r})
	}
	return out
}

func (l letter) has(mark rune) bool {
	for _, m := range l.marks {
		if m == mark {
			return true
		}
	}
	return false
}

func (l letter) vowel() rune {
	for _, m := range l.marks {
		if vowel(m) {
			return m
		}
	}
	return 0
}

// key is how a written verb is compared with one the rules wrote: the same marks in the same order, the hamza of a
// word that starts with one that drops left out (اِسْتَمَعَ, إسْتَمَعَ and استمع start alike) and the last mark too,
// which dictionaries often leave out.
func key(word string) string {
	runes := []rune(Normal(strings.TrimSpace(word)))
	for len(runes) > 0 && isMark(runes[len(runes)-1]) {
		runes = runes[:len(runes)-1]
	}
	if len(runes) > 0 && (runes[0] == alif || runes[0] == hamzaBel) {
		rest := runes[1:]
		for len(rest) > 0 && isMark(rest[0]) {
			rest = rest[1:]
		}
		runes = append([]rune{alif}, rest...)
	}
	return string(runes)
}

func wasl(r rune) bool { return r == alif || r == hamzaBel }

// candidates are the verbs whose past is written with these letters.
func candidates(past []letter, present []letter) []Verb {
	n := len(past)
	at := func(i int) rune { return past[i].r }
	root := func(i, j, k int) [3]rune { return [3]rune{at(i), at(j), at(k)} }
	found := []Verb{}
	switch {
	case n == 3 && past[1].has(shadda):
		found = append(found, Verb{Form: 2, Root: root(0, 1, 2)})
	case n == 3:
		v := Verb{Form: 1, Root: root(0, 1, 2), Past: past[1].vowel()}
		if len(present) == 4 && present[0].r == 'ي' {
			v.Present = present[2].vowel()
		}
		found = append(found, v)
	case n == 4 && at(1) == alif:
		found = append(found, Verb{Form: 3, Root: root(0, 2, 3)})
	case n == 4 && at(0) == hamzaOn:
		found = append(found, Verb{Form: 4, Root: root(1, 2, 3)})
	case n == 4 && at(0) == 'ت' && past[2].has(shadda):
		found = append(found, Verb{Form: 5, Root: root(1, 2, 3)})
	case n == 5 && at(0) == 'ت' && at(2) == alif:
		found = append(found, Verb{Form: 6, Root: root(1, 3, 4)})
	case n == 5 && wasl(at(0)):
		// اِنْتَصَرَ reads as form 8 of ن ص ر and as form 7 of ت ص ر; both are written alike, so form 8, by far the more
		// common, comes first.
		if at(2) == 'ت' {
			found = append(found, Verb{Form: 8, Root: root(1, 3, 4)})
		}
		if at(1) == 'ن' {
			found = append(found, Verb{Form: 7, Root: root(2, 3, 4)})
		}
	case n == 6 && wasl(at(0)) && at(1) == 'س' && at(2) == 'ت':
		found = append(found, Verb{Form: 10, Root: root(3, 4, 5)})
	}
	return found
}

// Parse reads a dictionary headword such as "كَتَبَ - يَكْتُبُ" or "اِسْتَخْرَجَ". It accepts a verb only when the
// rules write its past (and its present, when given) exactly as the headword does, so a headword with missing or
// different vowels is refused rather than guessed.
func Parse(headword string) (Verb, error) {
	parts := strings.Split(headword, " - ")
	if len(parts) > 2 {
		return Verb{}, ErrNotVerb
	}
	pastText := strings.TrimSpace(parts[0])
	presentText := ""
	if len(parts) == 2 {
		presentText = strings.TrimSpace(parts[1])
	}
	if pastText == "" || strings.ContainsAny(pastText, " ()،,") || strings.ContainsAny(presentText, " ()،,") {
		return Verb{}, ErrNotVerb
	}

	past := letters(pastText)
	found := candidates(past, letters(presentText))
	if len(found) == 0 {
		return Verb{}, ErrNotVerb
	}
	// Without its present, a past must end in a fatha to be read as a verb: أَكْبَر and أَحْمَد are written like
	// form 4, but are nouns.
	if presentText == "" && found[0].Form != 1 && !past[len(past)-1].has(fatha) {
		return Verb{}, ErrNotVerb
	}
	var refused error = ErrVowel
	for _, verb := range found {
		if verb.Form == 1 && verb.Present == 0 {
			if presentText == "" {
				refused = ErrNoPresent
				continue
			}
		}
		table, err := Conjugate(verb)
		if err != nil {
			refused = err
			continue
		}
		if key(table.Past[0].Text) != key(pastText) {
			continue
		}
		if presentText != "" && key(table.Present[0].Text) != key(presentText) {
			continue
		}
		return verb, nil
	}
	return Verb{}, refused
}
