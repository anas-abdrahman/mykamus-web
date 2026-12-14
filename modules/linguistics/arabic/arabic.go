// Package arabic names the letters and marks of Arabic script, so code says arabic.Ta and arabic.Fatha instead of
// typing the characters, and holds what every Arabic engine (sarf now; nahu, i'rab and the text analyser later)
// needs to read and write the script. Text a teacher reads, such as the endings of a sarf table, stays in Arabic.
package arabic

import (
	"slices"
	"strings"
)

// Letters, in the order of the alphabet, named as Unicode names them.
const (
	Hamza          = 'ء'
	AlifMadda      = 'آ'
	HamzaOnAlif    = 'أ'
	HamzaOnWaw     = 'ؤ'
	HamzaUnderAlif = 'إ'
	HamzaOnYa      = 'ئ'
	Alif           = 'ا'
	Ba             = 'ب'
	TaMarbuta      = 'ة'
	Ta             = 'ت'
	Tha            = 'ث'
	Jim            = 'ج'
	Hah            = 'ح'
	Kha            = 'خ'
	Dal            = 'د'
	Thal           = 'ذ'
	Ra             = 'ر'
	Zay            = 'ز'
	Sin            = 'س'
	Shin           = 'ش'
	Sad            = 'ص'
	Dad            = 'ض'
	Tah            = 'ط'
	Zah            = 'ظ'
	Ain            = 'ع'
	Ghain          = 'غ'
	Tatweel        = 'ـ'
	Fa             = 'ف'
	Qaf            = 'ق'
	Kaf            = 'ك'
	Lam            = 'ل'
	Mim            = 'م'
	Nun            = 'ن'
	Heh            = 'ه'
	Waw            = 'و'
	AlifMaqsura    = 'ى'
	Ya             = 'ي'
)

// Marks (harakat), as they follow a letter.
const (
	Fathatan = '\u064B' // ـً
	Dammatan = '\u064C' // ـٌ
	Kasratan = '\u064D' // ـٍ
	Fatha    = '\u064E' // ـَ
	Damma    = '\u064F' // ـُ
	Kasra    = '\u0650' // ـِ
	Shadda   = '\u0651' // ـّ
	Sukun    = '\u0652' // ـْ
)

// IsMark reports whether the character is a mark: a vowel, a tanwin, shadda or sukun.
func IsMark(character rune) bool { return character >= Fathatan && character <= Sukun }

// IsVowel reports whether the character is one of the three short vowels.
func IsVowel(character rune) bool {
	return character == Fatha || character == Damma || character == Kasra
}

// IsHamza reports whether the character is a hamza, on its own or on any seat.
func IsHamza(character rune) bool {
	return character == Hamza || character == HamzaOnAlif || character == HamzaOnWaw || character == HamzaUnderAlif ||
		character == HamzaOnYa
}

// IsThroatLetter reports whether the character is a letter of the throat (huruf halqi): a hamza on any seat, ha, kha,
// ain, ghain or heh. A bare triliteral verb takes a fatha in both its past and its present (fataha yaftahu) only when
// its middle or last root letter is one of these.
func IsThroatLetter(character rune) bool {
	return IsHamza(character) || character == Hah || character == Kha || character == Ain || character == Ghain ||
		character == Heh
}

// IsWeak reports whether the character is a weak letter (harf 'illah): alif, waw, ya or alif maqsura.
func IsWeak(character rune) bool {
	return character == Alif || character == Waw || character == Ya || character == AlifMaqsura
}

// Normal writes the marks on each letter in one order, shadda first, so that the same word is always the same text,
// and drops the tatweel, which only stretches a word.
func Normal(text string) string {
	characters := []rune(strings.ReplaceAll(text, string(Tatweel), ""))
	ordered := make([]rune, 0, len(characters))
	for letterIndex := 0; letterIndex < len(characters); {
		ordered = append(ordered, characters[letterIndex])
		marksEnd := letterIndex + 1
		for marksEnd < len(characters) && IsMark(characters[marksEnd]) {
			marksEnd++
		}
		marks := slices.Clone(characters[letterIndex+1 : marksEnd])
		slices.SortStableFunc(marks, func(first, second rune) int {
			if first == Shadda {
				return -1
			}
			if second == Shadda {
				return 1
			}
			return 0
		})
		ordered = append(ordered, marks...)
		letterIndex = marksEnd
	}
	return string(ordered)
}
