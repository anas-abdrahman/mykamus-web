// Package stem finds the word a Malay or English word is built on, so a search for one finds the others: keamanan,
// pengamanan and mengamankan are all aman; books and writing are book and write. It takes the affixes off step by step,
// and keeps a root only when the dictionary's own meanings use it as a word, often enough beside the word it came
// from: menteri is not teri. No list of roots is needed, and every answer can be checked in the meanings.
package stem

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// Stemmer finds roots in one language, from the words its meanings use and how often.
type Stemmer struct {
	counts   map[string]int
	prefixes []prefix
	suffixes [][]suffix
	// oneStep says a word has one affix taken off at most, as in English (meanings is meaning, not mean).
	oneStep bool
	// families is, for each root, how many words are built on it that are not built on one another: merampas and
	// perampas for rampas (perampasan is perampas with -an), menteri alone for teri.
	families map[string]int
	// patterns is, for each root, how many ways of affixing it the words of its family show (di-, meN-, -an…).
	patterns map[string]int
	// plain says a root is written as it is in a word of its family, with no letter put back (dirampas, rampasan).
	plain map[string]bool
	// roots are the words already stemmed, filled once by Prepare.
	roots map[string]string
}

// prefix is a prefix and the letters it may have swallowed from the root: meN- swallows the k of kenal (mengenal),
// the p of pukul (memukul), the t of tulis (menulis) and the s of sapu (menyapu).
type prefix struct {
	text     string
	swallows []string
}

// suffix is a suffix and what it replaces at the end of the root (the y of study in studies). A derivational suffix
// (-kan, -an, -i) goes only with some prefixes.
type suffix struct {
	text, restores string
	derivational   bool
}

// candidate is what a word may be built on, and how: the outermost prefix taken off, the derivational suffix, and
// whether a letter the prefix swallowed was put back.
type candidate struct {
	text, outer, suffix string
	restored            bool
	// weak says a prefix of the chain is often part of a word rather than a prefix (pe-, ke-, te-, se-, ter-…).
	weak bool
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
		{{"lah", "", false}, {"kah", "", false}, {"pun", "", false}},
		{{"nya", "", false}, {"ku", "", false}, {"mu", "", false}},
		{{"kan", "", true}, {"an", "", true}, {"i", "", true}},
	}
	englishSuffixes = [][]suffix{
		{{"ies", "y", false}, {"es", "", false}, {"s", "", false}, {"ing", "", false}, {"ing", "e", false},
			{"ed", "", false}, {"ed", "e", false}, {"ly", "", false}, {"ness", "", false}, {"ment", "", false}},
	}
)

// The rules a root must meet.
const (
	// shortestRoot is the fewest letters a root keeps; a root of shortestUsedRoot letters needs to be a word used often
	// (ketua is tua).
	shortestRoot     = 4
	shortestUsedRoot = 3
	// familyNeeded is how many words built on a root show it is one, when the meanings never use it alone (merampas,
	// perampas, dirampas for rampas).
	familyNeeded = 3
	// patternsNeeded is how many ways of affixing a root its family shows, when the meanings never use it alone.
	patternsNeeded = 2
	// shortestRest is the fewest letters left after an affix, before a root is looked for.
	shortestRest = 3
	// rootShare is how often, at least, a root is used beside the word it came from: menteri is used far more than teri.
	rootShare = 0.1
	// onlyStep is the one step an English word gets.
	onlyStep = 1
	// mostSteps is how many times a Malay word is stemmed again from the root found (memper-…-kan may hold more than one
	// affix to take off in turn).
	mostSteps = 4
	// mostPrefixes is how many prefixes are taken off at most (memper-, ke-ber-…-an).
	mostPrefixes = 2
)

// Malay is a stemmer for Malay, from how often each word is used.
func Malay(counts map[string]int) *Stemmer {
	return &Stemmer{counts: counts, prefixes: malayPrefixes, suffixes: malaySuffixes}
}

