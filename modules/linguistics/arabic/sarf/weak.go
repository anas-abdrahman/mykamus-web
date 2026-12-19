package sarf

import (
	"strings"

	"app/modules/linguistics/arabic"
)

// Weak verbs of the bare triliteral. Their forms change with the weak letter, so each class is written out as sarf
// books teach it, person by person, in the order of Persons.

func isWeakOrHamza(rootLetter rune) bool {
	return isWeakRootLetter(rootLetter) || rootLetter == arabic.Hamza
}

// checkMithal: وَعَدَ يَعِدُ and وَجِلَ يَوْجَلُ. Only a waw first, and nothing else weak.
func (verb Verb) checkMithal() error {
	if verb.Form != FormOne || verb.firstLetter() != arabic.Waw || isWeakRootLetter(verb.middleLetter()) ||
		isWeakRootLetter(verb.lastLetter()) {
		return ErrWeak
	}
	if verb.middleLetter() == verb.lastLetter() {
		return ErrDoubled
	}
	if !arabic.IsVowel(verb.PastVowel) || !arabic.IsVowel(verb.PresentVowel) {
		return ErrVowel
	}
	return nil
}

// checkAjwaf: قَالَ يَقُولُ (waw), بَاعَ يَبِيعُ (ya), خَافَ يَخَافُ (fatha: waw or ya, not shown).
func (verb Verb) checkAjwaf() error {
	// A hamza last is welcome (جَاءَ، شَاءَ، سَاءَ); first it is not, as no such verb is in use.
	if verb.Form != FormOne || isWeakOrHamza(verb.firstLetter()) || isWeakRootLetter(verb.lastLetter()) {
		return ErrWeak
	}
	switch {
	case verb.PresentVowel == arabic.Damma && verb.middleLetter() == arabic.Waw,
		verb.PresentVowel == arabic.Kasra && verb.middleLetter() == arabic.Ya,
		verb.PresentVowel == arabic.Fatha && verb.middleLetter() == arabic.UnknownWeak:
		return nil
	}
	return ErrVowel
}

// checkNaqis: دَعَا يَدْعُو، رَمَى يَرْمِي، سَعَى يَسْعَى، رَضِيَ يَرْضَى.
// A naqis verb may have a second weak letter (lafif): a waw first that the present drops (وَقَى يَقِي، lafif mafruq), or a
// waw or ya in the middle that stays a consonant (رَوَى يَرْوِي، قَوِيَ يَقْوَى، حَيِيَ يَحْيَا، lafif maqrun). Not both.
func (verb Verb) checkNaqis() error {
	first, middle := verb.firstLetter(), verb.middleLetter()
	isMafruq := first == arabic.Waw && verb.DropsWaw
	isMaqrun := middle == arabic.Waw || middle == arabic.Ya
	// A hamza is welcome (أَتَى يَأْتِي، رَأَى); رَأَى alone drops it in the present, as only it is heard so.
	seesWithoutHamza := verb.Root == [3]rune{arabic.Ra, arabic.Hamza, arabic.Ya}
	if verb.Form != FormOne || (isWeakRootLetter(first) && !isMafruq) || (isWeakRootLetter(middle) && !isMaqrun) ||
		(isMafruq && isMaqrun) || (verb.DropsHamza && !seesWithoutHamza) {
		return ErrWeak
	}
	if first == middle {
		return ErrDoubled
	}
	switch {
	case verb.PastVowel == arabic.Fatha && verb.PresentVowel == arabic.Damma && verb.lastLetter() == arabic.Waw,
		verb.PastVowel == arabic.Fatha && verb.PresentVowel == arabic.Kasra && verb.lastLetter() == arabic.Ya,
		verb.PastVowel == arabic.Fatha && verb.PresentVowel == arabic.Fatha && verb.lastLetter() == arabic.Ya,
		verb.PastVowel == arabic.Kasra && verb.PresentVowel == arabic.Fatha && verb.lastLetter() == arabic.UnknownWeak,
		// وَلِيَ يَلِي، وَرِثَ is not one: only lafif mafruq has a kasra in both.
		isMafruq && verb.PastVowel == arabic.Kasra && verb.PresentVowel == arabic.Kasra &&
			verb.lastLetter() == arabic.UnknownWeak:
		return nil
	}
	return ErrVowel
}

