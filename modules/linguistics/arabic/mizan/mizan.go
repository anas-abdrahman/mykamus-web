// Package mizan weighs a word against its root: each root letter is written as ف، ع or ل and the rest is kept
// (كِتَاب is فِعَال، مَكْتَبَة is مَفْعَلَة). It also reads a noun of a pattern that is heard, not ruled, back to its root
// (كَرِيم is فَعِيل of ك ر م), so a dictionary noun can be named sifat musyabbahah, sighah mubalaghah, ism alat or masdar.
package mizan

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// letter is one written letter and its marks.
type letter struct {
	character rune
	marks     []rune
}

func (one letter) has(mark rune) bool { return slices.Contains(one.marks, mark) }

func split(word string) []letter {
	letters := []letter{}
	for _, character := range arabic.Normal(strings.TrimSpace(word)) {
		if arabic.IsMark(character) {
			if len(letters) > 0 {
				letters[len(letters)-1].marks = append(letters[len(letters)-1].marks, character)
			}
			continue
		}
		letters = append(letters, letter{character: character})
	}
	return letters
}

func join(letters []letter) string {
	characters := []rune{}
	for _, one := range letters {
		characters = append(characters, one.character)
		characters = append(characters, one.marks...)
	}
	return arabic.Normal(string(characters))
}

// withoutCaseEnding drops the vowel or tanwin of the last letter, which the case decides, keeping its shadda.
func withoutCaseEnding(letters []letter) []letter {
	if len(letters) == 0 {
		return letters
	}
	letters = slices.Clone(letters)
	last := &letters[len(letters)-1]
	last.marks = slices.DeleteFunc(slices.Clone(last.marks), func(mark rune) bool { return mark != arabic.Shadda })
	// A tanwin of the accusative is written on an alif after the word (كِتَابًا).
	if len(letters) > 1 && last.character == arabic.Alif && len(last.marks) == 0 &&
		letters[len(letters)-2].has(arabic.Fathatan) {
		letters = letters[:len(letters)-1]
		previous := &letters[len(letters)-1]
		previous.marks = slices.DeleteFunc(slices.Clone(previous.marks), func(mark rune) bool { return mark != arabic.Shadda })
	}
	return letters
}

// bare is a root letter as compared: a hamza on any seat is one hamza.
func bare(character rune) rune {
	if arabic.IsHamza(character) {
		return arabic.Hamza
	}
	return character
}

// slots are the letters a pattern writes for the root letters, in order.
var slots = []rune{arabic.Fa, arabic.Ain, arabic.Lam, arabic.Lam}

// unknownWeak is a root letter written و/ي: a waw or a ya, not known which.
const unknownWeak = '?'

// Root reads a root written with spaces (ك ت ب، ق و/ي ل) into its letters.
func Root(text string) []rune {
	letters := []rune{}
	for _, field := range strings.Fields(text) {
		runes := []rune(field)
		if len(runes) != 1 {
			letters = append(letters, unknownWeak)
			continue
		}
		letters = append(letters, bare(runes[0]))
	}
	return letters
}

func isWeakRootLetter(character rune) bool {
	return character == unknownWeak || character == arabic.Waw || character == arabic.Ya
}

// Weigh writes a word on the pattern of its root, or "" when the root letters are not found in it in order. A weak
// root letter that is not written is left out, as the books do (مَقَام is مَفَال، قَاضٍ is فَاعٍ). A word whose last two
// root letters are one letter with a shadda (مَدّ) is not weighed.
func Weigh(word string, root []rune) string {
	letters := split(word)
	// The kasratan of a word whose last weak letter went (قَاضٍ) is kept: it shows where that letter was.
	if last := len(letters) - 1; last < 0 || !letters[last].has(arabic.Kasratan) {
		letters = withoutCaseEnding(letters)
	}
	if len(letters) == 0 || len(root) < 3 {
		return ""
	}
	next := 0
	for index := range letters {
		for next < len(root) {
			character := bare(letters[index].character)
			matches := character == root[next] || (root[next] == unknownWeak && (character == arabic.Waw || character == arabic.Ya))
			if matches {
				if letters[index].has(arabic.Shadda) && next+1 < len(root) && root[next+1] == root[next] {
					return ""
				}
				letters[index].character = slots[next]
				next++
				break
			}
			// A weak root letter may not be written; any other must be, in order.
			if !isWeakRootLetter(root[next]) || !isLongVowel(letters, index) {
				break
			}
			next++
		}
	}
	for next < len(root) && isWeakRootLetter(root[next]) {
		next++
	}
	if next < len(root) {
		return ""
	}
	return join(letters)
}

// isLongVowel says whether a letter is an alif, or a waw or ya standing for a long vowel, where a weak root letter went.
func isLongVowel(letters []letter, index int) bool {
	character := letters[index].character
	onlySukun := len(letters[index].marks) == 0 ||
		(len(letters[index].marks) == 1 && letters[index].has(arabic.Sukun))
	return character == arabic.Alif || character == arabic.AlifMaqsura ||
		((character == arabic.Waw || character == arabic.Ya) && onlySukun)
}