// English is a stemmer for English, from how often each word is used.
func English(counts map[string]int) *Stemmer {
	return &Stemmer{counts: counts, suffixes: englishSuffixes, oneStep: true}
}

// Prepare stems every word the stemmer knows, once, so Stem answers them at once and the stemmer can be shared.
func (stemmer *Stemmer) Prepare() *Stemmer {
	stemmer.families, stemmer.patterns, stemmer.plain = stemmer.countFamilies()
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
	steps := mostSteps
	if stemmer.oneStep {
		steps = onlyStep
	}
	for range steps {
		next, found := stemmer.longestRoot(word)
		if !found {
			return word
		}
		word = next
	}
	return word
}

// longestRoot is the longest root a word may be built on that the meanings show: used as a word often enough beside
// the word it came from, or the root of familyNeeded words built with a productive affix. Of roots alike, the one with
// the larger family is taken where a letter may belong to the affix or to the root: perubahan is per-ubah-an, not
// pe-rubah-an; mengubah is meng-ubah, not meng-kubah; mengatakan is meng-kata-kan, not meng-katak-an; pelanggar is
// pe-langgar, not pel-anggar.
func (stemmer *Stemmer) longestRoot(word string) (string, bool) {
	uses := stemmer.counts[word]
	valid := map[string]candidate{}
	for _, possible := range stemmer.candidates(word) {
		count := stemmer.counts[possible.text]
		if possible.text == word || len(possible.text) >= len(word) || len(possible.text) < shortestUsedRoot {
			continue
		}
		used := count >= fewestUses && float64(count) >= rootShare*float64(uses)
		if len(possible.text) < shortestRoot {
			used = used && count >= usedOften && count >= uses
		}
		root := len(possible.text) >= shortestRoot && stemmer.established(possible.text)
		// A prefix that is often part of a word is taken off only before a root its own family shows, and from a word
		// that is no root itself: perampas is pe-rampas, but perang, with berperang and peperangan, stays perang.
		family := root && (productive(possible) || possible.weak)
		if !used && !family {
			continue
		}
		// A prefix that is often part of a word is not taken off a word with a family of its own, as large as the root's
		// (seberang is not se-berang; serang, with menyerang and diserang, is not se-rang); pelajar is still pe-ajar, as
		// ajar's family is the larger, and ketua ke-tua, a short root used more than the word.
		if possible.weak && stemmer.established(word) && stemmer.families[word] >= stemmer.families[possible.text] &&
			(count < uses || len(possible.text) >= shortestRoot) {
			continue
		}
		if known, seen := valid[possible.text]; !seen || known.restored && !possible.restored {
			valid[possible.text] = possible
		}
	}
	if len(valid) == 0 {
		return "", false
	}
	// A root the meanings use as a word comes before one they never do (sakit, not nyakit, for menyakitkan), but for
	// a root one letter longer than a word that its family shows to be the root (langgar, not anggar, for pelanggar).
	if slices.ContainsFunc(slices.Collect(maps.Keys(valid)), func(text string) bool { return stemmer.counts[text] > 0 }) {
		maps.DeleteFunc(valid, func(text string, _ candidate) bool {
			if stemmer.counts[text] > 0 {
				return false
			}
			_, clash := valid[text[1:]]
			return !clash || stemmer.families[text] <= stemmer.families[text[1:]]
		})
	}
	// weight orders roots alike: the larger family, then the more used.
	heavier := func(first, second string) bool {
		if stemmer.families[first] != stemmer.families[second] {
			return stemmer.families[first] > stemmer.families[second]
		}
		return stemmer.counts[first] > stemmer.counts[second]
	}
	best := ""
	for text, possible := range valid {
		switch {
		case best == "", len(text) > len(best):
			best = text
		case len(text) == len(best):
			kept := valid[best]
			if kept.restored && !possible.restored || kept.restored == possible.restored && heavier(text, best) {
				best = text
			}
		}
	}
	// A root that is a prefix or a suffix and a shorter root is that root, when its family is the larger:
	// mempersatukan is memper-satu-kan, not mem-persatu-kan; dicintai is di-cinta-i, not di-cintai.
	for text := range valid {
		for _, affix := range stemmer.prefixes {
			if best == affix.text+text && stemmer.established(text) && heavier(text, best) {
				best = text
			}
		}
		for _, group := range stemmer.suffixes {
			for _, affix := range group {
				if affix.derivational && best == text+affix.text && heavier(text, best) {
					best = text
				}
			}
		}
	}
	for _, shorter := range []string{best[1:], best[:len(best)-1]} {
		clash := strings.ContainsRune("kptsrl", rune(best[0])) && shorter == best[1:] ||
			strings.HasSuffix(best, "k") && shorter == best[:len(best)-1]
		if _, ok := valid[shorter]; ok && clash && heavier(shorter, best) {
			best = shorter
		}
	}
	return best, true
}

