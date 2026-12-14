package dictionary

import (
	"regexp"
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// fieldLabel is the field a headword is named in, in square brackets: غُسْل [شريعة إسلامية], صَرَفَ الكَلِمَةَ [لغة]. It
// is not a word of the entry, so a search does not look in it: searching سلام does not find غُسْل by إسلامية.
var fieldLabel = regexp.MustCompile(`\[[^\]]*\]`)

// arabicText is Arabic as a search compares it: without marks, tatweel or field labels, the hamza kept on its seat
// (بأس is not باس), ta marbuta folded as people type it. Alif maqsura is kept, as an ending it is not the ya of the
// nisba (سُلَامَى is not سلام with ي); it is folded when compared (as).
func arabicText(text string) string {
	folded := strings.Map(func(character rune) rune {
		switch {
		case character >= 0x064B && character <= 0x065F, character == 0x0670, character == 0x0640,
			character >= 0x06D6 && character <= 0x06ED:
			return -1
		case character == 'ٱ':
			return 'ا'
		case character == 'ة':
			return 'ه'
		}
		return character
	}, fieldLabel.ReplaceAllString(text, " "))
	return strings.Join(strings.Fields(folded), " ")
}

// hamzaLetters are the letters that write a hamza. A search typed with one keeps it; a search typed without finds the
// word with it or without (باس finds بأس too).
const hamzaLetters = "أإآؤئء"

// withoutHamza folds the hamza letters onto the letters people type for them, and alif maqsura onto ya.
func withoutHamza(text string) string {
	return strings.NewReplacer("أ", "ا", "إ", "ا", "آ", "ا", "ؤ", "و", "ئ", "ي", "ى", "ي").Replace(text)
}

// withoutMaqsura folds alif maqsura onto ya, as people type it.
func withoutMaqsura(text string) string { return strings.ReplaceAll(text, "ى", "ي") }

// arabicNeedle is a search as compared with entries, and whether it was typed with a hamza.
type arabicNeedle struct {
	text      string
	withHamza bool
}

func newArabicNeedle(query string) arabicNeedle {
	text := arabicText(query)
	if rest, found := strings.CutPrefix(text, "ال"); found && rest != "" {
		text = rest
	}
	needle := arabicNeedle{text: withoutMaqsura(text), withHamza: strings.ContainsAny(text, hamzaLetters)}
	if !needle.withHamza {
		needle.text = withoutHamza(needle.text)
	}
	return needle
}

// as is a word of an entry as the needle compares it.
func (needle arabicNeedle) as(word string) string {
	if needle.withHamza {
		return withoutMaqsura(word)
	}
	return withoutHamza(word)
}

// arabicWords are the words of a text, without the punctuation written between them.
func arabicWords(text string) []string {
	return strings.FieldsFunc(text, func(character rune) bool {
		return strings.ContainsRune(" ،,؛;:!؟?()[]-/.«»\"", character)
	})
}

// articles are the article and the letters written before it (السلام، والسلام، بالسلام، للسلام), on a plain alif: إلباس
// is not the article and باس.
var articles = []string{"وال", "فال", "بال", "كال", "ال", "لل"}

// joinedLetters are the letters joined before a word: a conjunction or a preposition (وسلام، بسلام، لسلام).
var joinedLetters = []string{"و", "ف", "ب", "ك", "ل"}

// The tiers of an Arabic search, lower first. A word met in the headword comes before one met only in the entry's other
// forms and synonyms (بَأْس written under شَوْكَة), and both before a word that only has the search inside it. The
// search lists an entry met only by its forms, or only inside a word, when no headword was met.
const (
	formsTier  = 4
	insideWord = 8
)

// endings are what tasrif and the attached pronouns add at the end of a word, as a search compares them (ة written ه):
// the feminine and the plurals and dual (سلامة، معلمات، معلمون، معلمين، معلمان), the endings of the past (كتبت، كتبتم،
// كتبوا، كتبنا), the nisba (عربي) and the pronouns (كتابه، كتابها، كتابهم، كتابك، كتابي). A word that goes on with
// other letters (بأسره، بأسعار for بأس) is another word.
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
	if len(letters) <= len(searched) || needle.as(string(letters[:len(searched)])) != needle.text {
		return false
	}
	return isEnding(string(letters[len(searched):]))
}

