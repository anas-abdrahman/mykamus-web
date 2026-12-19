package sarf

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// Weak verbs of the derived forms whose weak letter changes. A weak first letter (أَوْجَدَ) or a weak middle letter in
// forms II, III, V and VI (قَوَّمَ، تَعَاوَنَ) keeps its place, so those verbs are conjugated as sound ones.

// ajwafDerivedForms are the derived forms whose middle weak letter becomes a long vowel: أَقَامَ، اِنْقَادَ، اِخْتَارَ،
// اِسْتَقَامَ.
var ajwafDerivedForms = []int{FormFour, FormSeven, FormEight, FormTen}

// soundWeakFirstLetterForms are the derived forms in which a waw or ya as the first root letter keeps its place.
// Form 8 is left out: its ta takes the waw in (اِتَّصَلَ).
var soundWeakFirstLetterForms = []int{FormTwo, FormThree, FormFour, FormFive, FormSix, FormSeven, FormTen}

// soundWeakMiddleLetterForms are the derived forms in which a waw or ya as the middle root letter keeps its place when it
// is written as a consonant: قَوَّمَ، تَعَاوَنَ، and أَحْوَجَ، اِزْدَوَجَ، اِسْتَجْوَبَ (an alif there is ajwaf instead).
var soundWeakMiddleLetterForms = []int{FormTwo, FormThree, FormFour, FormFive, FormSix, FormEight, FormTen}

// keepsWeakLetter says whether a waw or ya at this place of the root is written as a consonant in this form.
func (verb Verb) keepsWeakLetter(rootIndex int) bool {
	rootLetter := verb.Root[rootIndex]
	if rootLetter != arabic.Waw && rootLetter != arabic.Ya {
		return false
	}
	switch rootIndex {
	case 0:
		// In form 8 the waw or ya is taken into the ta (اِتَّصَلَ، اِتَّسَرَ), which assimilateFormEight writes.
		return slices.Contains(soundWeakFirstLetterForms, verb.Form) || verb.Form == FormEight
	case 1:
		// عَوِرَ، حَوِلَ: a waw or ya with a vowel of its own after the first letter of a bare verb, with a kasra.
		return slices.Contains(soundWeakMiddleLetterForms, verb.Form) ||
			(verb.Form == FormOne && verb.Kind == Sound && verb.PastVowel == arabic.Kasra)
	}
	return false
}

// checkAjwafDerived: أَقَامَ يُقِيمُ، اِنْقَادَ يَنْقَادُ، اِخْتَارَ يَخْتَارُ، اِسْتَقَامَ يَسْتَقِيمُ.
func (verb Verb) checkAjwafDerived() error {
	if !slices.Contains(ajwafDerivedForms, verb.Form) {
		return ErrForm
	}
	// A hamza last is welcome (أَسَاءَ يُسِيءُ، أَضَاءَ).
	if isWeakOrHamza(verb.firstLetter()) || isWeakRootLetter(verb.lastLetter()) {
		return ErrWeak
	}
	if verb.Form == FormSeven && verb.firstLetter() == arabic.Nun {
		return ErrForm
	}
	return nil
}

// checkNaqisDerived: سَمَّى، نَادَى، أَعْطَى، تَلَقَّى، تَنَاسَى، اِنْقَضَى، اِشْتَرَى، اِسْتَدْعَى.
//
// A second weak letter (lafif) is taken when it keeps its place: a waw or ya first in the forms that keep one
// (أَوْفَى يُوفِي إِيفَاء), or a waw or ya in the middle (سَوَّى، اِحْتَوَى، اِسْتَوْلَى، أَحْيَا). Not both.
func (verb Verb) checkNaqisDerived() error {
	first, middle := verb.firstLetter(), verb.middleLetter()
	firstKept := verb.keepsWeakLetter(0)
	middleKept := middle == arabic.Waw || middle == arabic.Ya
	// A hamza first or in the middle is welcome (تَأَدَّى، اِرْتَأَى).
	if (isWeakRootLetter(first) && !firstKept) || (isWeakRootLetter(middle) && !middleKept) || (firstKept && middleKept) {
		return ErrWeak
	}
	if verb.Form == FormSeven && verb.firstLetter() == arabic.Nun {
		return ErrForm
	}
	if verb.firstLetter() == verb.middleLetter() {
		return ErrDoubled
	}
	return nil
}