// established says whether a root is shown by its family: familyNeeded words built on it with a productive affix,
// in two ways at least when the meanings never use it alone.
func (stemmer *Stemmer) established(root string) bool {
	return stemmer.families[root] >= familyNeeded &&
		(stemmer.counts[root] > 0 || stemmer.patterns[root] >= patternsNeeded && stemmer.plain[root])
}

// fewestUses is how often, at least, a root is used as a word for its use to count.
const fewestUses = 2

// usedOften is how often a root of shortestUsedRoot letters is used as a word to be taken (tua).
const usedOften = 20

// productive says whether a candidate was made with an affix that makes words freely (meN-, di-, ber-, ter-, peN-, or a
// suffix): such words show their root. Other prefixes alone are often part of a word (perang, kepala, teman, sepatu).
func productive(possible candidate) bool {
	if possible.weak {
		return false
	}
	return possible.outer != "" || possible.suffix != ""
}

// weakPrefixes are often part of a word rather than a prefix: perang, kepala, teman, sepatu, terang.
var weakPrefixes = map[string]bool{"pe": true, "pel": true, "per": true, "ke": true, "te": true, "se": true,
	"bel": true, "ter": true, "be": true}

// countFamilies counts, for each root, the words built on it with a productive affix that are not built on one
// another. A root the meanings never use alone is counted too: its words are what show it.
func (stemmer *Stemmer) countFamilies() (map[string]int, map[string]int, map[string]bool) {
	built := map[string][]string{}
	shapes := map[string]map[string]bool{}
	plain := map[string]bool{}
	for word := range stemmer.counts {
		if strings.Contains(word, "-") {
			continue
		}
		seen := map[string]bool{}
		for _, possible := range stemmer.candidates(word) {
			if possible.text != word && len(possible.text) >= shortestRoot && productive(possible) && !seen[possible.text] {
				seen[possible.text] = true
				built[possible.text] = append(built[possible.text], word)
				if shapes[possible.text] == nil {
					shapes[possible.text] = map[string]bool{}
				}
				shapes[possible.text][possible.outer+"/"+possible.suffix] = true
				if !possible.restored && !strings.HasPrefix(possible.outer, "me") && !strings.HasPrefix(possible.outer, "pe") {
					plain[possible.text] = true
				}
			}
		}
	}
	families := make(map[string]int, len(built))
	for root, words := range built {
		slices.SortFunc(words, func(first, second string) int { return cmp.Compare(len(first), len(second)) })
		kept := []string{}
		for _, word := range words {
			if !slices.ContainsFunc(kept, func(shorter string) bool { return strings.Contains(word, shorter) }) {
				kept = append(kept, word)
			}
		}
		families[root] = len(kept)
	}
	patterns := make(map[string]int, len(shapes))
	for root, seen := range shapes {
		patterns[root] = len(seen)
	}
	return families, patterns, plain
}

