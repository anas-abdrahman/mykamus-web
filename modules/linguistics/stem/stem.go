// Package stem finds the word a Malay or English word is built on, so a search for one finds the others: keamanan,
// pengamanan and mengamankan are all aman; books and writing are book and write. It takes the affixes off step by step,
// and keeps a root only when the dictionary's own meanings use it as a word, often enough beside the word it came
// from: menteri is not teri. No list of roots is needed, and every answer can be checked in the meanings.
package stem

import (
	"strings"
)

// Stemmer finds roots in one language, from the words its meanings use and how often.
type Stemmer struct {
	counts   map[string]int
	prefixes []prefix
	suffixes [][]suffix
	// roots are the words already stemmed, filled once by Prepare.
	roots map[string]string
}

// prefix is a prefix and the letters it may have swallowed from the root: meN- swallows the k of kenal (mengenal),
// the p of pukul (memukul), the t of tulis (menulis) and the s of sapu (menyapu).
type prefix struct {
	text     string
	swallows []string
}

// suffix is a suffix and what it replaces at the end of the root (the y of study in studies).
type suffix struct {
	text, restores string
}

// Malay prefixes, the longer first, and suffixes in the order they are written after the root: the derivational
// (-kan, -an, -i), the possessive (-nya, -ku, -mu) and the particles (-lah, -kah, -pun), taken off from the outside.
var (
	malayPrefixes = []prefix{
		{"memper", nil}, {"diper", nil}, {"meny", []string{"s"}}, {"peny", []string{"s"}}, {"menge", nil},
		{"penge", nil}, {"meng", []string{"k", ""}}, {"peng", []string{"k", ""}}, {"mem", []string{"p", ""}},
		{"pem", []string{"p", ""}}, {"men", []string{"t", ""}}, {"pen", []string{"t", ""}}, {"me", nil}, {"pe", nil},
		{"ber", nil}, {"be", nil}, {"bel", nil}, {"pel", nil}, {"ter", nil}, {"te", nil}, {"per", nil}, {"di", nil},
		{"ke", nil}, {"se", nil},
	}
	malaySuffixes = [][]suffix{
		{{"lah", ""}, {"kah", ""}, {"pun", ""}},
		{{"nya", ""}, {"ku", ""}, {"mu", ""}},
		{{"kan", ""}, {"an", ""}, {"i", ""}},
	}
	englishSuffixes = [][]suffix{
		{{"ies", "y"}, {"es", ""}, {"s", ""}, {"ing", ""}, {"ing", "e"}, {"ed", ""}, {"ed", "e"}, {"ly", ""},
			{"ness", ""}, {"ment", ""}},
	}
)

// The rules a root must meet.
const (
	// shortestRoot is the fewest letters a root keeps.
	shortestRoot = 4
	// shortestRest is the fewest letters left after an affix, before a root is looked for.
	shortestRest = 3
	// rootShare is how often, at least, a root is used beside the word it came from: menteri is used far more than teri.
	rootShare = 0.1
	// mostPrefixes is how many prefixes are taken off at most (memper-, ke-ber-…-an).
	mostPrefixes = 2
)

// Malay is a stemmer for Malay, from how often each word is used.
func Malay(counts map[string]int) *Stemmer {
	return &Stemmer{counts: counts, prefixes: malayPrefixes, suffixes: malaySuffixes}
}

// English is a stemmer for English, from how often each word is used.
func English(counts map[string]int) *Stemmer {
	return &Stemmer{counts: counts, suffixes: englishSuffixes}
}

// Prepare stems every word the stemmer knows, once, so Stem answers them at once and the stemmer can be shared.
func (stemmer *Stemmer) Prepare() *Stemmer {
	roots := make(map[string]string, len(stemmer.counts))
	for word := range stemmer.counts {
		roots[word] = stemmer.find(word)
	}
	stemmer.roots = roots
	return stemmer
}

// Stem is the root of a word, in lower case; the word itself when no root is found.
func (stemmer *Stemmer) Stem(word string) string {
	word = strings.ToLower(word)
	if root, known := stemmer.roots[word]; known {
		return root
	}
	return stemmer.find(word)
}

// find takes off the affixes, keeping the longest root the meanings use, and goes on from it until none is left.
func (stemmer *Stemmer) find(word string) string {
	for range 4 {
		next, found := stemmer.longestRoot(word)
		if !found {
			return word
		}
		word = next
	}
	return word
}

// longestRoot is the longest root a word may be built on that the meanings use often enough. When a root starting
// with k, p, t, s, r or l and the same without that letter are both used, the letter may belong to the prefix
// (perubahan is per-ubah-an, not pe-rubah-an; mengubah is meng-ubah, not meng-kubah): the more used is taken.
func (stemmer *Stemmer) longestRoot(word string) (string, bool) {
	uses := stemmer.counts[word]
	best := ""
	valid := map[string]bool{}
	for _, candidate := range stemmer.candidates(word) {
		count := stemmer.counts[candidate]
		if candidate == word || len(candidate) < shortestRoot || len(candidate) >= len(word) || count == 0 ||
			float64(count) < rootShare*float64(uses) {
			continue
		}
		valid[candidate] = true
		if len(candidate) > len(best) || len(candidate) == len(best) && count > stemmer.counts[best] {
			best = candidate
		}
	}
	if best == "" {
		return "", false
	}
	if shorter := best[1:]; strings.ContainsRune("kptsrl", rune(best[0])) && valid[shorter] &&
		stemmer.counts[shorter] > stemmer.counts[best] {
		best = shorter
	}
	return best, true
}

// candidates are what a word may be built on: each way of taking off its suffixes, then its prefixes.
func (stemmer *Stemmer) candidates(word string) []string {
	bases := []string{word}
	for _, group := range stemmer.suffixes {
		next := append([]string{}, bases...)
		for _, base := range bases {
			for _, one := range group {
				if rest, found := strings.CutSuffix(base, one.text); found && len(rest) >= shortestRest {
					next = append(next, rest+one.restores)
				}
			}
		}
		bases = next
	}
	all := []string{}
	for _, base := range bases {
		all = append(all, stemmer.withoutPrefixes(base, mostPrefixes)...)
	}
	return all
}

// withoutPrefixes are a word and what is left of it after taking off up to depth prefixes.
func (stemmer *Stemmer) withoutPrefixes(word string, depth int) []string {
	found := []string{word}
	if depth == 0 {
		return found
	}
	for _, one := range stemmer.prefixes {
		rest, cut := strings.CutPrefix(word, one.text)
		if !cut || len(rest) < shortestRest {
			continue
		}
		swallowed := one.swallows
		if len(swallowed) == 0 {
			swallowed = []string{""}
		}
		for _, letter := range swallowed {
			found = append(found, stemmer.withoutPrefixes(letter+rest, depth-1)...)
		}
	}
	return found
}