// withoutLastVowel drops the short vowel at the end of a piece of a word, so an ending can bring its own.
func withoutLastVowel(piece string) string {
	characters := []rune(piece)
	if len(characters) > 0 && arabic.IsVowel(characters[len(characters)-1]) {
		characters = characters[:len(characters)-1]
	}
	return string(characters)
}

// naqisDerivedPresentClass is the vowel whose naqis endings the present takes: يُعْطِي (kasra), but يَتَلَقَّى and
// يَتَنَاسَى (fatha) in forms 5 and 6.
func (verb Verb) naqisDerivedPresentClass() rune {
	if verb.Form == FormFive || verb.Form == FormSix {
		return arabic.Fatha
	}
	return arabic.Kasra
}

// conjugateNaqisDerived: the last letter is weak. The past ends like رَمَى and the present like يَرْمِي or يَسْعَى.
func (verb Verb) conjugateNaqisDerived() Table {
	presentClass := verb.naqisDerivedPresentClass()
	pastStem := withoutLastVowel(verb.pastStem())
	presentStem := withoutLastVowel(verb.presentStem(verb.presentMiddleVowel()))
	table := Table{
		Past: cellsWithEndings(func(int) string { return pastStem }, naqisPastEndings[arabic.Ya]),
		Present: cellsWithEndings(func(personIndex int) string {
			prefixLetter := presentEndings[Persons[personIndex].Key].prefixLetter
			return arabic.Compose(prefixLetter, verb.prefixVowel(), presentStem)
		}, naqisPresentEndings[presentClass]),
		Imperative: imperativeCells(withoutLastVowel(verb.imperativeStem()), naqisImperativeEndings[presentClass]),
		Active:     arabic.Compose(arabic.Mim, arabic.Damma, withoutLastVowel(verb.presentStem(arabic.Kasra)), arabic.Kasratan),
		Passive: arabic.Compose(arabic.Mim, arabic.Damma, withoutLastVowel(verb.presentStem(arabic.Fatha)), arabic.Fathatan,
			arabic.AlifMaqsura),
		Noun: verb.naqisDerivedVerbalNoun(),
	}
	return table
}

// naqisDerivedVerbalNoun: تَسْمِيَة، مُنَادَاة، إِعْطَاء، تَلَقٍّ، تَنَاسٍ، اِنْقِضَاء، اِشْتِرَاء، اِسْتِدْعَاء.
func (verb Verb) naqisDerivedVerbalNoun() string {
	first, middle := verb.firstLetter(), verb.middleLetter()
	switch verb.Form {
	case FormTwo:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Sukun, middle, arabic.Kasra, arabic.Ya, arabic.Fatha,
			arabic.TaMarbuta)
	case FormThree:
		return arabic.Compose(arabic.Mim, arabic.Damma, first, arabic.Fatha, arabic.Alif, middle, arabic.Fatha, arabic.Alif,
			arabic.TaMarbuta)
	case FormFour:
		return arabic.Compose(arabic.Hamza, arabic.Kasra, first, arabic.Sukun, middle, arabic.Fatha, arabic.Alif, arabic.Hamza)
	case FormFive:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Shadda, arabic.Kasratan)
	case FormSix:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, arabic.Alif, middle, arabic.Kasratan)
	case FormSeven:
		return arabic.Compose(arabic.Alif, arabic.Kasra, arabic.Nun, arabic.Sukun, first, arabic.Kasra, middle, arabic.Fatha,
			arabic.Alif, arabic.Hamza)
	case FormEight:
		return arabic.Compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, arabic.Ta, arabic.Kasra, middle, arabic.Fatha,
			arabic.Alif, arabic.Hamza)
	case FormTen:
		return arabic.Compose(arabic.Alif, arabic.Kasra, arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Kasra, first, arabic.Sukun,
			middle, arabic.Fatha, arabic.Alif, arabic.Hamza)
	}
	return ""
}

