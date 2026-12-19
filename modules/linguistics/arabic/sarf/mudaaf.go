package sarf

import (
	"slices"

	"app/modules/linguistics/arabic"
)

// Doubled verbs (mudha'af): the middle and last root letters are the same. They are written apart first, as a sound
// verb would be (مَدَدَ، يَمْدُدُ), then joined by idgham wherever both carry a vowel: مَدَّ، يَمُدُّ. Before an ending with
// sukun they stay apart: مَدَدْتُ، يَمْدُدْنَ.

// mudaafForms are the forms in which a doubled root is joined by idgham. In forms 2 and 5 the middle letter already
// carries a shadda, so the verb is conjugated as a sound one (حَدَّدَ، تَحَدَّدَ).
var mudaafForms = []int{FormOne, FormThree, FormFour, FormSix, FormSeven, FormEight, FormNine, FormTen, FormNineLengthened}

// soundDoubledForms are the forms in which a doubled root is conjugated as a sound verb.
var soundDoubledForms = []int{FormTwo, FormFive}

// pastVowelOfDoubled is the vowel of the past of a bare triliteral doubled verb, which the dictionary does not show:
// its past is written joined (مَدَّ). It is read from the present: a present with fatha belongs to bab sami'a, whose past
// has kasra (عَضَّ يَعَضُّ، عَضِضْتُ); a present with damma or kasra to bab nasara or daraba, whose past has fatha
// (مَدَّ يَمُدُّ، مَدَدْتُ؛ فَرَّ يَفِرُّ، فَرَرْتُ). This is a rule of thumb an Arabic teacher should confirm per verb.
func pastVowelOfDoubled(presentVowel rune) rune {
	if presentVowel == arabic.Fatha {
		return arabic.Kasra
	}
	return arabic.Fatha
}

// checkMudaaf refuses the doubled verbs the rules do not cover.
func (verb Verb) checkMudaaf() error {
	if !slices.Contains(mudaafForms, verb.Form) {
		return ErrForm
	}
	// Form 9 keeps a waw or ya in the middle as a consonant (اِبْيَضَّ، اِسْوَدَّ، اِحْوَلَّ); no other doubled verb does.
	// A waw first that stays in the present is a letter like any other (وَدَّ يَوَدُّ).
	keptWawFirst := verb.Form == FormOne && verb.firstLetter() == arabic.Waw
	if (isWeakRootLetter(verb.firstLetter()) && !keptWawFirst) || (isWeakRootLetter(verb.middleLetter()) && verb.Form != FormNine) {
		return ErrWeak
	}
	if verb.Form == FormSeven && verb.firstLetter() == arabic.Nun {
		return ErrForm
	}
	if verb.Form == FormOne && (!arabic.IsVowel(verb.PastVowel) || !arabic.IsVowel(verb.PresentVowel)) {
		return ErrVowel
	}
	return nil
}

// conjugateMudaaf writes the verb apart, as a sound one, then joins the doubled letters.
func (verb Verb) conjugateMudaaf() Table {
	apart := verb
	apart.Kind = Sound
	table := apart.conjugateSound()
	// The imperative of one man is written joined with a fatha (مُدَّ، أَحِبَّ، اِسْتَمِرَّ). Written apart with
	// sukun (اُمْدُدْ) it is correct too, and is how the Qur'an often has it.
	table.Imperative[0].Text = attachEnding(apart.imperativeStem(), verb.lastLetter(), personEnding{arabic.Fatha, ""})

	doubled := verb.lastLetter()
	for _, cells := range [][]Cell{table.Past, table.Present} {
		for index := range cells {
			cells[index].Text = joinDoubledLetters(cells[index].Text, doubled)
		}
	}
	for index := range table.Imperative {
		table.Imperative[index].Text = dropUnneededWasl(joinDoubledLetters(table.Imperative[index].Text, doubled))
	}
	table.Active = joinDoubledLetters(table.Active, doubled)
	table.Passive = joinDoubledLetters(table.Passive, doubled)
	table.Noun = joinDoubledLetters(table.Noun, doubled)
	if verb.Form == FormNine || verb.Form == FormQuadriliteralDoubled || verb.Form == FormNineLengthened {
		// اِحْمَرَّ takes no object: it has no passive participle.
		table.Passive = ""
	}
	return table
}

// joinDoubledLetters applies idgham to the last place where the doubled letter is written twice in a row and both
// carry a vowel (the second may carry none at the end of a word, where the case ending is left out). The first one's
// vowel moves to the letter before it when that letter has sukun (يَمْدُدُ is يَمُدُّ); otherwise it is dropped
// (مَدَدَ is مَدَّ، حَاجَجَ is حَاجَّ).
func joinDoubledLetters(word string, doubled rune) string {
	if word == "" {
		return ""
	}
	wordLetters := arabic.Split(word)
	for index := len(wordLetters) - 2; index >= 0; index-- {
		first, second := wordLetters[index], wordLetters[index+1]
		if first.Character != doubled || second.Character != doubled {
			continue
		}
		isLastLetter := index+1 == len(wordLetters)-1
		firstVowel := first.VowelMark()
		secondHasVowel := second.VowelMark() != 0 || (isLastLetter && len(second.Marks) == 0)
		// A second letter with a shadda already holds the nun of the ending (ظَنَنَّ، يَظْنُنَّ): the two stay apart.
		if firstVowel == 0 || first.HasMark(arabic.Shadda) || second.HasMark(arabic.Shadda) ||
			second.HasMark(arabic.Sukun) || !secondHasVowel {
			return word
		}
		if index > 0 && wordLetters[index-1].HasMark(arabic.Sukun) {
			wordLetters[index-1].Marks = []rune{firstVowel}
		}
		joined := arabic.Letter{Character: doubled, Marks: append([]rune{arabic.Shadda}, second.Marks...)}
		wordLetters = slices.Concat(wordLetters[:index], []arabic.Letter{joined}, wordLetters[index+2:])
		return arabic.Normal(arabic.Join(wordLetters))
	}
	return word
}

// dropUnneededWasl drops the alif at the start of an imperative once the letter after it has a vowel of its own:
// اُمُدَّ is مُدَّ. The alif is only there to begin a word whose first letter has sukun.
func dropUnneededWasl(word string) string {
	wordLetters := arabic.Split(word)
	if len(wordLetters) > 1 && wordLetters[0].Character == arabic.Alif && wordLetters[1].VowelMark() != 0 {
		return arabic.Normal(arabic.Join(wordLetters[1:]))
	}
	return word
}

// splitFinalShadda writes a last letter that carries a shadda as the two letters it stands for, so a doubled verb is
// read with its three root letters: مَدَّ as م د د, اِسْتَمَرَّ as ا س ت م ر ر.
func splitFinalShadda(wordLetters []arabic.Letter) []arabic.Letter {
	if len(wordLetters) == 0 || !wordLetters[len(wordLetters)-1].HasMark(arabic.Shadda) {
		return wordLetters
	}
	last := wordLetters[len(wordLetters)-1]
	secondMarks := slices.DeleteFunc(slices.Clone(last.Marks), func(mark rune) bool { return mark == arabic.Shadda })
	return slices.Concat(wordLetters[:len(wordLetters)-1],
		[]arabic.Letter{{Character: last.Character}, {Character: last.Character, Marks: secondMarks}})
}
