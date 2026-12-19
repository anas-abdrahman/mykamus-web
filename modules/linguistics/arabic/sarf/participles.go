package sarf

import (
	"slices"

	"app/modules/linguistics/arabic"
)

// Declension is a participle for one, two and many, men and women, as said on its own (nominative): كَاتِبٌ كَاتِبَانِ
// كَاتِبُونَ كَاتِبَةٌ كَاتِبَتَانِ كَاتِبَاتٌ. Only the sound plurals are made; a broken plural (كُتَّاب، كَتَبَة) is heard,
// not ruled, and is in the dictionary when it is used.
type Declension struct {
	Singular       string `json:"singular"`
	Dual           string `json:"dual"`
	Plural         string `json:"plural"`
	Feminine       string `json:"feminine"`
	FeminineDual   string `json:"feminine_dual"`
	FemininePlural string `json:"feminine_plural"`
}

// decline makes the declension of a participle: one ending in a consonant (كَاتِب، مُسْتَمِرّ), one whose last ya went
// (دَاعٍ، مُعْطٍ), or one ending in an alif maqsura (مُعْطًى).
func decline(participle string) *Declension {
	wordLetters := arabic.Split(participle)
	if len(wordLetters) < 2 {
		return nil
	}
	last := len(wordLetters) - 1
	with := func(stem []arabic.Letter, characters ...rune) string {
		return respell(arabic.Join(stem) + string(characters))
	}
	switch {
	case wordLetters[last].HasMark(arabic.Kasratan):
		// دَاعٍ: its ya comes back before an ending, and goes before the waw of the plural.
		stem := slices.Clone(wordLetters)
		stem[last] = arabic.Letter{Character: stem[last].Character}
		withKasra := func(characters ...rune) string {
			return with(stem, append([]rune{arabic.Kasra, arabic.Ya, arabic.Fatha}, characters...)...)
		}
		return &Declension{
			Singular: participle, Dual: withKasra(arabic.Alif, arabic.Nun, arabic.Kasra),
			Plural:   with(stem, arabic.Damma, arabic.Waw, arabic.Nun, arabic.Fatha),
			Feminine: withKasra(arabic.TaMarbuta, arabic.Dammatan), FeminineDual: withKasra(arabic.Ta, arabic.Fatha,
				arabic.Alif, arabic.Nun, arabic.Kasra),
			FemininePlural: withKasra(arabic.Alif, arabic.Ta, arabic.Dammatan),
		}
	case wordLetters[last].Character == arabic.AlifMaqsura:
		// مُعْطًى: its alif is a ya before an ending, a waw-less fatha before the plural, and an alif before ة.
		stem := slices.Clone(wordLetters[:last])
		stem[last-1].Marks = []rune{arabic.Fatha}
		return &Declension{
			Singular: participle, Dual: with(stem, arabic.Ya, arabic.Fatha, arabic.Alif, arabic.Nun, arabic.Kasra),
			Plural:   with(stem, arabic.Waw, arabic.Sukun, arabic.Nun, arabic.Fatha),
			Feminine: with(stem, arabic.Alif, arabic.TaMarbuta, arabic.Dammatan),
			FeminineDual: with(stem, arabic.Alif, arabic.Ta, arabic.Fatha, arabic.Alif, arabic.Nun,
				arabic.Kasra),
			FemininePlural: with(stem, arabic.Ya, arabic.Fatha, arabic.Alif, arabic.Ta, arabic.Dammatan),
		}
	case wordLetters[last].VowelMark() != 0 || wordLetters[last].Character == arabic.Alif:
		return nil
	}
	// كَاتِب، مُسْتَمِرّ: the endings go after the last letter, which keeps its shadda.
	stem := slices.Clone(wordLetters)
	stem[last].Marks = slices.DeleteFunc(slices.Clone(stem[last].Marks), func(mark rune) bool { return mark != arabic.Shadda })
	return &Declension{
		Singular: with(stem, arabic.Dammatan), Dual: with(stem, arabic.Fatha, arabic.Alif, arabic.Nun, arabic.Kasra),
		Plural:   with(stem, arabic.Damma, arabic.Waw, arabic.Nun, arabic.Fatha),
		Feminine: with(stem, arabic.Fatha, arabic.TaMarbuta, arabic.Dammatan),
		FeminineDual: with(stem, arabic.Fatha, arabic.Ta, arabic.Fatha, arabic.Alif, arabic.Nun,
			arabic.Kasra),
		FemininePlural: with(stem, arabic.Fatha, arabic.Alif, arabic.Ta, arabic.Dammatan),
	}
}