// wordTier ranks how one word meets the search: 0 the word itself, 1 after the article, 2 the word with endings added
// (سلامة، كتبت), 3 after a joined letter.
func (needle arabicNeedle) wordTier(word string) (int, bool) {
	compared := needle.as(word)
	if compared == needle.text {
		return 0, true
	}
	afterArticle, afterArticleWritten := "", ""
	for _, article := range articles {
		if rest, found := strings.CutPrefix(word, article); found && rest != "" {
			afterArticle, afterArticleWritten = needle.as(rest), rest
			break
		}
	}
	switch {
	case afterArticle == needle.text:
		return 1, true
	case needle.extends(word), afterArticleWritten != "" && needle.extends(afterArticleWritten):
		return 2, true
	}
	for _, letter := range joinedLetters {
		if rest, found := strings.CutPrefix(compared, letter); found && rest == needle.text {
			return 3, true
		}
	}
	return 0, false
}

// textTier is the best tier of the words of a text, and whether the search is in it at all.
func (needle arabicNeedle) textTier(text string) (tier int, met, inside bool) {
	if !strings.Contains(needle.as(text), needle.text) {
		return 0, false, false
	}
	tier = insideWord
	for _, word := range arabicWords(text) {
		if wordTier, ok := needle.wordTier(word); ok && wordTier < tier {
			tier, met = wordTier, true
		}
	}
	return tier, met, true
}

// arabicMatch ranks an entry for an Arabic search: by its headword, else by a synonym or form that is the word searched
// (تَحِيَّة has سَلَام), else by a word with the search inside it. A synonym that only starts with the search (سَلَامَة
// under لِيَاقَة, for سلام) is not the word searched: it counts as inside.
func arabicMatch(entry *Entry, needle arabicNeedle) (int, bool) {
	headwordTier, headwordMet, inHeadword := needle.textTier(entry.searchHeadword)
	if headwordMet {
		return headwordTier, true
	}
	formsTierFound, formsMet, inForms := needle.textTier(entry.searchForms)
	if formsMet && formsTierFound <= 1 {
		return formsTier + formsTierFound, true
	}
	return insideWord, inHeadword || inForms
}

// A search typed with its marks (بَأْس) says which word it is: a word whose marks disagree (بِأَسْرِهِ) is not it, though
// its letters start alike. A word written without marks, or a search typed without them, agrees with any.

// markedLetter is a letter and the vowel written on it, if any: fatha, damma, kasra or sukun.
type markedLetter struct {
	letter, vowel rune
}

// markedLetters are the letters of a word with their vowels, as a search compares them.
func markedLetters(word string) []markedLetter {
	letters := []markedLetter{}
	for _, character := range word {
		switch {
		case character == arabic.Fatha, character == arabic.Damma, character == arabic.Kasra, character == arabic.Sukun:
			if len(letters) > 0 {
				letters[len(letters)-1].vowel = character
			}
		case arabic.IsMark(character), character == 0x0640, character == 0x0670:
		default:
			letters = append(letters, markedLetter{letter: character})
		}
	}
	return letters
}

// hasVowels says whether a search was typed with marks.
func hasVowels(letters []markedLetter) bool {
	return slices.ContainsFunc(letters, func(one markedLetter) bool { return one.vowel != 0 })
}

// marksFit says whether a word, from its start or after the article or a joined letter, can be the word searched: its
// letters are the search's and no vowel written on both disagrees. The vowel of the search's last letter is its case
// and is not compared. A longer word written without marks (بأسهم) cannot be told from another word that starts with
// the same letters (ب and أسهم), so it does not fit.
func (needle arabicNeedle) marksFit(searched []markedLetter, word string) bool {
	letters := markedLetters(word)
	unmarked := !hasVowels(letters)
	if len(searched) > 0 && searched[0].letter == arabic.Alif && len(searched) > 1 && searched[1].letter == arabic.Lam {
		searched = searched[2:]
	}
	starts := []int{0}
	plain := arabicText(word)
	for _, prefix := range append(slices.Clone(articles), joinedLetters...) {
		if strings.HasPrefix(plain, prefix) {
			starts = append(starts, len([]rune(prefix)))
		}
	}
	for _, start := range starts {
		if start+len(searched) > len(letters) || unmarked && start+len(searched) < len(letters) {
			continue
		}
		fits := true
		for index, one := range searched {
			theirs := letters[start+index]
			if needle.as(arabicText(string(theirs.letter))) != needle.as(arabicText(string(one.letter))) {
				fits = false
				break
			}
			last := index == len(searched)-1
			if !last && one.vowel != 0 && theirs.vowel != 0 && one.vowel != theirs.vowel {
				fits = false
				break
			}
		}
		if fits {
			return true
		}
	}
	return false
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
