package sarf

import (
	"unicode/utf8"

	"app/modules/linguistics/arabic"
)

// personEnding is what follows the last root letter for one person: the vowel on that letter, then the rest.
type personEnding struct {
	vowel rune
	rest  string
}

// endingOf reads an ending written as a teacher reads it: the vowel (or sukun) on the last root letter, then what
// follows it. The tables below are written so, in Arabic, and not with the names of the letters.
func endingOf(text string) personEnding {
	vowel, size := utf8.DecodeRuneInString(text)
	return personEnding{vowel, text[size:]}
}

// pastEndings are the endings of the past, for the fourteen persons.
var pastEndings = map[PersonKey]personEnding{
	ThirdMasculineSingular:  endingOf("َ"),
	ThirdMasculineDual:      endingOf("َا"),
	ThirdMasculinePlural:    endingOf("ُوا"),
	ThirdFeminineSingular:   endingOf("َتْ"),
	ThirdFeminineDual:       endingOf("َتَا"),
	ThirdFemininePlural:     endingOf("ْنَ"),
	SecondMasculineSingular: endingOf("ْتَ"),
	SecondMasculineDual:     endingOf("ْتُمَا"),
	SecondMasculinePlural:   endingOf("ْتُمْ"),
	SecondFeminineSingular:  endingOf("ْتِ"),
	SecondFeminineDual:      endingOf("ْتُمَا"),
	SecondFemininePlural:    endingOf("ْتُنَّ"),
	FirstSingular:           endingOf("ْتُ"),
	FirstPlural:             endingOf("ْنَا"),
}

// presentPersonEnding also says which letter the present starts with for that person.
type presentPersonEnding struct {
	prefixLetter rune
	personEnding
}

// presentEndingOf reads the letter a present starts with and its ending (see endingOf).
func presentEndingOf(prefixLetter, ending string) presentPersonEnding {
	letter, _ := utf8.DecodeRuneInString(prefixLetter)
	return presentPersonEnding{letter, endingOf(ending)}
}

// presentEndings are, for the fourteen persons, the letter the present starts with and its ending.
var presentEndings = map[PersonKey]presentPersonEnding{
	ThirdMasculineSingular:  presentEndingOf("ي", "ُ"),
	ThirdMasculineDual:      presentEndingOf("ي", "َانِ"),
	ThirdMasculinePlural:    presentEndingOf("ي", "ُونَ"),
	ThirdFeminineSingular:   presentEndingOf("ت", "ُ"),
	ThirdFeminineDual:       presentEndingOf("ت", "َانِ"),
	ThirdFemininePlural:     presentEndingOf("ي", "ْنَ"),
	SecondMasculineSingular: presentEndingOf("ت", "ُ"),
	SecondMasculineDual:     presentEndingOf("ت", "َانِ"),
	SecondMasculinePlural:   presentEndingOf("ت", "ُونَ"),
	SecondFeminineSingular:  presentEndingOf("ت", "ِينَ"),
	SecondFeminineDual:      presentEndingOf("ت", "َانِ"),
	SecondFemininePlural:    presentEndingOf("ت", "ْنَ"),
	FirstSingular:           presentEndingOf("ء", "ُ"),
	FirstPlural:             presentEndingOf("ن", "ُ"),
}

// imperativeEndings are the endings of the imperative, for the six second persons.
var imperativeEndings = map[PersonKey]personEnding{
	SecondMasculineSingular: endingOf("ْ"),
	SecondMasculineDual:     endingOf("َا"),
	SecondMasculinePlural:   endingOf("ُوا"),
	SecondFeminineSingular:  endingOf("ِي"),
	SecondFeminineDual:      endingOf("َا"),
	SecondFemininePlural:    endingOf("ْنَ"),
}

// attachEnding writes the last root letter with a person's ending. When the letter is the one the ending starts with
// and would carry a sukun (سَكَنَ + ـْنَا), the two are written once with a shadda: سَكَنَّا.
func attachEnding(written string, lastRootLetter rune, ending personEnding) string {
	rest := []rune(ending.rest)
	if ending.vowel == arabic.Sukun && len(rest) > 0 && rest[0] == lastRootLetter {
		return arabic.Compose(written, lastRootLetter, arabic.Shadda, string(rest[1:]))
	}
	return arabic.Compose(written, lastRootLetter, ending.vowel, ending.rest)
}
