// Package meaningwords holds what the rules that compare meanings share: the words that say nothing of a meaning, and
// how a suffix is taken off a Malay or an English word. Each caller adds its own words and prefixes to these.
package meaningwords

import "strings"

// ShortestStem is the fewest letters a word keeps once a prefix or a suffix is taken off.
const ShortestStem = 4

// suffixes are taken off a Malay or an English word.
var suffixes = []string{"kan", "an", "nya", "i", "s"}

// sharedStopWords say nothing of a meaning, in Malay and in English.
var sharedStopWords = []string{
	// Malay
	"dan", "atau", "yang", "di", "ke", "dari", "daripada", "untuk", "utk", "dlm", "dalam", "dengan", "dgn", "akan",
	"kepada", "pada", "ini", "itu", "oleh", "sbg", "sebagai", "tentang", "tidak", "ada", "yg", "kpd", "spt", "seperti",
	"sesuatu", "seseorang", "sso", "sst",
	// English
	"to", "the", "of", "a", "an", "and", "or", "in", "on", "for", "with", "by", "from", "as", "at", "be", "is", "one",
	"something", "someone", "sth", "sb",
}

// StopWords is the set of words that say nothing of a meaning: the shared ones and those the caller adds.
func StopWords(extra ...string) map[string]bool {
	set := make(map[string]bool, len(sharedStopWords)+len(extra))
	for _, word := range sharedStopWords {
		set[word] = true
	}
	for _, word := range extra {
		set[word] = true
	}
	return set
}

// SuffixStems are what a word may be built on by taking off one suffix, each of at least ShortestStem letters.
func SuffixStems(word string) []string {
	stems := []string{}
	for _, suffix := range suffixes {
		if rest, found := strings.CutSuffix(word, suffix); found && len([]rune(rest)) >= ShortestStem {
			stems = append(stems, rest)
		}
	}
	return stems
}
