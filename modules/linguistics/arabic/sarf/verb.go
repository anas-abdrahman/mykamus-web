package sarf

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// Kinds of verb, by their root letters.
const (
	Sound  = "salim"
	Hamzah = "mahmuz"
	Mithal = "mithal"
	Ajwaf  = "ajwaf"
	Naqis  = "naqis"
	Mudaaf = "mudhaaf"
	// Lafif names a naqis verb with a second weak letter (وَقَى، رَوَى، اِسْتَوْلَى); it is conjugated as naqis.
	Lafif = "lafif"
)

// The forms of a three-letter root: the bare verb and the nine derived forms, numbered as the books are numbered in the
// West (I to X).
const (
	FormOne   = 1  // فَعَلَ
	FormTwo   = 2  // فَعَّلَ
	FormThree = 3  // فَاعَلَ
	FormFour  = 4  // أَفْعَلَ
	FormFive  = 5  // تَفَعَّلَ
	FormSix   = 6  // تَفَاعَلَ
	FormSeven = 7  // اِنْفَعَلَ
	FormEight = 8  // اِفْتَعَلَ
	FormNine  = 9  // اِفْعَلَّ
	FormTen   = 10 // اِسْتَفْعَلَ
)

// The forms of a four-letter root (ruba'i), numbered after the ten of the three-letter root.
const (
	// FormQuadriliteral is فَعْلَلَ يُفَعْلِلُ: دَحْرَجَ، تَرْجَمَ، زَلْزَلَ.
	FormQuadriliteral = 11
	// FormQuadriliteralReflexive is تَفَعْلَلَ يَتَفَعْلَلُ: تَدَحْرَجَ، تَزَلْزَلَ.
	FormQuadriliteralReflexive = 12
	// FormQuadriliteralDoubled is اِفْعَلَلَّ يَفْعَلِلُّ, its last letter doubled: اِطْمَأَنَّ، اِقْشَعَرَّ، اِشْمَأَزَّ.
	FormQuadriliteralDoubled = 13
	// FormNineLengthened is اِفْعَالَّ يَفْعَالُّ, form IX with a long alif, said of colours and looks, made stronger:
	// اِدْهَامَّ، اِمْلَاسَّ، اِحْمَارَّ. It has three root letters.
	FormNineLengthened = 14
)

// Verb is what the rules need: the form (FormOne for the bare triliteral, FormTwo to FormTen for the derived forms), the kind, the three
// root letters (a hamza written ء) and, for form 1, the vowel of the middle root letter in the past and in the present
// (its bab). A sound verb with a hamza is conjugated as a sound one and then spelt by spellWord.
type Verb struct {
	Form         int
	Kind         string
	Root         [3]rune
	PastVowel    rune
	PresentVowel rune
	// DropsWaw says that a mithal verb loses its waw in the present: وَعَدَ يَعِدُ, but وَجِلَ يَوْجَلُ.
	DropsWaw bool
	// FourthLetter is the last root letter of a four-letter root (forms 11 and 12), whose first three are in Root.
	FourthLetter rune
	// FirstLetterUnknown says the first root letter was taken into the ta of form 8 (اِتَّصَلَ، اِتَّخَذَ), so the
	// headword does not show whether it was a waw, a ya, a ta or a hamza. It is conjugated alike either way.
	FirstLetterUnknown bool
	// DropsHamza says that the present of رَأَى loses its hamza: يَرَى، رَ، يُرَى, while its past keeps it (رَأَيْتُ).
	DropsHamza bool
	// Masdar is the masdar of a bare verb as its entry writes it (فَرَح), without tanwin; no rule makes it.
	Masdar string
	// WrittenMajhul says the headword is the passive of this verb (أُغْمِيَ for أَغْمَى), as the dictionary writes it.
	WrittenMajhul bool
	// ActiveUnknown says only the passive is known: a bare verb written in the passive does not show its bab.
	ActiveUnknown bool
}

// isQuadriliteral reports whether the verb has a four-letter root.
func (verb Verb) isQuadriliteral() bool {
	return verb.Form == FormQuadriliteral || verb.Form == FormQuadriliteralReflexive || verb.Form == FormQuadriliteralDoubled
}

// firstLetter is fa' al-fi'l, the first root letter.
func (verb Verb) firstLetter() rune { return verb.Root[0] }

// middleLetter is 'ain al-fi'l, the second root letter.
func (verb Verb) middleLetter() rune { return verb.Root[1] }

// thirdLetter is the third root letter of a four-letter root.
func (verb Verb) thirdLetter() rune { return verb.Root[2] }

// lastLetter is lam al-fi'l, the last root letter: the third of a three-letter root, the fourth of a four-letter one.
func (verb Verb) lastLetter() rune {
	if verb.isQuadriliteral() {
		return verb.FourthLetter
	}
	return verb.Root[2]
}

// rootLetters are all the root letters, three or four.
func (verb Verb) rootLetters() []rune {
	if verb.isQuadriliteral() {
		return []rune{verb.Root[0], verb.Root[1], verb.Root[2], verb.FourthLetter}
	}
	return verb.Root[:]
}

// unknownFirstLetterText is how a root writes a first letter taken into the ta of form 8: a waw, a ya, a ta or a hamza.
var unknownFirstLetterText = strings.Join([]string{string(arabic.Waw), string(arabic.Ya), string(arabic.Ta),
	string(arabic.Hamza)}, arabic.RootAlternativeSeparator)

// RootText is the root written with spaces: "ك ت ب". A waw or ya the dictionary does not show is "و/ي".
func (verb Verb) RootText() string {
	letters := verb.rootLetters()
	written := make([]string, len(letters))
	for index, rootLetter := range letters {
		written[index] = string(rootLetter)
		if rootLetter == arabic.UnknownWeak {
			written[index] = arabic.UnknownWeakText
		}
	}
	if verb.FirstLetterUnknown {
		written[0] = unknownFirstLetterText
	}
	return strings.Join(written, " ")
}

// kindName is the kind shown to readers: a sound verb with a hamza is named mahmuz.
func (verb Verb) kindName() string {
	if verb.Kind == Sound && slices.Contains(verb.rootLetters(), arabic.Hamza) {
		return Hamzah
	}
	if verb.Kind == Naqis && (arabic.IsWeak(verb.firstLetter()) || arabic.IsWeak(verb.middleLetter())) {
		return Lafif
	}
	return verb.Kind
}
