package sarf

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// The emphatic nun (nun al-taukid) strengthens a present after the lam of an oath (لَيَكْتُبَنَّ) and an imperative
// (اُكْتُبَنَّ). The heavy one (thaqilah) is a doubled nun, the light one (khafifah) a nun with sukun. They are made from the
// subjunctive, where the nun of the five verbs has already gone:
//   - one person and the dual keep their fatha or alif: يَكْتُبَنَّ، يَكْتُبَانِّ، يَدْعُوَنَّ، يَسْعَيَنَّ؛
//   - the masculine plural drops its waw and the feminine singular its ya, leaving the damma or kasra before them
//     (يَكْتُبُنَّ، تَكْتُبِنَّ); after a fatha they stay, with that vowel (يَسْعَوُنَّ، تَسْعَيِنَّ)؛
//   - the feminine plural adds an alif before the nun (يَكْتُبْنَانِّ).
// The light nun is not used with the dual and the feminine plural.

// Emphatic is the present and the imperative with the emphatic nun.
type Emphatic struct {
	Present         []Cell `json:"present"`
	PresentLight    []Cell `json:"present_light"`
	Imperative      []Cell `json:"imperative"`
	ImperativeLight []Cell `json:"imperative_light"`
}

var (
	heavyNun = string([]rune{arabic.Nun, arabic.Shadda, arabic.Fatha})
	lightNun = string([]rune{arabic.Nun, arabic.Sukun})
	dualNun  = string([]rune{arabic.Nun, arabic.Shadda, arabic.Kasra})
)

// dualPersons take the heavy nun after their alif.
var dualPersons = []PersonKey{ThirdMasculineDual, ThirdFeminineDual, SecondMasculineDual, SecondFeminineDual}

// emphaticBase is what the nun is written after, from the subjunctive of a person, and whether the light nun may follow.
func emphaticBase(personKey PersonKey, subjunctive, present string) (base string, lightAllowed bool) {
	wordLetters := arabic.Split(subjunctive)
	if len(wordLetters) < 2 {
		return "", false
	}
	last := len(wordLetters) - 1
	switch {
	case slices.Contains(femininePluralPersons, personKey):
		return present + string(arabic.Alif), false
	case slices.Contains(dualPersons, personKey):
		return subjunctive, false
	case personKey == ThirdMasculinePlural || personKey == SecondMasculinePlural:
		// يَكْتُبُوا: the alif of the plural goes, then its waw.
		wordLetters = wordLetters[:last]
		return withoutLongLetter(wordLetters, arabic.Waw, arabic.Damma), true
	case personKey == SecondFeminineSingular:
		return withoutLongLetter(wordLetters, arabic.Ya, arabic.Kasra), true
	case wordLetters[last].Character == arabic.AlifMaqsura:
		// يَسْعَى: the alif comes back as the ya it was, with a fatha.
		wordLetters[last] = arabic.Letter{Character: arabic.Ya, Marks: []rune{arabic.Fatha}}
		return arabic.Join(wordLetters), true
	}
	return subjunctive, true
}

// withoutLongLetter drops a last waw or ya that is a long vowel; one with sukun after a fatha stays and takes vowel.
func withoutLongLetter(wordLetters []arabic.Letter, weak, vowel rune) string {
	last := len(wordLetters) - 1
	if last < 1 || wordLetters[last].Character != weak {
		return arabic.Join(wordLetters)
	}
	if wordLetters[last].HasMark(arabic.Sukun) && wordLetters[last-1].VowelMark() == arabic.Fatha {
		wordLetters[last].Marks = []rune{vowel}
		return arabic.Join(wordLetters)
	}
	return arabic.Join(wordLetters[:last])
}

// addEmphatic writes the present and the imperative with the emphatic nun.
func (verb Verb) addEmphatic(table *Table) {
	emphatic := Emphatic{Present: []Cell{}, PresentLight: []Cell{}, Imperative: []Cell{}, ImperativeLight: []Cell{}}
	for index, cell := range table.Present {
		if index >= len(table.Subjunctive) {
			break
		}
		base, lightAllowed := emphaticBase(cell.Person.Key, table.Subjunctive[index].Text, cell.Text)
		if base == "" {
			continue
		}
		nun := heavyNun
		if slices.Contains(dualPersons, cell.Person.Key) || slices.Contains(femininePluralPersons, cell.Person.Key) {
			nun = dualNun
		}
		emphatic.Present = append(emphatic.Present, Cell{cell.Person, respell(base + nun)})
		if lightAllowed {
			emphatic.PresentLight = append(emphatic.PresentLight, Cell{cell.Person, respell(base + lightNun)})
		}
	}
	// The imperative opens as the plain imperative opens: what it puts before the present without its prefix.
	opening, ok := imperativeOpening(*table)
	if ok {
		for _, cells := range []struct{ from, to *[]Cell }{
			{&emphatic.Present, &emphatic.Imperative}, {&emphatic.PresentLight, &emphatic.ImperativeLight},
		} {
			for _, cell := range *cells.from {
				if slices.Contains(secondPersonKeys, cell.Person.Key) {
					*cells.to = append(*cells.to, Cell{cell.Person, respell(opening + withoutPrefix(cell.Text))})
				}
			}
		}
	}
	table.Emphatic = emphatic
}

// withoutPrefix drops the letter that marks the person of a present, with its vowel: تَكْتُبَنَّ is كْتُبَنَّ.
func withoutPrefix(present string) string {
	wordLetters := arabic.Split(present)
	if len(wordLetters) < 2 {
		return present
	}
	return arabic.Join(wordLetters[1:])
}

// imperativeOpening is what the imperative of one man puts before its jussive without prefix: اُ in اُكْتُبْ، أَ in
// أَكْرِمْ, nothing in قُلْ or عَلِّمْ. It is not known when the two do not line up, and then no emphatic imperative is
// written.
func imperativeOpening(table Table) (string, bool) {
	imperative, jussive := cellOf(table.Imperative, SecondMasculineSingular), cellOf(table.Jussive, SecondMasculineSingular)
	if imperative == "" || jussive == "" {
		return "", false
	}
	rest := withoutPrefix(jussive)
	opening, found := strings.CutSuffix(imperative, rest)
	if !found {
		// A doubled verb writes its imperative with a fatha and its jussive with it too (مُدَّ، تَمُدَّ).
		return "", false
	}
	return opening, true
}
