package phrases

import (
	"strings"
	"unicode"
)

// Several entries may be spelt alike and mean different things: صَرْف is "pemecatan", "morfologi" and "peredaran zaman",
// each an entry of its own. A phrase is built on one of them only, so the spelling alone cannot say which: the meanings
// do. A phrase links to the entries whose meaning shares a word with its own (عِلْمُ الصَّرْف, "morfologi", is the
// صَرْف of morphology). When no meaning is shared the phrase is in a sense the dictionary does not give (صَرْف أَجْنَبِيّ,
// "penukaran valuta asing"), and it is not shown under any of them.

// The grounds a link stands on.
const (
	// ByMeaning: the word's meaning shares a word with the phrase's.
	ByMeaning = "meaning"
	// OnlyEntry: the only entry spelt so, its meaning not shared with the phrase's.
	OnlyEntry = "only"
	// BySpelling: one of several entries spelt so, and the meanings did not tell which. Kept for a person to choose;
	// not shown.
	BySpelling = "spelling"
)

// A word of meanings in more entries than this share of them, and than fewestCommonMeaning, says nothing of a sense:
// "orang", "sesuatu", "keadaan".
const (
	mostCommonMeaning   = 0.01
	fewestCommonMeaning = 100
)

// notMeaningWords are words of a meaning that say nothing of it.
var notMeaningWords = setOf(
	// Malay
	"dan", "atau", "yang", "di", "ke", "dari", "daripada", "untuk", "utk", "dlm", "dalam", "dengan", "dgn", "akan",
	"kepada", "pada", "ini", "itu", "oleh", "sbg", "sebagai", "tentang", "tidak", "tdk", "ada", "yg", "kpd", "spt",
	"seperti", "sesuatu", "seseorang", "sso", "sst", "lain", "lebih", "sangat", "amat", "juga", "suatu", "satu", "para",
	"bagi", "secara", "jadi", "menjadi", "buat", "membuat",
	// English
	"to", "the", "of", "a", "an", "and", "or", "in", "on", "for", "with", "by", "from", "as", "at", "be", "is", "one",
	"something", "someone", "sth", "sb", "into", "out", "up", "not", "his", "her", "its", "their", "very", "make",
)

func setOf(words ...string) map[string]bool {
	set := make(map[string]bool, len(words))
	for _, word := range words {
		set[word] = true
	}
	return set
}

// meaningWords are the words of a meaning, each with the stems it may come from, so "penukaran" meets "tukar" and
// "clauses" meets "clause".
func meaningWords(meaning string) map[string]bool {
	stems := map[string]bool{}
	for _, word := range strings.FieldsFunc(strings.ToLower(meaning), func(character rune) bool {
		return !unicode.IsLetter(character)
	}) {
		if len([]rune(word)) < 3 || notMeaningWords[word] {
			continue
		}
		for _, stem := range stemsOf(word) {
			stems[stem] = true
		}
	}
	return stems
}

// malayPrefixes are taken off a Malay word, with the first letter a nasal prefix swallowed (penukaran from tukar,
// pemecatan from pecat, pengiraan from kira, penyusunan from susun).
var malayPrefixes = []struct {
	prefix   string
	swallows []string
}{
	{"memper", nil}, {"diper", nil},
	{"meny", []string{"s"}}, {"peny", []string{"s"}},
	{"meng", []string{"k", ""}}, {"peng", []string{"k", ""}},
	{"mem", []string{"p", ""}}, {"pem", []string{"p", ""}},
	{"men", []string{"t", ""}}, {"pen", []string{"t", ""}},
	{"per", nil}, {"ber", nil}, {"ter", nil}, {"me", nil}, {"pe", nil}, {"di", nil}, {"ke", nil}, {"se", nil},
}

// suffixes are taken off a Malay or an English word.
var suffixes = []string{"kan", "an", "nya", "i", "s"}

// shortestStem is the fewest letters a word keeps once a prefix or a suffix is taken off.
const shortestStem = 4

// stemsOf are the word and what it may be built on, by taking off at most one prefix and one suffix.
func stemsOf(word string) []string {
	bases := []string{word}
	for _, malay := range malayPrefixes {
		rest, found := strings.CutPrefix(word, malay.prefix)
		if !found {
			continue
		}
		if len(malay.swallows) == 0 {
			bases = append(bases, rest)
		}
		for _, letter := range malay.swallows {
			bases = append(bases, letter+rest)
		}
	}
	stems := []string{word}
	for _, base := range bases {
		if base != word && len([]rune(base)) >= shortestStem {
			stems = append(stems, base)
		}
		for _, suffix := range suffixes {
			if rest, found := strings.CutSuffix(base, suffix); found && len([]rune(rest)) >= shortestStem {
				stems = append(stems, rest)
			}
		}
	}
	return stems
}

// sharedMeaning is how many words two meanings share, the common ones aside.
func (linker *Linker) sharedMeaning(first, second map[string]bool) int {
	shared := 0
	for stem := range first {
		if second[stem] && !linker.commonMeaning[stem] {
			shared++
		}
	}
	return shared
}