// cellsWithEndings writes, for each of the fourteen persons, its stem followed by its ending.
func cellsWithEndings(stemFor func(personIndex int) string, endings []string) []Cell {
	cells := make([]Cell, len(endings))
	for personIndex, ending := range endings {
		cells[personIndex] = Cell{Persons[personIndex], stemFor(personIndex) + ending}
	}
	return cells
}

// imperativeCells writes the imperative of the six second persons: the stem and each ending.
func imperativeCells(stem string, endings []string) []Cell {
	cells := make([]Cell, len(endings))
	for index, ending := range endings {
		cells[index] = Cell{secondPersons[index], stem + ending}
	}
	return cells
}

// presentPrefix is the letter that marks the person in the present, with its fatha: يَ، تَ، أَ، نَ.
func presentPrefix(personIndex int) string {
	return arabic.Compose(presentEndings[Persons[personIndex].Key].prefixLetter, arabic.Fatha)
}

// conjugateAjwaf: the middle letter is a long vowel, which is shortened before an ending with sukun:
// قَالَ، قُلْتُ؛ يَقُولُ، يَقُلْنَ.
func (verb Verb) conjugateAjwaf() Table {
	first, last := verb.firstLetter(), verb.lastLetter()
	longVowelLetter := map[rune]rune{arabic.Damma: arabic.Waw, arabic.Kasra: arabic.Ya, arabic.Fatha: arabic.Alif}[verb.PresentVowel]
	// The past is shortened to a damma for waw verbs of bab nasara (قُلْتُ), and to a kasra for the rest (بِعْتُ، خِفْتُ).
	shortPastVowel := arabic.Kasra
	if verb.PresentVowel == arabic.Damma {
		shortPastVowel = arabic.Damma
	}

	table := Table{}
	for personIndex, person := range Persons {
		pastEnding := pastEndings[person.Key]
		past := arabic.Compose(first, arabic.Fatha, arabic.Alif)
		if pastEnding.vowel == arabic.Sukun {
			past = arabic.Compose(first, shortPastVowel)
		}
		table.Past = append(table.Past, Cell{person, attachEnding(past, last, pastEnding)})

		presentEnding := presentEndings[person.Key]
		present := arabic.Compose(presentPrefix(personIndex), first, verb.PresentVowel, longVowelLetter)
		if presentEnding.vowel == arabic.Sukun {
			present = arabic.Compose(presentPrefix(personIndex), first, verb.PresentVowel)
		}
		table.Present = append(table.Present, Cell{person, attachEnding(present, last, presentEnding.personEnding)})

		if imperativeEnding, isSecondPerson := imperativeEndings[person.Key]; isSecondPerson {
			imperative := arabic.Compose(first, verb.PresentVowel, longVowelLetter)
			if imperativeEnding.vowel == arabic.Sukun {
				imperative = arabic.Compose(first, verb.PresentVowel)
			}
			table.Imperative = append(table.Imperative, Cell{person, attachEnding(imperative, last, imperativeEnding)})
		}
	}
	table.Active = arabic.Compose(first, arabic.Fatha, arabic.Alif, arabic.Hamza, arabic.Kasra, last)
	if last == arabic.Hamza {
		// جَائِئٌ is not said: its last hamza turns weak and the word ends like a naqis one (qalb): جَاءٍ، شَاءٍ.
		table.Active = arabic.Compose(first, arabic.Fatha, arabic.Alif, arabic.Hamza, arabic.Kasratan)
	}
	switch verb.middleLetter() {
	case arabic.Waw:
		table.Passive = arabic.Compose(arabic.Mim, arabic.Fatha, first, arabic.Damma, arabic.Waw, last)
	case arabic.Ya:
		table.Passive = arabic.Compose(arabic.Mim, arabic.Fatha, first, arabic.Kasra, arabic.Ya, last)
	}
	return table
}

// endingsList reads a row of endings written with spaces between them.
func endingsList(endings string) []string { return strings.Fields(endings) }

