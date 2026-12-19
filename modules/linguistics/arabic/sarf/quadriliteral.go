package sarf

import (
	"slices"

	"app/modules/linguistics/arabic"
)

// Four-letter roots (ruba'i): فَعْلَلَ يُفَعْلِلُ (دَحْرَجَ، تَرْجَمَ، زَلْزَلَ، وَسْوَسَ) and تَفَعْلَلَ يَتَفَعْلَلُ (تَدَحْرَجَ).
// Their letters keep their place, so they are conjugated as sound verbs. A waw or ya among them is a consonant
// (وَسْوَسَ، سَيْطَرَ); an alif is not a root letter.

// checkQuadriliteral refuses a four-letter root with a long vowel among its letters.
func (verb Verb) checkQuadriliteral() error {
	if slices.ContainsFunc(verb.rootLetters(), func(rootLetter rune) bool {
		return rootLetter == arabic.UnknownWeak || rootLetter == arabic.Alif || rootLetter == arabic.AlifMaqsura
	}) {
		return ErrWeak
	}
	return nil
}
