package sarf

import "strings"

// Weak verbs of the bare triliteral. Their forms change with the weak letter, so each class is written out as sarf
// books teach it, person by person, in the order of Persons.

func notSound(r rune) bool { return isWeak(r) || r == hamza }

// checkMithal: وَعَدَ يَعِدُ and وَجِلَ يَوْجَلُ. Only a waw first, and nothing else weak.
func (v Verb) checkMithal() error {
	if v.Form != 1 || v.Root[0] != waw || isWeak(v.Root[1]) || isWeak(v.Root[2]) {
		return ErrWeak
	}
	if v.Root[1] == v.Root[2] {
		return ErrDoubled
	}
	if !vowel(v.Past) || !vowel(v.Present) {
		return ErrVowel
	}
	return nil
}

// checkAjwaf: قَالَ يَقُولُ (waw), بَاعَ يَبِيعُ (ya), خَافَ يَخَافُ (fatha: waw or ya, not shown).
func (v Verb) checkAjwaf() error {
	if v.Form != 1 || notSound(v.Root[0]) || notSound(v.Root[2]) {
		return ErrWeak
	}
	switch {
	case v.Present == damma && v.Root[1] == waw, v.Present == kasra && v.Root[1] == ya,
		v.Present == fatha && v.Root[1] == unknown:
		return nil
	}
	return ErrVowel
}

// checkNaqis: دَعَا يَدْعُو، رَمَى يَرْمِي، سَعَى يَسْعَى، رَضِيَ يَرْضَى.
func (v Verb) checkNaqis() error {
	if v.Form != 1 || notSound(v.Root[0]) || notSound(v.Root[1]) {
		return ErrWeak
	}
	if v.Root[0] == v.Root[1] {
		return ErrDoubled
	}
	switch {
	case v.Past == fatha && v.Present == damma && v.Root[2] == waw,
		v.Past == fatha && v.Present == kasra && v.Root[2] == ya,
		v.Past == fatha && v.Present == fatha && v.Root[2] == ya,
		v.Past == kasra && v.Present == fatha && v.Root[2] == unknown:
		return nil
	}
	return ErrVowel
}

// glue writes the stem before each person's ending.
func glue(stem func(i int) string, endings []string) []Cell {
	cells := make([]Cell, len(endings))
	for i, end := range endings {
		cells[i] = Cell{Persons[i], stem(i) + end}
	}
	return cells
}

var secondPersons = []int{6, 7, 8, 9, 10, 11}

func imperativeCells(stem string, endings []string) []Cell {
	cells := make([]Cell, len(endings))
	for i, end := range endings {
		cells[i] = Cell{Persons[secondPersons[i]], stem + end}
	}
	return cells
}

func prefixOf(i int) string {
	return s(presentEndings[Persons[i].Key].prefix, fatha)
}

// ajwaf: the middle letter is a long vowel, which is shortened before an ending with sukun: قَالَ، قُلْتُ؛ يَقُولُ، يَقُلْنَ.
func (v Verb) ajwaf() Table {
	f, l := v.Root[0], v.Root[2]
	long := map[rune]rune{damma: waw, kasra: ya, fatha: alif}[v.Present]
	short := kasra // قِلْتُ is never heard: waw verbs of bab nasara shorten to damma, the rest to kasra
	if v.Present == damma {
		short = damma
	}

	table := Table{}
	for i, person := range Persons {
		e := pastEndings[person.Key]
		before := s(f, fatha, alif)
		if e.vowel == string(sukun) {
			before = s(f, short)
		}
		table.Past = append(table.Past, Cell{person, attach(before, l, e)})

		pe := presentEndings[person.Key]
		present := s(prefixOf(i), f, v.Present, long)
		if pe.vowel == string(sukun) {
			present = s(prefixOf(i), f, v.Present)
		}
		table.Present = append(table.Present, Cell{person, attach(present, l, pe.ending)})

		if ie, ok := imperativeEndings[person.Key]; ok {
			imperative := s(f, v.Present, long)
			if ie.vowel == string(sukun) {
				imperative = s(f, v.Present)
			}
			table.Imperative = append(table.Imperative, Cell{person, attach(imperative, l, ie)})
		}
	}
	table.Active = s(f, fatha, alif, hamza, kasra, l)
	switch v.Root[1] {
	case waw:
		table.Passive = s('م', fatha, f, damma, waw, l)
	case ya:
		table.Passive = s('م', fatha, f, kasra, ya, l)
	}
	return table
}

func split(endings string) []string { return strings.Fields(endings) }

// The endings of naqis verbs, after the first two root letters.
var (
	naqisPast = map[rune][]string{
		waw:     split("َا َوَا َوْا َتْ َتَا َوْنَ َوْتَ َوْتُمَا َوْتُمْ َوْتِ َوْتُمَا َوْتُنَّ َوْتُ َوْنَا"),
		ya:      split("َى َيَا َوْا َتْ َتَا َيْنَ َيْتَ َيْتُمَا َيْتُمْ َيْتِ َيْتُمَا َيْتُنَّ َيْتُ َيْنَا"),
		unknown: split("ِيَ ِيَا ُوا ِيَتْ ِيَتَا ِينَ ِيتَ ِيتُمَا ِيتُمْ ِيتِ ِيتُمَا ِيتُنَّ ِيتُ ِينَا"),
	}
	naqisPresent = map[rune][]string{
		damma: split("ُو ُوَانِ ُونَ ُو ُوَانِ ُونَ ُو ُوَانِ ُونَ ِينَ ُوَانِ ُونَ ُو ُو"),
		kasra: split("ِي ِيَانِ ُونَ ِي ِيَانِ ِينَ ِي ِيَانِ ُونَ ِينَ ِيَانِ ِينَ ِي ِي"),
		fatha: split("َى َيَانِ َوْنَ َى َيَانِ َيْنَ َى َيَانِ َوْنَ َيْنَ َيَانِ َيْنَ َى َى"),
	}
	naqisImperative = map[rune][]string{
		damma: split("ُ ُوَا ُوا ِي ُوَا ُونَ"),
		kasra: split("ِ ِيَا ُوا ِي ِيَا ِينَ"),
		fatha: split("َ َيَا َوْا َيْ َيَا َيْنَ"),
	}
)

// naqis: the last letter is weak and changes with each ending: دَعَا، دَعَوْتُ؛ رَمَى، رَمَيْتُ؛ رَضِيَ، رَضِيتُ.
func (v Verb) naqis() Table {
	f, a := v.Root[0], v.Root[1]
	pastEnd := v.Root[2]
	table := Table{
		Past: glue(func(int) string { return s(f, fatha, a) }, naqisPast[pastEnd]),
		Present: glue(func(i int) string { return s(prefixOf(i), f, sukun, a) },
			naqisPresent[v.Present]),
	}
	wasl := kasra
	if v.Present == damma {
		wasl = damma
	}
	table.Imperative = imperativeCells(s(alif, wasl, f, sukun, a), naqisImperative[v.Present])
	table.Active = s(f, fatha, alif, a, tanwinKasra)
	if v.Present == damma {
		table.Passive = s('م', fatha, f, sukun, a, damma, waw, shadda)
	} else {
		table.Passive = s('م', fatha, f, sukun, a, kasra, ya, shadda)
	}
	return table
}