// ajwafDerivedPastShort is the past before an ending with sukun, up to the first root letter and its vowel:
// أَقَ in أَقَمْتُ، اِنْقَ in اِنْقَدْتُ، اِخْتَ in اِخْتَرْتُ، اِسْتَقَ in اِسْتَقَمْتُ. Before other endings an alif follows.
func (verb Verb) ajwafDerivedPastShort() string {
	first := verb.firstLetter()
	switch verb.Form {
	case FormFour:
		return arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Fatha)
	case FormSeven:
		return arabic.Compose(arabic.Alif, arabic.Kasra, arabic.Nun, arabic.Sukun, first, arabic.Fatha)
	case FormEight:
		return arabic.Compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, arabic.Ta, arabic.Fatha)
	case FormTen:
		return arabic.Compose(arabic.Alif, arabic.Kasra, arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Fatha, first, arabic.Fatha)
	}
	return ""
}

// ajwafDerivedPresentShort is the present stem before an ending with sukun, without the letter that marks the person:
// قِ in يُقِمْنَ، نْقَ in يَنْقَدْنَ، خْتَ in يَخْتَرْنَ، سْتَقِ in يَسْتَقِمْنَ. firstVowel is the vowel of the first
// root letter in forms 4 and 10, which the passive participle changes to a fatha.
func (verb Verb) ajwafDerivedPresentShort(firstVowel rune) string {
	first := verb.firstLetter()
	switch verb.Form {
	case FormFour:
		return arabic.Compose(first, firstVowel)
	case FormSeven:
		return arabic.Compose(arabic.Nun, arabic.Sukun, first, arabic.Fatha)
	case FormEight:
		return arabic.Compose(first, arabic.Sukun, arabic.Ta, arabic.Fatha)
	case FormTen:
		return arabic.Compose(arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Fatha, first, firstVowel)
	}
	return ""
}

// ajwafDerivedLongLetter is the long vowel of the present: ya in يُقِيمُ and يَسْتَقِيمُ, alif in يَنْقَادُ and يَخْتَارُ.
func (verb Verb) ajwafDerivedLongLetter() rune {
	if verb.Form == FormFour || verb.Form == FormTen {
		return arabic.Ya
	}
	return arabic.Alif
}

// ajwafDerivedImperativeStart is what comes before the present stem in the imperative: أَ in form 4, اِ in the rest.
func (verb Verb) ajwafDerivedImperativeStart() string {
	if verb.Form == FormFour {
		return arabic.Compose(arabic.Hamza, arabic.Fatha)
	}
	return arabic.Compose(arabic.Alif, arabic.Kasra)
}

