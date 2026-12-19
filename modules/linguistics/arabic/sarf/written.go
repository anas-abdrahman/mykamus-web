package sarf

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// Reading a written verb and comparing it with one the rules wrote.

// madda is what آ stands for: a hamza with a fatha, then an alif.
var madda = string([]rune{arabic.HamzaOnAlif, arabic.Fatha, arabic.Alif})

// spelledLetters reads a written word as its letters, with آ as the two letters it stands for and a last letter with a
// shadda as the two it stands for (مَدَّ is م د د).
func spelledLetters(text string) []arabic.Letter {
	return splitFinalShadda(arabic.Split(strings.ReplaceAll(text, string(arabic.AlifMadda), madda)))
}

// readLetters reads a written verb as spelledLetters does, and a last alif after a ya as the alif maqsura it is
// written tall (أَحْيَا، يَحْيَا), so that Parse and ReadPast read a verb alike.
func readLetters(text string) []arabic.Letter {
	letters := spelledLetters(text)
	if last := len(letters) - 1; last >= 1 && letters[last].Character == arabic.Alif &&
		letters[last-1].Character == arabic.Ya {
		letters[last].Character = arabic.AlifMaqsura
	}
	return letters
}

// endsLikeAVerb says whether the last letter of a past ends as a verb does: with a fatha, or with a long alif. A past
// that ends otherwise is written like a noun.
func endsLikeAVerb(lastLetter arabic.Letter) bool {
	return lastLetter.HasMark(arabic.Fatha) || lastLetter.Character == arabic.Alif ||
		lastLetter.Character == arabic.AlifMaqsura
}

// matchesWritten says whether a word the rules made is the one written, as comparisonKey reads both, except that a
// vowel or sukun the dictionary left out is not held against it (أتْقَنَ for أَتْقَنَ، يقُوْلُ for يَقُولُ). Every mark
// written must be there, and a shadda must be written where the rules write one, so عَلِمَ never passes for عَلَّمَ.
// A bare verb still needs the vowels that name its bab: Parse reads them from what is written.
func matchesWritten(made, written string) bool {
	madeLetters, writtenLetters := arabic.Split(comparisonKey(made)), arabic.Split(comparisonKey(written))
	if len(madeLetters) != len(writtenLetters) {
		return false
	}
	for index, madeLetter := range madeLetters {
		writtenLetter := writtenLetters[index]
		if madeLetter.Character != writtenLetter.Character ||
			madeLetter.HasMark(arabic.Shadda) != writtenLetter.HasMark(arabic.Shadda) {
			return false
		}
		// A bare waw after a damma, or a bare ya after a kasra, is a long vowel; one the rules give a vowel is a
		// consonant: دُونَ is not دُوِنَ. Without the vowel before it, a bare one may be either (يناور).
		if index > 0 && index < len(madeLetters)-1 && writtenLetter.VowelMark() == 0 && madeLetter.VowelMark() != 0 {
			vowelBefore := writtenLetters[index-1].VowelMark()
			if (writtenLetter.Character == arabic.Waw && vowelBefore == arabic.Damma) ||
				(writtenLetter.Character == arabic.Ya && vowelBefore == arabic.Kasra) {
				return false
			}
		}
		for _, mark := range writtenLetter.Marks {
			if !madeLetter.HasMark(mark) {
				return false
			}
		}
	}
	return true
}

// lettersOf is a word without its marks, a hamza that drops written as a bare alif.
func lettersOf(word string) string {
	letters := []rune{}
	for _, character := range arabic.Normal(strings.TrimSpace(word)) {
		if !arabic.IsMark(character) {
			letters = append(letters, character)
		}
	}
	if len(letters) > 0 && isWaslAlif(letters[0]) {
		letters[0] = arabic.Alif
	}
	return string(letters)
}

// fathaBeforeAlif puts a fatha typed after an alif back on the letter before it, where it is read: لاَمَسَ is لَامَسَ.
// Lam and alif are drawn as one shape (لا), so the fatha is often typed after both. An alif never carries a vowel.
func fathaBeforeAlif(text string) string {
	characters := []rune(text)
	for index := 2; index < len(characters); index++ {
		if characters[index] != arabic.Fatha || characters[index-1] != arabic.Alif {
			continue
		}
		before := characters[index-2]
		characters = slices.Delete(characters, index, index+1)
		if !arabic.IsMark(before) {
			characters = slices.Insert(characters, index-1, arabic.Fatha)
		}
	}
	return string(characters)
}

// comparisonKey is how a written verb is compared with one the rules wrote: the same marks in the same order; the
// hamza of a word that starts with one that drops left out (اِسْتَمَعَ, إسْتَمَعَ and استمع start alike); the last
// vowel left out too, which dictionaries often omit.
func comparisonKey(word string) string {
	characters := []rune(arabic.Normal(strings.TrimSpace(word)))
	// Only the last vowel goes: a shadda says the last letter is doubled (اِسْتَحَمَّ), so it stays.
	for len(characters) > 0 && arabic.IsMark(characters[len(characters)-1]) &&
		characters[len(characters)-1] != arabic.Shadda {
		characters = characters[:len(characters)-1]
	}
	if len(characters) > 0 && isWaslAlif(characters[0]) {
		rest := characters[1:]
		for len(rest) > 0 && arabic.IsMark(rest[0]) {
			rest = rest[1:]
		}
		characters = append([]rune{arabic.Alif}, rest...)
	}
	// A long vowel may be written with a sukun on its letter (يَقُوْلُ، يَبْكِيْ) or without (يَقُولُ، يَبْكِي).
	for index := 2; index < len(characters); index++ {
		vowelBefore, letterBefore := characters[index-2], characters[index-1]
		isLongVowel := (letterBefore == arabic.Waw && vowelBefore == arabic.Damma) ||
			(letterBefore == arabic.Ya && vowelBefore == arabic.Kasra) ||
			(letterBefore == arabic.Alif && vowelBefore == arabic.Fatha)
		if characters[index] == arabic.Sukun && isLongVowel {
			characters = append(characters[:index:index], characters[index+1:]...)
			index--
		}
	}
	// A fatha before a long alif may be left out, as it says nothing more: اِجْتازَ is اِجْتَازَ, اِسْتَبى is اِسْتَبَى.
	for index := 1; index < len(characters); index++ {
		isLongAlif := characters[index] == arabic.Alif || characters[index] == arabic.AlifMaqsura
		if isLongAlif && characters[index-1] == arabic.Fatha {
			characters = append(characters[:index-1:index-1], characters[index:]...)
			index--
		}
	}
	// Where a hamza sits is spelling, not grammar: يَبْتَدِأُ is written for يَبْتَدِئُ. The vowels still have to match.
	for index, character := range characters {
		characters[index] = arabic.BareHamza(character)
	}
	return string(characters)
}

// isWaslAlif reports whether a word starts with the alif of a hamza that drops (hamzat al-wasl), however written.
func isWaslAlif(character rune) bool {
	return character == arabic.Alif || character == arabic.HamzaUnderAlif
}

// WritingKey is how two written pasts or presents are compared: equal keys are the same word, whatever optional marks
// were written (see comparisonKey).
func WritingKey(word string) string { return comparisonKey(word) }
