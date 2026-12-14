package sarf

import (
	"slices"
	"strings"
)

// More reasons for refusing.
var (
	// ErrNotVerb says the headword does not read as a verb the rules know.
	ErrNotVerb = Refusal{"Bukan kata kerja yang dikenali."}
	// ErrNoPresent says a bare triliteral verb came without its present, so its bab is not known.
	ErrNoPresent = Refusal{"Bab tidak diketahui: entri perlu menulis fi'il mudari' (contoh: كَتَبَ - يَكْتُبُ)."}
	// ErrAmbiguous says the headword reads as two verbs that are conjugated differently.
	ErrAmbiguous = Refusal{"Entri ini boleh dibaca sebagai dua wazan: entri perlu menulis fi'il mudari'."}
)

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

func (l letter) has(mark rune) bool { return slices.Contains(l.marks, mark) }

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
	// Only the last vowel goes: a shadda says the last letter is doubled (اِسْتَحَمَّ), so it stays.
	for len(runes) > 0 && isMark(runes[len(runes)-1]) && runes[len(runes)-1] != shadda {
		runes = runes[:len(runes)-1]
	}
	if len(runes) > 0 && (runes[0] == alif || runes[0] == 'إ') {
		rest := runes[1:]
		for len(rest) > 0 && isMark(rest[0]) {
			rest = rest[1:]
		}
		runes = append([]rune{alif}, rest...)
	}
	// A long vowel may be written with a sukun on its letter (يَقُوْلُ، يَبْكِيْ) or without (يَقُولُ، يَبْكِي).
	for i := 2; i < len(runes); i++ {
		if runes[i] == sukun && ((runes[i-1] == waw && runes[i-2] == damma) || (runes[i-1] == ya && runes[i-2] == kasra) ||
			(runes[i-1] == alif && runes[i-2] == fatha)) {
			runes = append(runes[:i:i], runes[i+1:]...)
			i--
		}
	}
	// Where a hamza sits is spelling, not grammar: يَبْتَدِأُ is written for يَبْتَدِئُ. The vowels still have to match.
	for i, r := range runes {
		if isHamza(r) {
			runes[i] = hamza
		}
	}
	return string(runes)
}

func isHamza(r rune) bool { return strings.ContainsRune("ءأإؤئ", r) }

// bare writes every hamza of a root as ء.
func bare(r rune) rune {
	if isHamza(r) {
		return hamza
	}
	return r
}

func wasl(r rune) bool { return r == alif || r == 'إ' }

// formOne reads a bare triliteral past of three letters, with its present, as one of the kinds of verb.
func formOne(past, present []letter) Verb {
	f, a, l := bare(past[0].r), bare(past[1].r), bare(past[2].r)
	v := Verb{Form: 1, Kind: Sound, Root: [3]rune{f, a, l}, Past: past[1].vowel()}
	n := len(present)
	ok := n > 0 && present[0].r == 'ي'
	switch {
	case a == alif:
		// قَالَ يَقُولُ، بَاعَ يَبِيعُ، خَافَ يَخَافُ
		v.Kind, v.Root[1] = Ajwaf, unknown
		if ok && n == 4 {
			v.Present = present[1].vowel()
			switch present[2].r {
			case waw:
				v.Root[1] = waw
			case ya:
				v.Root[1] = ya
			}
		}
	case l == alif || l == 'ى' || (l == ya && v.Past == kasra):
		// دَعَا يَدْعُو، رَمَى يَرْمِي، رَضِيَ يَرْضَى
		v.Kind = Naqis
		v.Root[2] = map[rune]rune{alif: waw, 'ى': ya, ya: unknown}[l]
		if ok && n == 4 {
			v.Present = map[rune]rune{waw: damma, ya: kasra, 'ى': fatha}[present[3].r]
		}
	case f == waw:
		// وَعَدَ يَعِدُ، وَجِلَ يَوْجَلُ
		v.Kind = Mithal
		switch {
		case ok && n == 3:
			v.Drops, v.Present = true, present[1].vowel()
		case ok && n == 4 && present[1].r == waw:
			v.Present = present[2].vowel()
		}
	default:
		if ok && n == 4 {
			v.Present = present[2].vowel()
		}
	}
	return v
}

