package dictionary

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// hasHamza says whether a text writes a hamza on any seat.
func hasHamza(text string) bool { return strings.ContainsFunc(text, arabic.WritesHamza) }

// arabicNeedle is a search as compared with entries, and whether it was typed with a hamza. A search typed with one
// keeps it; a search typed without finds the word with it or without (باس finds بأس too).
type arabicNeedle struct {
	text      string
	withHamza bool
}

func newArabicNeedle(query string) arabicNeedle {
	text := stripArticle(arabicText(query))
	needle := arabicNeedle{text: withoutMaqsura(text), withHamza: hasHamza(text)}
	if !needle.withHamza {
		needle.text = withoutHamza(needle.text)
	}
	return needle
}

// comparableForm is a word of an entry as the needle compares it.
func (needle arabicNeedle) comparableForm(word string) string {
	if needle.withHamza {
		return withoutMaqsura(word)
	}
	return withoutHamza(word)
}

// comparableLetter is one letter of an entry as the needle compares it.
func (needle arabicNeedle) comparableLetter(character rune) rune {
	if needle.withHamza {
		return foldMaqsura(character)
	}
	return foldHamza(character)
}

// arabicWordBreaks are the punctuation written between the words of a text.
const arabicWordBreaks = " " + string(arabic.Comma) + "," + string(arabic.Semicolon) + ";:!" + string(arabic.QuestionMark) +
	`?()[]-/.«»"`

// arabicWords are the words of a text, without the punctuation written between them.
func arabicWords(text string) []string {
	return strings.FieldsFunc(text, func(character rune) bool {
		return strings.ContainsRune(arabicWordBreaks, character)
	})
}

// arabicTier is how a word meets an Arabic search, lower first.
type arabicTier int

// The tiers of an Arabic search. A word met in the headword comes before one met only in the entry's other forms and
// synonyms (بَأْس written under شَوْكَة), and both before a word that only has the search inside it. The search lists an
// entry met only by its forms, or only inside a word, when no headword was met.
const (
	// wordItself is the word as searched.
	wordItself arabicTier = iota
	// afterArticle is the word after its article.
	afterArticle
	// withEndings is the word with endings of tasrif or pronouns added (سلامة، كتبت).
	withEndings
	// afterJoinedLetter is the word after a joined letter (وسلام).
	afterJoinedLetter
	// formsTier is the first tier of a word met only in the forms and synonyms: the tiers wordItself and afterArticle,
	// that many tiers later.
	formsTier
	// insideWord is a word that only has the search inside it.
	insideWord arabicTier = 8
)

// endings are what tasrif and the attached pronouns add at the end of a word, as a search compares them (ة written ه):
// the feminine and the plurals and dual (سلامة، معلمات، معلمون، معلمين، معلمان), the endings of the past (كتبت، كتبتم،
// كتبوا، كتبنا), the nisba (عربي) and the pronouns (كتابه، كتابها، كتابهم، كتابك، كتابي). A word that goes on with
// other letters (بأسره، بأسعار for بأس) is another word. A table for a reader of Arabic, so it stays written out.
var endings = []string{
	"ه", "ات", "ون", "ين", "ان", "ي", "يه", "يات", "يون", "يين", "ا", "ت", "تا", "تم", "تما", "تن", "وا", "نا", "ن",
	"ها", "هم", "هما", "هن", "ك", "كم", "كما", "كن", "ني",
}

// isEnding says whether letters are one ending, or two (معلماته: ات and ه).
func isEnding(letters string) bool {
	for _, first := range endings {
		rest, found := strings.CutPrefix(letters, first)
		if !found {
			continue
		}
		if rest == "" || slices.Contains(endings, rest) {
			return true
		}
	}
	return false
}

// extends says whether a word is the search with endings of tasrif or pronouns added. The ending is read as written,
// before alif maqsura is folded.
func (needle arabicNeedle) extends(word string) bool {
	letters, searched := []rune(word), []rune(needle.text)
	if len(letters) <= len(searched) || needle.comparableForm(string(letters[:len(searched)])) != needle.text {
		return false
	}
	return isEnding(string(letters[len(searched):]))
}

// wordTier ranks how one word meets the search: the word itself, after the article, with endings added, or after a
// joined letter.
func (needle arabicNeedle) wordTier(word string) (arabicTier, bool) {
	compared := needle.comparableForm(word)
	if compared == needle.text {
		return wordItself, true
	}
	afterArticleText, hasArticle := afterPrefix(word, articles)
	switch {
	case hasArticle && needle.comparableForm(afterArticleText) == needle.text:
		return afterArticle, true
	case needle.extends(word), hasArticle && needle.extends(afterArticleText):
		return withEndings, true
	}
	for _, letter := range joinedLetters {
		if rest, found := strings.CutPrefix(compared, letter); found && rest == needle.text {
			return afterJoinedLetter, true
		}
	}
	return 0, false
}

// textTier is the best tier of the words of a text, and whether the search is in it at all.
func (needle arabicNeedle) textTier(text string) (tier arabicTier, met, inside bool) {
	if !strings.Contains(needle.comparableForm(text), needle.text) {
		return 0, false, false
	}
	tier = insideWord
	for _, word := range arabicWords(text) {
		if wordTier, found := needle.wordTier(word); found && wordTier < tier {
			tier, met = wordTier, true
		}
	}
	return tier, met, true
}

// arabicMatch ranks an entry for an Arabic search: by its headword, else by a synonym or form that is the word searched
// (تَحِيَّة has سَلَام), else by a word with the search inside it. A synonym that only starts with the search (سَلَامَة
// under لِيَاقَة, for سلام) is not the word searched: it counts as inside.
func arabicMatch(entry *Entry, needle arabicNeedle) (arabicTier, bool) {
	headwordTier, headwordMet, inHeadword := needle.textTier(entry.searchHeadword)
	if headwordMet {
		return headwordTier, true
	}
	formsTierFound, formsMet, inForms := needle.textTier(entry.searchForms)
	if formsMet && formsTierFound <= afterArticle {
		return formsTier + formsTierFound, true
	}
	return insideWord, inHeadword || inForms
}
