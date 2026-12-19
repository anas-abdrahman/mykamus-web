package sarf

import (
	"slices"

	"app/modules/linguistics/arabic"
)

// presentStem is the present without the letter that marks the person and without the last root letter: كْتُ in
// يَكْتُبُ. middleVowel is the vowel of the middle root letter, which the participles change.
func (verb Verb) presentStem(middleVowel rune) string {
	first, middle := verb.firstLetter(), verb.middleLetter()
	switch verb.Form {
	case FormOne:
		return arabic.Compose(first, arabic.Sukun, middle, middleVowel)
	case FormTwo:
		return arabic.Compose(first, arabic.Fatha, middle, arabic.Shadda, middleVowel)
	case FormThree:
		return arabic.Compose(first, arabic.Fatha, arabic.Alif, middle, middleVowel)
	case FormFour:
		return arabic.Compose(first, arabic.Sukun, middle, middleVowel)
	case FormFive:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Shadda, middleVowel)
	case FormSix:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, arabic.Alif, middle, middleVowel)
	case FormSeven:
		return arabic.Compose(arabic.Nun, arabic.Sukun, first, arabic.Fatha, middle, middleVowel)
	case FormEight:
		return arabic.Compose(first, arabic.Sukun, arabic.Ta, arabic.Fatha, middle, middleVowel)
	case FormNine:
		return arabic.Compose(first, arabic.Sukun, middle, arabic.Fatha, verb.lastLetter(), middleVowel)
	case FormTen:
		return arabic.Compose(arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Fatha, first, arabic.Sukun, middle, middleVowel)
	case FormNineLengthened:
		return arabic.Compose(first, arabic.Sukun, middle, arabic.Fatha, arabic.Alif, verb.lastLetter(), middleVowel)
	case FormQuadriliteral:
		return arabic.Compose(first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), middleVowel)
	case FormQuadriliteralReflexive:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), middleVowel)
	case FormQuadriliteralDoubled:
		return arabic.Compose(first, arabic.Sukun, middle, arabic.Fatha, verb.thirdLetter(), arabic.Sukun, verb.lastLetter(),
			middleVowel)
	}
	return ""
}

// presentMiddleVowel is the vowel of the middle root letter in the present.
func (verb Verb) presentMiddleVowel() rune {
	switch verb.Form {
	case FormOne:
		return verb.PresentVowel
	case FormFive, FormSix, FormQuadriliteralReflexive:
		return arabic.Fatha
	}
	return arabic.Kasra
}

// pastStem is the past without the last root letter: كَتَ in كَتَبَ.
func (verb Verb) pastStem() string {
	first, middle := verb.firstLetter(), verb.middleLetter()
	switch verb.Form {
	case FormOne:
		return arabic.Compose(first, arabic.Fatha, middle, verb.PastVowel)
	case FormTwo:
		return arabic.Compose(first, arabic.Fatha, middle, arabic.Shadda, arabic.Fatha)
	case FormThree:
		return arabic.Compose(first, arabic.Fatha, arabic.Alif, middle, arabic.Fatha)
	case FormFour:
		return arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Sukun, middle, arabic.Fatha)
	case FormFive:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Shadda, arabic.Fatha)
	case FormSix:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, arabic.Alif, middle, arabic.Fatha)
	case FormSeven:
		return arabic.Compose(arabic.Alif, arabic.Kasra, arabic.Nun, arabic.Sukun, first, arabic.Fatha, middle, arabic.Fatha)
	case FormEight:
		return arabic.Compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, arabic.Ta, arabic.Fatha, middle, arabic.Fatha)
	case FormNine:
		return arabic.Compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Fatha, verb.lastLetter(), arabic.Fatha)
	case FormTen:
		return arabic.Compose(arabic.Alif, arabic.Kasra, arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Fatha, first, arabic.Sukun,
			middle, arabic.Fatha)
	case FormNineLengthened:
		return arabic.Compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Fatha, arabic.Alif, verb.lastLetter(),
			arabic.Fatha)
	case FormQuadriliteral:
		return arabic.Compose(first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), arabic.Fatha)
	case FormQuadriliteralReflexive:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), arabic.Fatha)
	case FormQuadriliteralDoubled:
		return arabic.Compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Fatha, verb.thirdLetter(),
			arabic.Sukun, verb.lastLetter(), arabic.Fatha)
	}
	return ""
}

