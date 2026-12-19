package dictionary

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"app/modules/linguistics/arabic"
)

// apostrophes are dropped when Malay and English are compared: they are typed in many shapes and say nothing of the
// word.
const apostrophes = "'`’‘´"

// IsArabic reports whether the text contains Arabic script.
func IsArabic(text string) bool { return strings.ContainsFunc(text, arabic.IsScript) }

// normalizeLatin folds Malay and English text for comparing: lower case, no apostrophes, single spaces.
func normalizeLatin(text string) string {
	folded := strings.Map(func(character rune) rune {
		if strings.ContainsRune(apostrophes, character) {
			return -1
		}
		return unicode.ToLower(character)
	}, text)

	return strings.Join(strings.Fields(folded), " ")
}

// foldCommon is what every comparison of Arabic writes alike: alif wasla is alif, and ta marbuta is heh, as people type
// it.
func foldCommon(character rune) rune {
	switch character {
	case arabic.AlifWasla:
		return arabic.Alif
	case arabic.TaMarbuta:
		return arabic.Heh
	}
	return character
}

// foldHamza writes a hamza on its seat as the letter people type for it, and alif maqsura as ya.
func foldHamza(character rune) rune {
	switch character {
	case arabic.HamzaOnAlif, arabic.HamzaUnderAlif, arabic.AlifMadda:
		return arabic.Alif
	case arabic.HamzaOnWaw:
		return arabic.Waw
	case arabic.HamzaOnYa, arabic.AlifMaqsura:
		return arabic.Ya
	}
	return character
}

// foldMaqsura writes alif maqsura as ya, as people type it.
func foldMaqsura(character rune) rune {
	if character == arabic.AlifMaqsura {
		return arabic.Ya
	}
	return character
}

// foldArabic drops what says nothing of the word (marks, tatweel, the signs of the Quran), writes each other character
// as fold says and leaves single spaces. Every comparison of Arabic text goes through it.
func foldArabic(text string, fold func(rune) rune) string {
	folded := strings.Map(func(character rune) rune {
		if arabic.IsIgnorable(character) {
			return -1
		}
		return fold(character)
	}, text)
	return strings.Join(strings.Fields(folded), " ")
}

// NormalizeArabic removes harakat and tatweel and folds the letter forms people type interchangeably.
func NormalizeArabic(text string) string {
	return foldArabic(text, func(character rune) rune { return foldCommon(foldHamza(character)) })
}

// fieldLabel is the field a headword is named in, in square brackets: غُسْل [شريعة إسلامية], صَرَفَ الكَلِمَةَ [لغة]. It
// is not a word of the entry, so a search does not look in it: searching سلام does not find غُسْل by إسلامية.
var fieldLabel = regexp.MustCompile(`\[[^\]]*\]`)

// arabicText is Arabic as a search compares it: without marks, tatweel or field labels, the hamza kept on its seat
// (بأس is not باس), ta marbuta folded as people type it. Alif maqsura is kept, as an ending it is not the ya of the
// nisba (سُلَامَى is not سلام with ي); the needle folds it when it compares.
func arabicText(text string) string {
	return foldArabic(fieldLabel.ReplaceAllString(text, " "), foldCommon)
}

// foldedLetter is one letter as arabicText writes it, or -1 when arabicText leaves nothing of it: compared letter by
// letter, so no text is made for each.
func foldedLetter(character rune) rune {
	if arabic.IsIgnorable(character) || unicode.IsSpace(character) {
		return -1
	}
	return foldCommon(character)
}

// withoutHamza folds the hamza letters onto the letters people type for them, and alif maqsura onto ya.
func withoutHamza(text string) string { return strings.Map(foldHamza, text) }

// withoutMaqsura folds alif maqsura onto ya, as people type it.
func withoutMaqsura(text string) string { return strings.Map(foldMaqsura, text) }

// spell writes letters as a text, so a table of Arabic letters is made of the constants of package arabic.
func spell(characters ...rune) string { return string(characters) }

// definiteArticle is the article, as it is written on a plain alif.
var definiteArticle = spell(arabic.Alif, arabic.Lam)

// articles are the article and the letters written before it (السلام، والسلام، بالسلام، للسلام), on a plain alif: إلباس
// is not the article and باس. A word met in an entry may carry any of them; a search is typed with the article alone.
var articles = []string{
	spell(arabic.Waw, arabic.Alif, arabic.Lam), spell(arabic.Fa, arabic.Alif, arabic.Lam),
	spell(arabic.Ba, arabic.Alif, arabic.Lam), spell(arabic.Kaf, arabic.Alif, arabic.Lam),
	definiteArticle, spell(arabic.Lam, arabic.Lam),
}

// joinedLetters are the letters joined before a word: a conjunction or a preposition (وسلام، بسلام، لسلام).
var joinedLetters = []string{
	spell(arabic.Waw), spell(arabic.Fa), spell(arabic.Ba), spell(arabic.Kaf), spell(arabic.Lam),
}

// prefixesOfWord are every letter or article a word may be written with before the word itself.
var prefixesOfWord = append(slices.Clone(articles), joinedLetters...)

// afterPrefix is the text after the first of the prefixes it starts with that leaves something, and whether there was
// one.
func afterPrefix(text string, prefixes []string) (string, bool) {
	for _, prefix := range prefixes {
		if rest, found := strings.CutPrefix(text, prefix); found && rest != "" {
			return rest, true
		}
	}
	return "", false
}

// justDefiniteArticle is the only prefix stripArticle takes off.
var justDefiniteArticle = []string{definiteArticle}

// stripArticle drops a leading article, unless nothing would be left. It takes off the article alone, where articles
// also lists the letters joined before it: it is used on a headword or on a search typed with its article, which
// carry no joined letter.
func stripArticle(text string) string {
	if rest, found := afterPrefix(text, justDefiniteArticle); found {
		return rest
	}
	return text
}
