package sarf

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// Some verbs are written in the dictionary in the passive (majhul), as they are mostly used so: أُغْمِيَ عَلَيْهِ (he
// fainted), أُعْجِبَ بِـ (he admired), أُصِيبَ بِـ (he was struck by). readMajhul finds the verb whose passive that is.

// readMajhul reads a past written in the passive, with its present when given, as the verb it is the passive of. The
// rules make the passive of each verb the letters could be and keep the one whose passive is what is written. When
// more than one fits, a three-letter root goes before a four-letter one (بُويِعَ is بَايَعَ, not بَوْيَعَ) and the letters
// as written before a long vowel read back as alif (أُوجِدَ is أَوْجَدَ). The passive of a bare verb does not show its
// bab, so its active forms are not known: such a verb is marked ActiveUnknown.
func readMajhul(pastText, presentText string) (Verb, error) {
	pastText, presentText = fathaBeforeAlif(pastText), fathaBeforeAlif(presentText)
	if slices.ContainsFunc(particlesLikePassives, func(particle string) bool {
		return comparisonKey(particle) == comparisonKey(pastText)
	}) {
		return Verb{}, ErrNotVerb
	}
	written := splitFinalShadda(splitLetters(strings.ReplaceAll(pastText, string(arabic.AlifMadda), "أَا")))
	// A passive past ends in a fatha (أُعْجِبَ، أُغْمِيَ، مُدَّ); a noun that starts with a damma mostly does not (قُرْآن).
	if len(written) < 3 || !written[len(written)-1].hasMark(arabic.Fatha) ||
		!(startsWithDamma(written) || isAjwafPassive(written)) {
		return Verb{}, ErrNotVerb
	}
	// rank orders the readings: a three-letter root first, then the spelling as written first.
	var chosen *Verb
	var chosenTable Table
	chosenRank := -1
	for spellingIndex, letters := range activeSpellings(written) {
		for _, verb := range possibleVerbs(letters, nil) {
			rank := spellingIndex
			if verb.isQuadriliteral() {
				rank += 100
			}
			if chosen != nil && rank > chosenRank {
				continue
			}
			for _, tried := range withEveryBab(verb) {
				table, err := conjugateTable(tried)
				if err != nil || len(table.PassivePast) == 0 || !matchesWritten(table.PassivePast[0].Text, pastText) {
					continue
				}
				if presentText != "" && !matchesWritten(table.PassivePresent[0].Text, presentText) {
					continue
				}
				switch {
				case chosen == nil || rank < chosenRank:
					chosen, chosenTable, chosenRank = &tried, table, rank
				case !samePassive(chosenTable, table):
					return Verb{}, ErrAmbiguous
				}
			}
		}
	}
	if chosen == nil {
		return Verb{}, ErrNotVerb
	}
	verb := *chosen
	verb.WrittenMajhul = true
	verb.ActiveUnknown = verb.Form == 1
	return verb, nil
}

// particlesLikePassives are words written like the passive of a bare verb that are not verbs: ثُمَّ، رُبَّ، هُنَّ، كُلَّ
// (like جُنَّ), حِينَ and تِيكَ (like قِيلَ).
var particlesLikePassives = []string{
	string([]rune{arabic.Tha, arabic.Damma, arabic.Mim, arabic.Shadda, arabic.Fatha}),
	string([]rune{arabic.Ra, arabic.Damma, arabic.Ba, arabic.Shadda, arabic.Fatha}),
	string([]rune{arabic.Heh, arabic.Damma, arabic.Nun, arabic.Shadda, arabic.Fatha}),
	string([]rune{arabic.Kaf, arabic.Damma, arabic.Lam, arabic.Shadda, arabic.Fatha}),
	string([]rune{arabic.Hah, arabic.Kasra, arabic.Ya, arabic.Nun, arabic.Fatha}),
	string([]rune{arabic.Ta, arabic.Kasra, arabic.Ya, arabic.Kaf, arabic.Fatha}),
}

// startsWithDamma says whether the first vowel written is a damma, as every passive past has (كُتِبَ، أُكْرِمَ،
// اُسْتُخْرِجَ).
func startsWithDamma(written []letter) bool {
	for _, one := range written {
		if vowel := one.vowelMark(); vowel != 0 {
			return vowel == arabic.Damma
		}
	}
	return false
}