// prefixVowel is the vowel of the letter that marks the person in the present: يُ for forms 2 to 4 and the
// four-letter فَعْلَلَ (يُدَحْرِجُ), يَ for the rest.
func (verb Verb) prefixVowel() rune {
	if (verb.Form >= FormTwo && verb.Form <= FormFour) || verb.Form == FormQuadriliteral {
		return arabic.Damma
	}
	return arabic.Fatha
}

// heardImperatives are the imperatives heard without their hamza: خُذْ، كُلْ، مُرْ.
var heardImperatives = [][3]rune{
	{arabic.Hamza, arabic.Kha, arabic.Thal}, {arabic.Hamza, arabic.Kaf, arabic.Lam}, {arabic.Hamza, arabic.Mim, arabic.Ra},
}

// imperativeStem is the imperative without the last root letter.
func (verb Verb) imperativeStem() string {
	if verb.Form == FormOne && slices.Contains(heardImperatives, verb.Root) {
		return arabic.Compose(verb.middleLetter(), arabic.Damma)
	}
	if verb.Kind == Mithal && verb.DropsWaw {
		return arabic.Compose(verb.middleLetter(), verb.PresentVowel)
	}
	stem := verb.presentStem(verb.presentMiddleVowel())
	switch verb.Form {
	case FormOne:
		if verb.PresentVowel == arabic.Damma {
			return arabic.Compose(arabic.Alif, arabic.Damma, stem)
		}
		return arabic.Compose(arabic.Alif, arabic.Kasra, stem)
	case FormFour:
		return arabic.Compose(arabic.Hamza, arabic.Fatha, stem)
	case FormSeven, FormEight, FormNine, FormTen, FormQuadriliteralDoubled, FormNineLengthened:
		return arabic.Compose(arabic.Alif, arabic.Kasra, stem)
	}
	return stem
}

// verbalNoun is the masdar of a derived form, which follows a rule.
func (verb Verb) verbalNoun() string {
	first, middle, last := verb.firstLetter(), verb.middleLetter(), verb.lastLetter()
	switch verb.Form {
	case FormTwo:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Sukun, middle, arabic.Kasra, arabic.Ya, last)
	case FormThree:
		return arabic.Compose(arabic.Mim, arabic.Damma, first, arabic.Fatha, arabic.Alif, middle, arabic.Fatha, last, arabic.Fatha,
			arabic.TaMarbuta)
	case FormFour:
		return arabic.Compose(arabic.Hamza, arabic.Kasra, first, arabic.Sukun, middle, arabic.Fatha, arabic.Alif, last)
	case FormFive:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Shadda, arabic.Damma, last)
	case FormSix:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, arabic.Alif, middle, arabic.Damma, last)
	case FormSeven:
		return arabic.Compose(arabic.Alif, arabic.Kasra, arabic.Nun, arabic.Sukun, first, arabic.Kasra, middle, arabic.Fatha,
			arabic.Alif, last)
	case FormEight:
		return arabic.Compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, arabic.Ta, arabic.Kasra, middle, arabic.Fatha,
			arabic.Alif, last)
	case FormTen:
		return arabic.Compose(arabic.Alif, arabic.Kasra, arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Kasra, first, arabic.Sukun,
			middle, arabic.Fatha, arabic.Alif, last)
	case FormQuadriliteral:
		return arabic.Compose(first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), arabic.Fatha, last, arabic.Fatha,
			arabic.TaMarbuta)
	case FormQuadriliteralReflexive:
		return arabic.Compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), arabic.Damma,
			last)
	case FormNine:
		return arabic.Compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Kasra, last, arabic.Fatha, arabic.Alif,
			last)
	case FormNineLengthened:
		// اِفْعِيلَال: اِدْهِيمَام، اِحْمِيرَار
		return arabic.Compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Kasra, arabic.Ya, last, arabic.Fatha,
			arabic.Alif, last)
	case FormQuadriliteralDoubled:
		// اِفْعِلَّال: اِقْشِعْرَار، اِطْمِئْنَان
		return arabic.Compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Kasra, verb.thirdLetter(), arabic.Sukun,
			last, arabic.Fatha, arabic.Alif, last)
	}
	return ""
}
