package dictionary

import (
	"regexp"
	"strings"
)

// meaningBreaks are what a text writes between meanings: a comma, or a semicolon between senses.
const meaningBreaks = ",;"

// bracketedNote is a note in brackets after a meaning: a field (Syar, Bhs) or what it applies to. It says something of
// the meaning, not the meaning, so it does not count.
var bracketedNote = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)

// withoutNotes is a text without its notes in brackets.
func withoutNotes(text string) string { return bracketedNote.ReplaceAllString(text, " ") }

// splitMeanings are the meanings of a text, split at commas and semicolons, without the empty places between them. A
// slash joins words of one meaning ("Pemandu Haji / Umrah").
func splitMeanings(text string) []string {
	return strings.FieldsFunc(text, func(character rune) bool { return strings.ContainsRune(meaningBreaks, character) })
}

// meaningsWithoutNotes are the meanings of a text, as they are weighed: notes in brackets are left out.
func meaningsWithoutNotes(text string) []string { return splitMeanings(withoutNotes(text)) }

// firstMeaning is the text up to its first comma or semicolon.
func firstMeaning(text string) string {
	if end := strings.IndexAny(text, meaningBreaks); end >= 0 {
		text = text[:end]
	}
	return strings.TrimSpace(text)
}

// isLatinLetterOrDigit says whether a character is a plain letter or digit.
func isLatinLetterOrDigit(character rune) bool {
	return character >= 'a' && character <= 'z' || character >= '0' && character <= '9'
}

// isMeaningWordCharacter says whether a character is one a word of a meaning is written with: a letter, a digit or a
// hyphen.
func isMeaningWordCharacter(character rune) bool {
	return isLatinLetterOrDigit(character) || character == '-'
}