// isAjwafPassive says whether a past starts as the passive of a bare ajwaf verb does: a kasra, then a long ya (قِيلَ،
// بِيعَ).
func isAjwafPassive(written []letter) bool {
	return written[0].vowelMark() == arabic.Kasra && written[1].character == arabic.Ya && written[1].vowelMark() == 0
}

// activeSpellings are the letters of the active past a passive could come from: as written; with a long ya or waw in
// the middle back as the alif it was (قِيلَ from قَالَ، أُصِيبَ from أَصَابَ، قُوتِلَ from قَاتَلَ); and with a last ya back
// as the alif maqsura it was (أُغْمِيَ from أَغْمَى).
func activeSpellings(written []letter) [][]letter {
	spellings := [][]letter{written}
	last := len(written) - 1
	for index := 1; index < last; index++ {
		isLong := (written[index].character == arabic.Ya || written[index].character == arabic.Waw) &&
			written[index].vowelMark() == 0 && !written[index].hasMark(arabic.Shadda)
		if isLong {
			spellings = append(spellings, slices.Concat(written[:index], []letter{{character: arabic.Alif}}, written[index+1:]))
		}
	}
	if written[last].character == arabic.Ya {
		for _, spelling := range slices.Clone(spellings) {
			spellings = append(spellings, slices.Concat(spelling[:last], []letter{{character: arabic.AlifMaqsura}}))
		}
	}
	return spellings
}

// withEveryBab gives a bare verb every bab, as its passive does not show which it has; a derived verb has none.
func withEveryBab(verb Verb) []Verb {
	if verb.Form != 1 {
		return []Verb{verb}
	}
	vowels := []rune{arabic.Fatha, arabic.Kasra, arabic.Damma}
	all := []Verb{}
	for _, pastVowel := range vowels {
		for _, presentVowel := range vowels {
			tried := verb
			tried.PastVowel, tried.PresentVowel = pastVowel, presentVowel
			all = append(all, tried)
		}
	}
	return all
}

// samePassive reports whether two tables write the passive alike.
func samePassive(first, second Table) bool {
	texts := func(table Table) []string {
		forms := []string{}
		for _, cell := range slices.Concat(table.PassivePast, table.PassivePresent) {
			forms = append(forms, cell.Text)
		}
		return forms
	}
	return slices.Equal(texts(first), texts(second))
}

// keepPassiveOnly empties what a bare verb read from its passive cannot show: every active form, and the nouns made
// from them. The passive and the passive participle stay.
func (table *Table) keepPassiveOnly() {
	table.Past, table.Present, table.Imperative = []Cell{}, []Cell{}, []Cell{}
	table.Subjunctive, table.Jussive, table.Prohibition = []Cell{}, []Cell{}, []Cell{}
	table.Active, table.Noun, table.Place, table.Instance, table.Manner = "", "", "", "", ""
	table.MimiMasdar = ""
	table.Elative, table.ElativeFeminine, table.Pattern = "", "", ""
}

// majhulEntryNote says why the headword is a passive, and what its active is when that is known.
func (verb Verb) majhulEntryNote(table Table) Note {
	text := "Kamus menulis kata kerja ini dalam bentuk majhul (pasif), kerana ia biasa dipakai begitu. Madi majhul: huruf pertama berdhammah dan 'ain fi'il berkasrah; mudari' majhul: huruf awal berdhammah dan 'ain fi'il berfathah."
	examples := []Example{show(table.PassivePast[0].Text), show(table.PassivePresent[0].Text)}
	if verb.ActiveUnknown {
		text += " Bentuk majhul tidak menunjukkan bab kata kerja ma'lumnya, jadi hanya jadual majhul dipaparkan."
	} else {
		text += " Jadual ma'lum (aktif) juga dipaparkan di bawah."
		examples = []Example{{Before: table.Past[0].Text, After: table.PassivePast[0].Text},
			{Before: table.Present[0].Text, After: table.PassivePresent[0].Text}}
	}
	return Note{Rule: "Entri majhul", Text: text, Examples: examples}
}