// candidates are what a word may be built on: each way of taking off its suffixes, then its prefixes, where Malay
// allows the prefix and the suffix together.
func (stemmer *Stemmer) candidates(word string) []candidate {
	bases := []candidate{{text: word}}
	for _, group := range stemmer.suffixes {
		next := append([]candidate{}, bases...)
		for _, base := range bases {
			for _, affix := range group {
				if rest, found := strings.CutSuffix(base.text, affix.text); found && len(rest) >= shortestRest {
					taken := base
					taken.text = rest + affix.restores
					if affix.derivational {
						taken.suffix = affix.text
					}
					next = append(next, taken)
				}
			}
		}
		bases = next
	}
	all := []candidate{}
	for _, base := range bases {
		for _, possible := range stemmer.withoutPrefixes(base, mostPrefixes) {
			if allowed(possible.outer, possible.suffix) {
				all = append(all, possible)
			}
		}
	}
	return all
}

// withoutPrefixes are a word and what is left of it after taking off up to depth prefixes.
func (stemmer *Stemmer) withoutPrefixes(word candidate, depth int) []candidate {
	found := []candidate{word}
	if depth == 0 {
		return found
	}
	for _, affix := range stemmer.prefixes {
		rest, isPrefix := strings.CutPrefix(word.text, affix.text)
		if !isPrefix || len(rest) < shortestRest {
			continue
		}
		swallowed := affix.swallows
		if len(swallowed) == 0 {
			swallowed = []string{""}
		}
		for _, letter := range swallowed {
			if !fitsNasal(affix.text, letter+rest) {
				continue
			}
			next := word
			next.text = letter + rest
			if next.outer == "" {
				next.outer = affix.text
			}
			next.restored = next.restored || letter != ""
			next.weak = next.weak || weakPrefixes[affix.text]
			found = append(found, stemmer.withoutPrefixes(next, depth-1)...)
		}
	}
	return found
}

// nasalOpenings are the letters a root starts with after each form of meN- and peN-: mem- before b, p, f and v
// (membaca, memukul); men- before d, t, c, j, z and sy (mendidik, menulis); meng- before g, h, k and the vowels
// (menggubah, mengubah, mengenal); meny- before s (menyapu); me- before l, m, n, r, w and y (melihat, menanti). Plain
// pe- also makes the doer of a ber- verb, before any letter (pekerja of bekerja), so it is not held to these.
var nasalOpenings = map[string]string{
	"mem": "bpfv", "pem": "bpfv", "men": "dtcjzs", "pen": "dtcjzs", "meng": "ghkaeiou", "peng": "ghkaeiou",
	"meny": "s", "peny": "s", "me": "lmnrwy",
}

// fitsNasal says whether a root may follow a form of meN- and peN-; other prefixes take any root.
func fitsNasal(prefix, root string) bool {
	openings, nasal := nasalOpenings[prefix]
	if !nasal || root == "" {
		return true
	}
	if (prefix == "men" || prefix == "pen") && root[0] == 's' {
		return strings.HasPrefix(root, "sy")
	}
	return strings.ContainsRune(openings, rune(root[0]))
}

// allowed says whether Malay puts a prefix and a derivational suffix together. meN-, di- and ter- make verbs and take
// -kan or -i, never -an (mengatakan is meN-kata-kan); peN- and ke- make nouns and take -an, never -kan or -i (pelangi is
// no pe-…-i); -i needs a prefix (abadi, morfologi are words); per- goes with a suffix or after another prefix (perdana and perang are words), and se- with none.
func allowed(outer, suffix string) bool {
	switch {
	case outer == "" && suffix == "i":
		return false
	case outer == "" || suffix == "" && outer != "per" && outer != "se":
		return true
	case strings.HasPrefix(outer, "me"), outer == "di", outer == "ter", outer == "te", outer == "diper":
		return suffix != "an"
	case strings.HasPrefix(outer, "pe") && outer != "per", outer == "ke":
		return suffix == "an"
	case outer == "per":
		return suffix != ""
	case outer == "ber", outer == "be", outer == "bel":
		return suffix != "i"
	case outer == "se":
		return suffix == ""
	}
	return true
}
