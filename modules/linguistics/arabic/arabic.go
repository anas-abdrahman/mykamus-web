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
	Fathatan = 'ً'
	Dammatan = 'ٌ'
	Kasratan = 'ٍ'
	Fatha    = 'َ'
	Damma    = 'ُ'
	Kasra    = 'ِ'
	Shadda   = 'ّ'
	Sukun    = 'ْ'
)

// IsMark reports whether r is a mark: a vowel, a tanwin, shadda or sukun.
func IsMark(r rune) bool { return r >= Fathatan && r <= Sukun }

// IsVowel reports whether r is one of the three short vowels.
func IsVowel(r rune) bool { return r == Fatha || r == Damma || r == Kasra }

// IsHamza reports whether r is a hamza, on its own or on any seat.
func IsHamza(r rune) bool {
	return r == Hamza || r == HamzaOnAlif || r == HamzaOnWaw || r == HamzaUnderAlif || r == HamzaOnYa
}

// IsWeak reports whether r is a weak letter (harf 'illah): alif, waw, ya or alif maqsura.
func IsWeak(r rune) bool { return r == Alif || r == Waw || r == Ya || r == AlifMaqsura }

// Normal writes the marks on each letter in one order, shadda first, so that the same word is always the same text,
// and drops the tatweel, which only stretches a word.
func Normal(text string) string {
	runes := []rune(strings.ReplaceAll(text, string(Tatweel), ""))
	out := make([]rune, 0, len(runes))
	for i := 0; i < len(runes); {
		out = append(out, runes[i])
		j := i + 1
		for j < len(runes) && IsMark(runes[j]) {
			j++
		}
		marks := slices.Clone(runes[i+1 : j])
		slices.SortStableFunc(marks, func(x, y rune) int {
			if x == Shadda {
				return -1
			}
			if y == Shadda {
				return 1
			}
			return 0
		})
		out = append(out, marks...)
		i = j
	}
	return string(out)
}
