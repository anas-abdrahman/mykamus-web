package dictionary

import (
	"regexp"
	"strings"
)

// fieldLabel is the field a headword is named in, in square brackets: غُسْل [شريعة إسلامية], صَرَفَ الكَلِمَةَ [لغة]. It
// is not a word of the entry, so a search does not look in it: searching سلام does not find غُسْل by إسلامية.
var fieldLabel = regexp.MustCompile(`\[[^\]]*\]`)

// arabicSearchText is what an Arabic search looks in: the spelling and the headword with its forms, without field labels.
func arabicSearchText(spelling, arabic string) string {
	return NormalizeArabic(fieldLabel.ReplaceAllString(spelling, " ")) + " " +
		NormalizeArabic(fieldLabel.ReplaceAllString(arabic, " "))
}

// arabicWords are the words of a normalised Arabic text, without the punctuation written between them.
func arabicWords(text string) []string {
	return strings.FieldsFunc(text, func(character rune) bool {
		return strings.ContainsRune(" ،,؛;:!؟?()[]-/.«»\"", character)
	})
}

// articles are the article and the letters written before it (السلام، والسلام، بالسلام، للسلام), as normalised.
var articles = []string{"وال", "فال", "بال", "كال", "ال", "لل"}

// joinedLetters are the letters joined before a word: a conjunction or a preposition (وسلام، بسلام، لسلام).
var joinedLetters = []string{"و", "ف", "ب", "ك", "ل"}

// arabicTier ranks how a word of an entry meets the search, lower first: 0 the word itself, 1 the word after the
// article, 2 a word that starts with it, 3 the word after a joined letter. A word that only has it inside (إسلامية for
// سلام) does not meet it.
func arabicTier(word, needle string) (int, bool) {
	if word == needle {
		return 0, true
	}
	afterArticle := ""
	for _, article := range articles {
		if rest, found := strings.CutPrefix(word, article); found && rest != "" {
			afterArticle = rest
			break
		}
	}
	switch {
	case afterArticle == needle:
		return 1, true
	case strings.HasPrefix(word, needle), afterArticle != "" && strings.HasPrefix(afterArticle, needle):
		return 2, true
	}
	for _, letter := range joinedLetters {
		if rest, found := strings.CutPrefix(word, letter); found && rest == needle {
			return 3, true
		}
	}
	return 0, false
}

// arabicMatch is the best tier of the words of an entry. When no word meets the search, the entry is still found if it
// has it inside a word, at tier 4: the search keeps those only when nothing better was found.
func arabicMatch(haystack, needle string) (int, bool) {
	if !strings.Contains(haystack, needle) {
		return 0, false
	}
	best := insideWord
	for _, word := range arabicWords(haystack) {
		if tier, ok := arabicTier(word, needle); ok {
			best = min(best, tier)
		}
	}
	return best, true
}
