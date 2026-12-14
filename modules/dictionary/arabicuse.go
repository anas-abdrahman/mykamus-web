package dictionary

import (
	"math"
	"slices"
	"strings"
	"unicode"

	"app/modules/linguistics/arabic"
)

// How much a word is used is counted by its letters and its marks: without marks, حول is both حَوْل (a year) and
// حَوَّلَ (to turn), and خلق is خَلَق (worn), خَلْق (creation) and خُلُق (character). A spelling without marks cannot
// tell which word it is, so it is not counted (بال in راحة البال is بَال, the mind, not بالٍ, worn); a spelling that
// is another word counts a quarter.

// spelling is a word as its marks are compared: its letters, the vowel on each (fatha, damma, kasra, sukun or none)
// and whether each is doubled.
type spelling struct {
	letters []rune
	vowels  []rune
	doubled []bool
}

// spellingOf reads a word's letters and marks.
func spellingOf(word string) spelling {
	var written spelling
	for _, character := range arabic.Normal(word) {
		last := len(written.letters) - 1
		switch {
		case arabic.IsVowel(character), character == arabic.Sukun:
			if last >= 0 {
				written.vowels[last] = character
			}
		case character == arabic.Shadda:
			if last >= 0 {
				written.doubled[last] = true
			}
		case isWrittenMark(character), !unicode.Is(unicode.Arabic, character):
		default:
			written.letters = append(written.letters, character)
			written.vowels = append(written.vowels, 0)
			written.doubled = append(written.doubled, false)
		}
	}
	return written
}

// isWrittenMark says whether a character is written on a letter rather than being one: a mark, the small alif, the
// tatweel. Unicode counts the marks as no script of their own, so a word is not split at them.
func isWrittenMark(character rune) bool {
	return arabic.IsMark(character) || character >= 0x0653 && character <= 0x065F || character == 0x0670 ||
		character == 0x0640
}

// marked says whether a word is written with any vowel or shadda.
func (written spelling) marked() bool {
	return slices.ContainsFunc(written.vowels, func(vowel rune) bool { return vowel != 0 }) ||
		slices.Contains(written.doubled, true)
}

// withoutArticle is the word after its article, if it has one and more than one letter after it.
func (written spelling) withoutArticle() spelling {
	if len(written.letters) > 3 && written.letters[0] == arabic.Alif && written.letters[1] == arabic.Lam {
		return spelling{written.letters[2:], written.vowels[2:], written.doubled[2:]}
	}
	return written
}

// text is the spelling written out, to tell two spellings apart.
func (written spelling) text() string {
	var text strings.Builder
	for index, letter := range written.letters {
		text.WriteRune(letter)
		if written.doubled[index] {
			text.WriteRune(arabic.Shadda)
		}
		if written.vowels[index] != 0 {
			text.WriteRune(written.vowels[index])
		}
	}
	return text.String()
}

// agrees says whether two spellings of the same letters can be the same word: no vowel written on both disagrees, and
// when both are marked, the same letters are doubled. The vowel on the last letter is the case and is not compared. A
// letter without a vowel agrees with any (قَدِيم and قَدِيْم). Spellings whose letters cannot be lined up agree.
func (written spelling) agrees(other spelling) bool {
	if len(written.letters) != len(other.letters) {
		return true
	}
	bothMarked := written.marked() && other.marked()
	for index := range written.letters {
		if bothMarked && written.doubled[index] != other.doubled[index] {
			return false
		}
		if index == len(written.letters)-1 {
			continue
		}
		mine, theirs := written.vowels[index], other.vowels[index]
		if mine != 0 && theirs != 0 && mine != theirs {
			return false
		}
	}
	return true
}

// otherReadingWeight is how much a spelling of the same letters that is another word counts: a word and the words
// written like it are often of one family (كَتَبَ and كُتُب), so they say a little of its use.
const otherReadingWeight = 0.25

// usedSpelling is one spelling of a word and how many entries write it so.
type usedSpelling struct {
	spelling spelling
	entries  int
}

// countArabicUse counts, for each Arabic word, the entries whose headword or forms write it, by spelling.
func countArabicUse(entries []Entry) map[string][]usedSpelling {
	use := map[string][]usedSpelling{}
	for index := range entries {
		seen := map[string]bool{}
		for _, word := range strings.FieldsFunc(entries[index].Arabic+" "+entries[index].Form,
			func(character rune) bool { return !unicode.Is(unicode.Arabic, character) && !isWrittenMark(character) }) {
			plain := NormalizeArabic(word)
			if plain == "" {
				continue
			}
			written := spellingOf(word)
			for _, one := range []struct {
				key     string
				written spelling
			}{{plain, written}, {stripArticle(plain), written.withoutArticle()}} {
				if seen[one.key+" "+one.written.text()] {
					continue
				}
				seen[one.key+" "+one.written.text()] = true
				spellings := use[one.key]
				if found := slices.IndexFunc(spellings, func(used usedSpelling) bool {
					return used.spelling.text() == one.written.text()
				}); found >= 0 {
					spellings[found].entries++
					continue
				}
				use[one.key] = append(spellings, usedSpelling{one.written, 1})
			}
		}
	}
	return use
}

// commonness is how much a word is used in the dictionary itself: the entries whose Arabic writes it (in a phrase, a
// related form, a plural) and the phrases built on it. Of two words that mean what was searched (صَغِير and دَقِيق for
// "kecil"), the one more used is the more likely answer: صَغِير is written in 69 entries, دَقِيق in 32.
func (d *Dictionary) commonness(entry *Entry) int {
	main := d.MainOf(entry)
	spellings := d.arabicUse[usedKey(main.Arabic)]
	usedAs := func(written spelling) int {
		used := 0.0
		for _, one := range spellings {
			switch {
			case !one.spelling.marked():
			case written.agrees(one.spelling):
				used += float64(one.entries)
			default:
				used += otherReadingWeight * float64(one.entries)
			}
		}
		return int(math.Round(used))
	}
	written := headwordSpelling(main.Arabic)
	used := usedAs(written)
	// A headword written without marks is taken as its most used reading.
	if !written.marked() {
		used = 0
		for _, one := range spellings {
			used = max(used, usedAs(one.spelling))
		}
	}
	return used + len(d.phrasesOfWord(main))
}

// usedKey is the word of a headword as its use is counted: its first word, without marks or the article.
func usedKey(headword string) string {
	words := strings.Fields(NormalizeArabic(wordOf(headword)))
	if len(words) == 0 {
		return ""
	}
	return stripArticle(words[0])
}

// headwordSpelling is the first word of a headword as its use is counted, with its marks, without the article.
func headwordSpelling(headword string) spelling {
	words := strings.Fields(wordOf(headword))
	if len(words) == 0 {
		return spelling{}
	}
	return spellingOf(words[0]).withoutArticle()
}