// conjugateAjwafDerived: the middle letter is a long vowel, shortened before an ending with sukun:
// أَقَامَ، أَقَمْتُ؛ يُقِيمُ، يُقِمْنَ؛ أَقِمْ، أَقِيمُوا.
func (verb Verb) conjugateAjwafDerived() Table {
	last := verb.lastLetter()
	longLetter := verb.ajwafDerivedLongLetter()
	pastShort := verb.ajwafDerivedPastShort()
	presentShort := verb.ajwafDerivedPresentShort(arabic.Kasra)
	imperativeShort := arabic.Compose(verb.ajwafDerivedImperativeStart(), presentShort)

	table := Table{}
	for _, person := range Persons {
		pastEnding := pastEndings[person.Key]
		past := arabic.Compose(pastShort, arabic.Alif)
		if pastEnding.vowel == arabic.Sukun {
			past = pastShort
		}
		table.Past = append(table.Past, Cell{person, attachEnding(past, last, pastEnding)})

		presentEnding := presentEndings[person.Key]
		present := arabic.Compose(presentEnding.prefixLetter, verb.prefixVowel(), presentShort, longLetter)
		if presentEnding.vowel == arabic.Sukun {
			present = arabic.Compose(presentEnding.prefixLetter, verb.prefixVowel(), presentShort)
		}
		table.Present = append(table.Present, Cell{person, attachEnding(present, last, presentEnding.personEnding)})

		if imperativeEnding, isSecondPerson := imperativeEndings[person.Key]; isSecondPerson {
			imperative := arabic.Compose(imperativeShort, longLetter)
			if imperativeEnding.vowel == arabic.Sukun {
				imperative = imperativeShort
			}
			table.Imperative = append(table.Imperative, Cell{person, attachEnding(imperative, last, imperativeEnding)})
		}
	}
	table.Active = arabic.Compose(arabic.Mim, arabic.Damma, presentShort, longLetter, last)
	table.Passive = arabic.Compose(arabic.Mim, arabic.Damma, verb.ajwafDerivedPresentShort(arabic.Fatha), arabic.Alif, last)
	table.Noun = verb.ajwafDerivedVerbalNoun()
	return table
}

// ajwafDerivedVerbalNoun: إِقَامَة، اِنْقِيَاد، اِخْتِيَار، اِسْتِقَامَة.
func (verb Verb) ajwafDerivedVerbalNoun() string {
	first, last := verb.firstLetter(), verb.lastLetter()
	switch verb.Form {
	case FormFour:
		return arabic.Compose(arabic.Hamza, arabic.Kasra, first, arabic.Fatha, arabic.Alif, last, arabic.Fatha, arabic.TaMarbuta)
	case FormSeven:
		return arabic.Compose(arabic.Alif, arabic.Kasra, arabic.Nun, arabic.Sukun, first, arabic.Kasra, arabic.Ya, arabic.Fatha,
			arabic.Alif, last)
	case FormEight:
		return arabic.Compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, arabic.Ta, arabic.Kasra, arabic.Ya, arabic.Fatha,
			arabic.Alif, last)
	case FormTen:
		return arabic.Compose(arabic.Alif, arabic.Kasra, arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Kasra, first, arabic.Fatha,
			arabic.Alif, last, arabic.Fatha, arabic.TaMarbuta)
	}
	return ""
}

// classifyDerived names the kind of a derived verb read from its past: a past ending in alif maqsura is naqis
// (أَعْطَى); in forms 4, 7, 8 and 10 an alif in the middle of the root is ajwaf (أَقَامَ). Which weak letter it was
// does not change how these are conjugated, so it is left unknown.
func classifyDerived(verb Verb) Verb {
	switch {
	case verb.middleLetter() == verb.lastLetter() && slices.Contains(mudaafForms, verb.Form):
		verb.Kind = Mudaaf
	case verb.lastLetter() == arabic.AlifMaqsura:
		verb.Kind, verb.Root[2] = Naqis, arabic.UnknownWeak
	case verb.middleLetter() == arabic.Alif && slices.Contains(ajwafDerivedForms, verb.Form):
		verb.Kind, verb.Root[1] = Ajwaf, arabic.UnknownWeak
	}
	return verb
}

// looksLikeElative says a headword could be a noun of the pattern أَفْعَل with a weak last letter (أَعْلَى، أَدْنَى) or a
// weak middle letter (أَطْيَب، أَطْوَل، أَنْوَر), which is written exactly like a form 4 verb.
func looksLikeElative(verb Verb, presentText string) bool {
	if strings.TrimSpace(presentText) != "" || verb.Form != FormFour {
		return false
	}
	return verb.Kind == Naqis || (verb.Kind == Sound && arabic.IsWeak(verb.middleLetter()))
}