// candidates are the verbs whose past is written with these letters.
func candidates(past []letter, present []letter) []Verb {
	n := len(past)
	// A ta marbuta ends nouns (كَرَّة، طَابَة), never a verb.
	if slices.ContainsFunc(past, func(l letter) bool { return l.r == 'ة' }) {
		return nil
	}
	at := func(i int) rune { return past[i].r }
	root := func(i, j, k int) [3]rune { return [3]rune{bare(at(i)), bare(at(j)), bare(at(k))} }
	found := []Verb{}
	add := func(form int, r [3]rune) { found = append(found, Verb{Form: form, Kind: Sound, Root: r}) }
	switch {
	case n == 3 && past[1].has(shadda):
		add(2, root(0, 1, 2))
	case n == 3:
		found = append(found, formOne(past, present))
	case n == 4:
		if at(1) == alif {
			add(3, root(0, 2, 3))
		}
		if at(0) == 'أ' && at(1) == alif {
			// آمَنَ: a madda that is two hamzas, form 4 of أ م ن
			add(4, [3]rune{hamza, bare(at(2)), bare(at(3))})
		} else if at(0) == 'أ' {
			add(4, root(1, 2, 3))
		}
		if at(0) == 'ت' && past[2].has(shadda) {
			add(5, root(1, 2, 3))
		}
	case n == 5 && at(0) == 'ت' && at(2) == alif:
		add(6, root(1, 3, 4))
	case n == 5 && wasl(at(0)):
		// اِنْتَصَرَ reads as form 8 of ن ص ر and as form 7 of ت ص ر; both are written alike, so form 8, by far the more
		// common, comes first.
		if at(2) == 'ت' {
			add(8, root(1, 3, 4))
		}
		if at(1) == 'ن' {
			add(7, root(2, 3, 4))
		}
	case n == 6 && wasl(at(0)) && at(1) == 'س' && at(2) == 'ت':
		add(10, root(3, 4, 5))
	}
	return found
}

func sameTable(a, b Table) bool {
	cells := func(t Table) []string {
		out := []string{t.Active, t.Passive, t.Noun}
		for _, c := range slices.Concat(t.Past, t.Present, t.Imperative) {
			out = append(out, c.Text)
		}
		return out
	}
	return slices.Equal(cells(a), cells(b))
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

	// آ is read as its two letters: a hamza with a fatha, then an alif.
	expand := func(text string) []letter { return letters(strings.ReplaceAll(text, "آ", "أَا")) }
	past := expand(pastText)
	found := candidates(past, expand(presentText))
	if len(found) == 0 {
		return Verb{}, ErrNotVerb
	}
	// Without its present, a derived past must end in a fatha to be read as a verb: أَكْبَر، عَالَم، طَابَع and
	// اِسْتَبْرَق are written like one, but are nouns. Measured on the dictionary, about half of such headwords were.
	last := past[len(past)-1]
	if presentText == "" && found[0].Form != 1 && !last.has(fatha) && last.r != alif && last.r != 'ى' {
		return Verb{}, ErrNotVerb
	}

	var refused error = ErrVowel
	var chosen *Verb
	var chosenTable Table
	for _, verb := range found {
		if verb.Form == 1 && presentText == "" {
			refused = ErrNoPresent
			continue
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
		if chosen == nil {
			chosen, chosenTable = &verb, table
		} else if !sameTable(chosenTable, table) {
			return Verb{}, ErrAmbiguous
		}
	}
	if chosen == nil {
		return Verb{}, refused
	}
	return *chosen, nil
}
