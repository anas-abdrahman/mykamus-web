package sarf

import (
	"strings"

	"app/modules/linguistics/arabic"
)

// Weak verbs of the bare triliteral. Their forms change with the weak letter, so each class is written out as sarf
// books teach it, person by person, in the order of Persons.

func notSound(r rune) bool { return isWeak(r) || r == arabic.Hamza }

// checkMithal: وَعَدَ يَعِدُ and وَجِلَ يَوْجَلُ. Only a waw first, and nothing else weak.
func (v Verb) checkMithal() error {
	if v.Form != 1 || v.Root[0] != arabic.Waw || isWeak(v.Root[1]) || isWeak(v.Root[2]) {
		return ErrWeak
	}
	if v.Root[1] == v.Root[2] {
		return ErrDoubled
	}
	if !arabic.IsVowel(v.Past) || !arabic.IsVowel(v.Present) {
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
	case v.Present == arabic.Damma && v.Root[1] == arabic.Waw, v.Present == arabic.Kasra && v.Root[1] == arabic.Ya,
		v.Present == arabic.Fatha && v.Root[1] == unknown:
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
	case v.Past == arabic.Fatha && v.Present == arabic.Damma && v.Root[2] == arabic.Waw,
		v.Past == arabic.Fatha && v.Present == arabic.Kasra && v.Root[2] == arabic.Ya,
		v.Past == arabic.Fatha && v.Present == arabic.Fatha && v.Root[2] == arabic.Ya,
		v.Past == arabic.Kasra && v.Present == arabic.Fatha && v.Root[2] == unknown:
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
	return s(presentEndings[Persons[i].Key].prefix, arabic.Fatha)
}

// ajwaf: the middle letter is a long vowel, which is shortened before an ending with sukun: قَالَ، قُلْتُ؛ يَقُولُ، يَقُلْنَ.
func (v Verb) ajwaf() Table {
	f, l := v.Root[0], v.Root[2]
	long := map[rune]rune{arabic.Damma: arabic.Waw, arabic.Kasra: arabic.Ya, arabic.Fatha: arabic.Alif}[v.Present]
	short := arabic.Kasra // قِلْتُ is never heard: waw verbs of bab nasara shorten to damma, the rest to kasra
	if v.Present == arabic.Damma {
		short = arabic.Damma
	}

	table := Table{}
	for i, person := range Persons {
		e := pastEndings[person.Key]
		before := s(f, arabic.Fatha, arabic.Alif)
		if e.vowel == arabic.Sukun {
			before = s(f, short)
		}
		table.Past = append(table.Past, Cell{person, attach(before, l, e)})

		pe := presentEndings[person.Key]
		present := s(prefixOf(i), f, v.Present, long)
		if pe.vowel == arabic.Sukun {
			present = s(prefixOf(i), f, v.Present)
		}
		table.Present = append(table.Present, Cell{person, attach(present, l, pe.ending)})

		if ie, ok := imperativeEndings[person.Key]; ok {
			imperative := s(f, v.Present, long)
			if ie.vowel == arabic.Sukun {
				imperative = s(f, v.Present)
			}
			table.Imperative = append(table.Imperative, Cell{person, attach(imperative, l, ie)})
		}
	}
	table.Active = s(f, arabic.Fatha, arabic.Alif, arabic.Hamza, arabic.Kasra, l)
	switch v.Root[1] {
	case arabic.Waw:
		table.Passive = s(arabic.Mim, arabic.Fatha, f, arabic.Damma, arabic.Waw, l)
	case arabic.Ya:
		table.Passive = s(arabic.Mim, arabic.Fatha, f, arabic.Kasra, arabic.Ya, l)
	}
	return table
}

func split(endings string) []string { return strings.Fields(endings) }

// The endings of naqis verbs, after the first two root letters.
var (
	naqisPast = map[rune][]string{
		arabic.Waw: split("َا َوَا َوْا َتْ َتَا َوْنَ َوْتَ َوْتُمَا َوْتُمْ َوْتِ َوْتُمَا َوْتُنَّ َوْتُ َوْنَا"),
		arabic.Ya:  split("َى َيَا َوْا َتْ َتَا َيْنَ َيْتَ َيْتُمَا َيْتُمْ َيْتِ َيْتُمَا َيْتُنَّ َيْتُ َيْنَا"),
		unknown:    split("ِيَ ِيَا ُوا ِيَتْ ِيَتَا ِينَ ِيتَ ِيتُمَا ِيتُمْ ِيتِ ِيتُمَا ِيتُنَّ ِيتُ ِينَا"),
	}
	naqisPresent = map[rune][]string{
		arabic.Damma: split("ُو ُوَانِ ُونَ ُو ُوَانِ ُونَ ُو ُوَانِ ُونَ ِينَ ُوَانِ ُونَ ُو ُو"),
		arabic.Kasra: split("ِي ِيَانِ ُونَ ِي ِيَانِ ِينَ ِي ِيَانِ ُونَ ِينَ ِيَانِ ِينَ ِي ِي"),
		arabic.Fatha: split("َى َيَانِ َوْنَ َى َيَانِ َيْنَ َى َيَانِ َوْنَ َيْنَ َيَانِ َيْنَ َى َى"),
	}
	naqisImperative = map[rune][]string{
		arabic.Damma: split("ُ ُوَا ُوا ِي ُوَا ُونَ"),
		arabic.Kasra: split("ِ ِيَا ُوا ِي ِيَا ِينَ"),
		arabic.Fatha: split("َ َيَا َوْا َيْ َيَا َيْنَ"),
	}
)

// naqis: the last letter is weak and changes with each ending: دَعَا، دَعَوْتُ؛ رَمَى، رَمَيْتُ؛ رَضِيَ، رَضِيتُ.
func (v Verb) naqis() Table {
	f, a := v.Root[0], v.Root[1]
	pastEnd := v.Root[2]
	table := Table{
		Past: glue(func(int) string { return s(f, arabic.Fatha, a) }, naqisPast[pastEnd]),
		Present: glue(func(i int) string { return s(prefixOf(i), f, arabic.Sukun, a) },
			naqisPresent[v.Present]),
	}
	wasl := arabic.Kasra
	if v.Present == arabic.Damma {
		wasl = arabic.Damma
	}
	table.Imperative = imperativeCells(s(arabic.Alif, wasl, f, arabic.Sukun, a), naqisImperative[v.Present])
	table.Active = s(f, arabic.Fatha, arabic.Alif, a, arabic.Kasratan)
	if v.Present == arabic.Damma {
		table.Passive = s(arabic.Mim, arabic.Fatha, f, arabic.Sukun, a, arabic.Damma, arabic.Waw, arabic.Shadda)
	} else {
		table.Passive = s(arabic.Mim, arabic.Fatha, f, arabic.Sukun, a, arabic.Kasra, arabic.Ya, arabic.Shadda)
	}
	return table
}