// The endings of naqis verbs, after the first two root letters, in the order of Persons.
var (
	// naqisPastEndings, by the last root letter: waw (دَعَا), ya (رَمَى، سَعَى), or not shown (رَضِيَ).
	naqisPastEndings = map[rune][]string{
		arabic.Waw:         endingsList("َا َوَا َوْا َتْ َتَا َوْنَ َوْتَ َوْتُمَا َوْتُمْ َوْتِ َوْتُمَا َوْتُنَّ َوْتُ َوْنَا"),
		arabic.Ya:          endingsList("َى َيَا َوْا َتْ َتَا َيْنَ َيْتَ َيْتُمَا َيْتُمْ َيْتِ َيْتُمَا َيْتُنَّ َيْتُ َيْنَا"),
		arabic.UnknownWeak: endingsList("ِيَ ِيَا ُوا ِيَتْ ِيَتَا ِينَ ِيتَ ِيتُمَا ِيتُمْ ِيتِ ِيتُمَا ِيتُنَّ ِيتُ ِينَا"),
	}
	// naqisPresentEndings, by the vowel of the present: يَدْعُو، يَرْمِي، يَسْعَى.
	naqisPresentEndings = map[rune][]string{
		arabic.Damma: endingsList("ُو ُوَانِ ُونَ ُو ُوَانِ ُونَ ُو ُوَانِ ُونَ ِينَ ُوَانِ ُونَ ُو ُو"),
		arabic.Kasra: endingsList("ِي ِيَانِ ُونَ ِي ِيَانِ ِينَ ِي ِيَانِ ُونَ ِينَ ِيَانِ ِينَ ِي ِي"),
		arabic.Fatha: endingsList("َى َيَانِ َوْنَ َى َيَانِ َيْنَ َى َيَانِ َوْنَ َيْنَ َيَانِ َيْنَ َى َى"),
	}
	// naqisImperativeEndings, by the vowel of the present, for the six second persons.
	naqisImperativeEndings = map[rune][]string{
		arabic.Damma: endingsList("ُ ُوَا ُوا ِي ُوَا ُونَ"),
		arabic.Kasra: endingsList("ِ ِيَا ُوا ِي ِيَا ِينَ"),
		arabic.Fatha: endingsList("َ َيَا َوْا َيْ َيَا َيْنَ"),
	}
)

// conjugateNaqis: the last letter is weak and changes with each ending: دَعَا، دَعَوْتُ؛ رَمَى، رَمَيْتُ؛ رَضِيَ، رَضِيتُ.
func (verb Verb) conjugateNaqis() Table {
	first, middle := verb.firstLetter(), verb.middleLetter()
	table := Table{
		Past: cellsWithEndings(func(int) string { return arabic.Compose(first, arabic.Fatha, middle) },
			naqisPastEndings[verb.lastLetter()]),
		Present: cellsWithEndings(func(personIndex int) string {
			if verb.DropsWaw {
				return arabic.Compose(presentPrefix(personIndex), middle)
			}
			if verb.DropsHamza {
				return arabic.Compose(presentPrefix(personIndex), first)
			}
			return arabic.Compose(presentPrefix(personIndex), first, arabic.Sukun, middle)
		}, naqisPresentEndings[verb.PresentVowel]),
	}
	// The alif that starts the imperative takes a damma when the present does (اُدْعُ), else a kasra (اِرْمِ). A verb
	// that drops its waw needs none: its imperative is the middle letter alone (قِ، لِ).
	waslVowel := arabic.Kasra
	if verb.PresentVowel == arabic.Damma {
		waslVowel = arabic.Damma
	}
	imperativeStem := arabic.Compose(arabic.Alif, waslVowel, first, arabic.Sukun, middle)
	if verb.DropsWaw {
		imperativeStem = string(middle)
	}
	if verb.DropsHamza {
		imperativeStem = string(first) // رَ، رَيَا، رَوْا
	}
	table.Imperative = imperativeCells(imperativeStem, naqisImperativeEndings[verb.PresentVowel])
	table.Active = arabic.Compose(first, arabic.Fatha, arabic.Alif, middle, arabic.Kasratan)
	if verb.PresentVowel == arabic.Damma {
		table.Passive = arabic.Compose(arabic.Mim, arabic.Fatha, first, arabic.Sukun, middle, arabic.Damma, arabic.Waw, arabic.Shadda)
	} else {
		table.Passive = arabic.Compose(arabic.Mim, arabic.Fatha, first, arabic.Sukun, middle, arabic.Kasra, arabic.Ya, arabic.Shadda)
	}
	return table
}
