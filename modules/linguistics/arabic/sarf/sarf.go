// Package sarf conjugates Arabic verbs by the rules of sarf. It is deterministic: the same verb always gives the same
// table, and every form comes from a rule written here, never from a guess (ADR-008). Verbs it cannot yet conjugate
// correctly are refused with a reason, not approximated.
//
// What it covers:
//   - sound and hamzated verbs of the bare triliteral (all six abwab) and of the derived forms II to VIII and X;
//   - weak verbs of the bare triliteral: mithal (وَعَدَ), ajwaf (قَالَ، بَاعَ، خَافَ) and naqis (دَعَا، رَمَى، سَعَى، رَضِيَ);
//   - weak verbs of the derived forms: ajwaf in IV, VII, VIII and X (أَقَامَ، اِخْتَارَ), naqis in II to X (أَعْطَى،
//     اِشْتَرَى), and a weak letter that keeps its place (قَوَّمَ، أَوْجَدَ);
//   - doubled verbs (mudha'af) of forms I, III, IV, VI, VII, VIII and X (مَدَّ، أَحَبَّ، اِسْتَمَرَّ);
//   - lafif, a naqis verb with a second weak letter: وَقَى يَقِي قِ، رَوَى يَرْوِي، اِسْتَوْلَى، أَوْفَى.
//
// For each: the past, the present (indicative, subjunctive and jussive), the imperative and the prohibition for every
// person, and the active and passive participles; the verbal noun too for the derived forms, whose verbal nouns follow
// a rule.
//
// The three root letters are called firstLetter, middleLetter and lastLetter: in sarf, fa', 'ain and lam al-fi'l.
package sarf

import (
	"slices"

	"app/modules/linguistics/arabic"
)

// Refusal says why a verb is not conjugated.
type Refusal struct{ Reason string }

func (refusal Refusal) Error() string { return refusal.Reason }

// Reasons for refusing.
var (
	ErrWeak    = Refusal{"Kata kerja mu'tal jenis ini belum disokong."}
	ErrDoubled = Refusal{"Kata kerja mudha'af belum disokong."}
	ErrForm    = Refusal{"Wazan ini belum disokong."}
	ErrVowel   = Refusal{"Baris kata kerja tidak lengkap atau tidak dikenali."}
)

func isWeakRootLetter(rootLetter rune) bool {
	return rootLetter == arabic.UnknownWeak || arabic.IsWeak(rootLetter)
}

// Check refuses what the rules do not yet cover.
func (verb Verb) Check() error {
	if verb.isQuadriliteral() {
		return verb.checkQuadriliteral()
	}
	isFormNine := verb.Form == FormNine || verb.Form == FormNineLengthened
	if verb.Form < FormOne || (verb.Form > FormTen && verb.Form != FormNineLengthened) || (isFormNine && verb.Kind != Mudaaf) {
		return ErrForm
	}
	switch {
	case verb.Kind == Mithal:
		return verb.checkMithal()
	case verb.Kind == Ajwaf && verb.Form == FormOne:
		return verb.checkAjwaf()
	case verb.Kind == Ajwaf:
		return verb.checkAjwafDerived()
	case verb.Kind == Naqis && verb.Form == FormOne:
		return verb.checkNaqis()
	case verb.Kind == Naqis:
		return verb.checkNaqisDerived()
	case verb.Kind == Mudaaf:
		return verb.checkMudaaf()
	}
	for rootIndex, rootLetter := range verb.Root {
		if isWeakRootLetter(rootLetter) && !verb.keepsWeakLetter(rootIndex) {
			return ErrWeak
		}
	}
	if verb.middleLetter() == verb.lastLetter() && !slices.Contains(soundDoubledForms, verb.Form) {
		return ErrDoubled
	}
	if verb.Form == FormSeven && verb.firstLetter() == arabic.Nun {
		return ErrForm
	}
	if verb.Form == FormOne && (!arabic.IsVowel(verb.PastVowel) || !arabic.IsVowel(verb.PresentVowel)) {
		return ErrVowel
	}
	return nil
}

