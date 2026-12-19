package arabic

import (
	"slices"
	"strings"
)

// Letter is one letter of a written word with the marks written on it.
type Letter struct {
	Character rune
	Marks     []rune
}

// Split reads a word as its letters, each with its marks, after writing the marks in the order Normal gives. Marks
// that come before any letter are dropped.
func Split(word string) []Letter {
	letters := []Letter{}
	for _, character := range Normal(word) {
		if IsMark(character) {
			if len(letters) > 0 {
				last := &letters[len(letters)-1]
				last.Marks = append(last.Marks, character)
			}
			continue
		}
		letters = append(letters, Letter{Character: character})
	}
	return letters
}

// Join writes letters back as a word, each letter followed by its marks.
func Join(letters []Letter) string {
	characters := []rune{}
	for _, letter := range letters {
		characters = append(characters, letter.Character)
		characters = append(characters, letter.Marks...)
	}
	return string(characters)
}

// HasMark reports whether the letter carries the mark.
func (letter Letter) HasMark(mark rune) bool { return slices.Contains(letter.Marks, mark) }

// VowelMark is the short vowel on the letter, or 0.
func (letter Letter) VowelMark() rune {
	for _, mark := range letter.Marks {
		if IsVowel(mark) {
			return mark
		}
	}
	return 0
}

// OwnMark is the vowel or sukun the letter carries, or 0.
func (letter Letter) OwnMark() rune {
	if vowel := letter.VowelMark(); vowel != 0 {
		return vowel
	}
	if letter.HasMark(Sukun) {
		return Sukun
	}
	return 0
}

// IsLongVowel reports whether the letter lengthens the vowel before it: an alif, or a waw or ya with no mark of its
// own.
func (letter Letter) IsLongVowel() bool {
	return len(letter.Marks) == 0 && (letter.Character == Alif || letter.Character == Waw || letter.Character == Ya)
}

// phraseCharacters are what a headword has when it is more than one word: a space, brackets or a comma.
const phraseCharacters = " ()" + string(Comma) + ","

// Hyphen is the character of FormSeparator that is not a space.
const Hyphen = "-"

// IsPhrase reports whether a headword is more than one word, or has what goes with the word in brackets or after a
// comma.
func IsPhrase(headword string) bool { return strings.ContainsAny(headword, phraseCharacters) }

// IsPhraseOrFormList is IsPhrase, and also true when the headword lists forms apart (a past and its present).
func IsPhraseOrFormList(headword string) bool {
	return IsPhrase(headword) || strings.Contains(headword, Hyphen)
}

// UnknownWeak stands for a root letter that is waw or ya when the dictionary does not show which (written و/ي in a
// root). It is zero, so the root of a verb the dictionary leaves unclear still has a place for it.
const UnknownWeak rune = 0

// RootAlternativeSeparator separates the letters a root letter may be when the dictionary does not show which.
const RootAlternativeSeparator = "/"

// UnknownWeakText is how a root writes the UnknownWeak letter: و/ي.
const UnknownWeakText = string(Waw) + RootAlternativeSeparator + string(Ya)

// Compose writes letters (runes), marks and pieces of words (strings) one after another.
func Compose(pieces ...any) string {
	var word strings.Builder
	for _, piece := range pieces {
		switch value := piece.(type) {
		case rune:
			word.WriteRune(value)
		case string:
			word.WriteString(value)
		}
	}
	return word.String()
}
