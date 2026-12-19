package dictionary

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// A search typed with its marks (بَأْس) says which word it is: a word whose marks disagree (بِأَسْرِهِ) is not it, though
// its letters start alike. A word written without marks, or a search typed without them, agrees with any.

// markedLetter is a letter and the vowel written on it, if any: fatha, damma, kasra or sukun. folded is the letter as
// arabicText writes it, made once so that letters are compared without making a text of each.
type markedLetter struct {
	letter, vowel, folded rune
}

// markedLetters are the letters of a word with their vowels, as a search compares them. The marks it passes over are
// the vowels' own kind, shadda, tanwin, tatweel and the dagger alif; the rarer marks after sukun (maddah, hamza above)
// stay as letters, which is not what ignores them in arabic.IsIgnorable but what a search always did.
func markedLetters(word string) []markedLetter {
	letters := []markedLetter{}
	for _, character := range word {
		switch {
		case arabic.IsVowel(character), character == arabic.Sukun:
			if len(letters) > 0 {
				letters[len(letters)-1].vowel = character
			}
		case arabic.IsMark(character), character == arabic.Tatweel, character == arabic.DaggerAlif:
		default:
			letters = append(letters, markedLetter{letter: character, folded: foldedLetter(character)})
		}
	}
	return letters
}

// hasVowels says whether a search was typed with marks.
func hasVowels(letters []markedLetter) bool {
	return slices.ContainsFunc(letters, func(letter markedLetter) bool { return letter.vowel != 0 })
}

// articleLetterCount is how many letters the article is written with.
const articleLetterCount = 2

// withoutArticleLetters is the letters of a search without the article it starts with, if it does.
func withoutArticleLetters(searched []markedLetter) []markedLetter {
	if len(searched) >= articleLetterCount && searched[0].letter == arabic.Alif && searched[1].letter == arabic.Lam {
		return searched[articleLetterCount:]
	}
	return searched
}

// marksFit says whether a word, from its start or after the article or a joined letter, can be the word searched: its
// letters are the search's and no vowel written on both disagrees. The vowel of the search's last letter is its case
// and is not compared. A longer word written without marks (بأسهم) cannot be told from another word that starts with
// the same letters (ب and أسهم), so it does not fit.
func (needle arabicNeedle) marksFit(searched []markedLetter, word string) bool {
	letters := markedLetters(word)
	unmarked := !hasVowels(letters)
	searched = withoutArticleLetters(searched)
	startIndexes := []int{0}
	plain := arabicText(word)
	for _, prefix := range prefixesOfWord {
		if strings.HasPrefix(plain, prefix) {
			startIndexes = append(startIndexes, len([]rune(prefix)))
		}
	}
	for _, start := range startIndexes {
		if start+len(searched) > len(letters) || unmarked && start+len(searched) < len(letters) {
			continue
		}
		if needle.lettersFit(searched, letters[start:]) {
			return true
		}
	}
	return false
}

// lettersFit says whether the letters of a word, from where the search starts, are the search's, with no vowel
// written on both that disagrees.
func (needle arabicNeedle) lettersFit(searched, wordLetters []markedLetter) bool {
	for index, searchedLetter := range searched {
		wordLetter := wordLetters[index]
		if needle.comparableLetter(wordLetter.folded) != needle.comparableLetter(searchedLetter.folded) {
			return false
		}
		isLast := index == len(searched)-1
		if !isLast && searchedLetter.vowel != 0 && wordLetter.vowel != 0 && searchedLetter.vowel != wordLetter.vowel {
			return false
		}
	}
	return true
}

// marksAgree says whether an entry has a word, in its headword or its other forms, that the marks of the search fit.
func (needle arabicNeedle) marksAgree(searched []markedLetter, entry *Entry) bool {
	for _, word := range arabicWords(fieldLabel.ReplaceAllString(entry.Arabic+" "+entry.Form, " ")) {
		if needle.marksFit(searched, word) {
			return true
		}
	}
	return false
}
