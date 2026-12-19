// Package mizan weighs a word against its root: each root letter is written as ف، ع or ل and the rest is kept
// (كِتَاب is فِعَال، مَكْتَبَة is مَفْعَلَة). It also reads a noun of a pattern that is heard, not ruled, back to its root
// (كَرِيم is فَعِيل of ك ر م), so a dictionary noun can be named sifat musyabbahah, sighah mubalaghah, ism alat or masdar.
package mizan

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// minimumRootLetters is the fewest letters a root has.
const minimumRootLetters = 3

// withoutCaseEnding drops the vowel or tanwin of the last letter, which the case decides, keeping its shadda.
func withoutCaseEnding(letters []arabic.Letter) []arabic.Letter {
	if len(letters) == 0 {
		return letters
	}
	letters = slices.Clone(letters)
	last := &letters[len(letters)-1]
	last.Marks = slices.DeleteFunc(slices.Clone(last.Marks), func(mark rune) bool { return mark != arabic.Shadda })
	// A tanwin of the accusative is written on an alif after the word (كِتَابًا).
	if len(letters) > 1 && last.Character == arabic.Alif && len(last.Marks) == 0 &&
		letters[len(letters)-2].HasMark(arabic.Fathatan) {
		letters = letters[:len(letters)-1]
		previous := &letters[len(letters)-1]
		previous.Marks = slices.DeleteFunc(slices.Clone(previous.Marks), func(mark rune) bool { return mark != arabic.Shadda })
	}
	return letters
}

// patternLetters are the letters a pattern writes for the root letters, in order: fa', 'ain and lam, and the second lam
// of a four-letter root. A root longer than this is not weighed.
var patternLetters = []rune{arabic.Fa, arabic.Ain, arabic.Lam, arabic.Lam}

// Root reads a root written with spaces (ك ت ب، ق و/ي ل) into its letters. A letter written with marks is read
// without them; a field that is not one letter (و/ي) is a waw or ya that is not known which.
func Root(text string) []rune {
	letters := []rune{}
	for _, field := range strings.Fields(text) {
		fieldLetters := arabic.Split(field)
		if len(fieldLetters) != 1 {
			letters = append(letters, arabic.UnknownWeak)
			continue
		}
		letters = append(letters, arabic.BareHamza(fieldLetters[0].Character))
	}
	return letters
}

// isWeakRootLetter says whether a root letter may be a long vowel that the word does not write. Unlike sarf, which also
// counts an alif and an alif maqsura as weak, a root read from a table is written with waw, ya or و/ي only.
func isWeakRootLetter(character rune) bool {
	return character == arabic.UnknownWeak || character == arabic.Waw || character == arabic.Ya
}

// isWawOrYa says whether a written letter is a waw or a ya, which a root letter of unknown weakness may be.
func isWawOrYa(character rune) bool { return character == arabic.Waw || character == arabic.Ya }

// Weigh writes a word on the pattern of its root, or "" when the root letters are not found in it in order. A weak
// root letter that is not written is left out, as the books do (مَقَام is مَفَال، قَاضٍ is فَاعٍ). A word whose last two
// root letters are one letter with a shadda (مَدّ) is not weighed, nor is a root of more letters than a pattern has
// places for.
func Weigh(word string, root []rune) string {
	letters := splitWord(word)
	// The kasratan of a word whose last weak letter went (قَاضٍ) is kept: it shows where that letter was.
	if last := len(letters) - 1; last < 0 || !letters[last].HasMark(arabic.Kasratan) {
		letters = withoutCaseEnding(letters)
	}
	if len(letters) == 0 || len(root) < minimumRootLetters || len(root) > len(patternLetters) {
		return ""
	}
	rootIndex := 0
	for index := range letters {
		for rootIndex < len(root) {
			character := arabic.BareHamza(letters[index].Character)
			matches := character == root[rootIndex] ||
				(root[rootIndex] == arabic.UnknownWeak && isWawOrYa(character))
			if matches {
				if letters[index].HasMark(arabic.Shadda) && rootIndex+1 < len(root) && root[rootIndex+1] == root[rootIndex] {
					return ""
				}
				letters[index].Character = patternLetters[rootIndex]
				rootIndex++
				break
			}
			// A weak root letter may not be written; any other must be, in order.
			if !isWeakRootLetter(root[rootIndex]) || !isLongVowel(letters, index) {
				break
			}
			rootIndex++
		}
	}
	for rootIndex < len(root) && isWeakRootLetter(root[rootIndex]) {
		rootIndex++
	}
	if rootIndex < len(root) {
		return ""
	}
	return arabic.Normal(arabic.Join(letters))
}

// splitWord reads a word as its letters, ignoring the space around it.
func splitWord(word string) []arabic.Letter { return arabic.Split(strings.TrimSpace(word)) }

// isLongVowel says whether a letter is an alif, or a waw or ya standing for a long vowel, where a weak root letter went.
func isLongVowel(letters []arabic.Letter, index int) bool {
	letter := letters[index]
	onlySukun := len(letter.Marks) == 0 || (len(letter.Marks) == 1 && letter.HasMark(arabic.Sukun))
	return letter.Character == arabic.Alif || letter.Character == arabic.AlifMaqsura ||
		(isWawOrYa(letter.Character) && onlySukun)
}