// conjugateSound conjugates a verb whose root letters keep their place: sound, hamzated and mithal verbs.
func (verb Verb) conjugateSound() Table {
	last := verb.lastLetter()
	table := Table{}
	pastStem := verb.pastStem()
	presentStem := verb.presentStem(verb.presentMiddleVowel())
	if verb.Kind == Mithal && verb.DropsWaw {
		presentStem = arabic.Compose(verb.middleLetter(), verb.PresentVowel)
	}
	for _, person := range Persons {
		table.Past = append(table.Past, Cell{person, attachEnding(pastStem, last, pastEndings[person.Key])})

		presentEnding := presentEndings[person.Key]
		present := arabic.Compose(presentEnding.prefixLetter, verb.prefixVowel(), presentStem)
		table.Present = append(table.Present, Cell{person, attachEnding(present, last, presentEnding.personEnding)})

		if imperativeEnding, isSecondPerson := imperativeEndings[person.Key]; isSecondPerson {
			table.Imperative = append(table.Imperative,
				Cell{person, attachEnding(verb.imperativeStem(), last, imperativeEnding)})
		}
	}

	first, middle := verb.firstLetter(), verb.middleLetter()
	if verb.Form == FormOne {
		table.Active = arabic.Compose(first, arabic.Fatha, arabic.Alif, middle, arabic.Kasra, last)
		table.Passive = arabic.Compose(arabic.Mim, arabic.Fatha, first, arabic.Sukun, middle, arabic.Damma, arabic.Waw, last)
	} else {
		table.Active = arabic.Compose(arabic.Mim, arabic.Damma, verb.presentStem(arabic.Kasra), last)
		table.Passive = arabic.Compose(arabic.Mim, arabic.Damma, verb.presentStem(arabic.Fatha), last)
		table.Noun = verb.verbalNoun()
	}
	return table
}

// Conjugate writes the table of a verb, with the nouns made from it, or says why it cannot.
func Conjugate(verb Verb) (Table, error) {
	table, err := conjugateTable(verb)
	if err != nil {
		return Table{}, err
	}
	if verb.Kind == "" {
		verb.Kind = Sound
	}
	verb.addNouns(&table)
	table.Notes = verb.explain(table)
	if verb.Masdar != "" && verb.Form == FormOne {
		table.Noun = arabic.Normal(verb.Masdar)
	}
	table.Line = table.Istilahi()
	table.Wonder = verb.wonder(table)
	if table.Active != "" {
		table.ActiveForms = decline(table.Active)
	}
	if table.Passive != "" {
		table.PassiveForms = decline(table.Passive)
	}
	if verb.WrittenMajhul {
		table.Majhul = true
		table.Notes = append([]Note{verb.majhulEntryNote(table)}, table.Notes...)
	}
	if verb.ActiveUnknown {
		table.ActiveUnknown = true
		verb.keepPassiveOnly(&table)
		table.Notes = []Note{verb.majhulEntryNote(table)}
	}
	return table, nil
}

// conjugateTable writes the verb's own forms: its tenses, moods, imperative, participles and verbal noun.
func conjugateTable(verb Verb) (Table, error) {
	if verb.Kind == "" {
		verb.Kind = Sound
	}
	if err := verb.Check(); err != nil {
		return Table{}, err
	}
	var table Table
	switch {
	case verb.Kind == Ajwaf && verb.Form == FormOne:
		table = verb.conjugateAjwaf()
	case verb.Kind == Ajwaf:
		table = verb.conjugateAjwafDerived()
	case verb.Kind == Naqis && verb.Form == FormOne:
		table = verb.conjugateNaqis()
	case verb.Kind == Naqis:
		table = verb.conjugateNaqisDerived()
	case verb.Kind == Mudaaf:
		table = verb.conjugateMudaaf()
	default:
		table = verb.conjugateSound()
	}
	table.Form, table.Kind, table.Root = verb.Form, verb.kindName(), verb.RootText()
	table.Category, table.Bab = Category(verb.Form), verb.bab()
	table.PassivePast, table.PassivePresent = verb.conjugatePassive()
	// Every form is written whole first; then the ta of form 8 takes in its first letter, and then each word is spelt.
	table.forEachWord(func(word string) string { return spellWord(verb.assimilateFormEight(word)) })
	verb.addMoods(&table)
	verb.addEmphatic(&table)
	return table, nil
}
