// Package morphology is the morphology engine of Malay (morfologi): the affixes (imbuhan) of Malay and how they go
// together. Build writes a word from its root (kata dasar) and affixes, with the rules it followed; Engine reads a
// word back into its root, affixes and reduplication, finding the root with package stem (checked against the words
// the dictionary's meanings use) and the affixes by writing the word again with Build.
package morphology

import (
	"strings"

	"app/models"
	"app/modules/linguistics/stem"
)

// Rules are the affixes of Malay: the prefixes, the longer first, and the suffixes in the order they are written after
// the root, the derivational (-kan, -an, -i), the possessive (-nya, -ku, -mu) and the particles (-lah, -kah, -pun),
// taken off from the outside.
var Rules = stem.Rules{
	Language: models.LanguageMalay,
	Prefixes: []stem.Prefix{
		{Text: "memper"}, {Text: "diper"}, {Text: "meny", Swallows: []string{"s"}}, {Text: "peny", Swallows: []string{"s"}},
		{Text: "menge"}, {Text: "penge"}, {Text: "meng", Swallows: []string{"k", ""}},
		{Text: "peng", Swallows: []string{"k", ""}}, {Text: "mem", Swallows: []string{"p", ""}},
		{Text: "pem", Swallows: []string{"p", ""}}, {Text: "men", Swallows: []string{"t", ""}},
		{Text: "pen", Swallows: []string{"t", ""}}, {Text: "me"}, {Text: "pe"}, {Text: "ber"}, {Text: "be"}, {Text: "bel"},
		{Text: "pel"}, {Text: "ter"}, {Text: "te"}, {Text: "per"}, {Text: "di"}, {Text: "ke"}, {Text: "se"},
	},
	Suffixes: [][]stem.Suffix{
		{{Text: "lah"}, {Text: "kah"}, {Text: "pun"}},
		{{Text: "nya"}, {Text: "ku"}, {Text: "mu"}},
		{{Text: "kan", Derivational: true}, {Text: "an", Derivational: true}, {Text: "i", Derivational: true}},
	},
	WeakPrefixes: weakPrefixes,
	Fits:         fitsNasal,
	Joins:        joins,
	Swallows:     isNasal,
	Clashes:      clashes,
}

// NewStemmer is a Malay stemmer, from how often each word is used in the dictionary's meanings.
func NewStemmer(counts map[string]int) *stem.Stemmer { return stem.New(Rules, counts) }

// weakPrefixes are often part of a word rather than a prefix: perang, kepala, teman, sepatu, terang.
var weakPrefixes = map[string]bool{"pe": true, "pel": true, "per": true, "ke": true, "te": true, "se": true,
	"bel": true, "ter": true, "be": true}

// nasalOpenings are the letters a root starts with after each form of meN- and peN-: mem- before b, p, f and v
// (membaca, memukul); men- before d, t, c, j, z and sy (mendidik, menulis); meng- before g, h, k and the vowels
// (menggubah, mengubah, mengenal); meny- before s (menyapu); me- before l, m, n, r, w and y (melihat, menanti). Plain
// pe- also makes the doer of a ber- verb, before any letter (pekerja of bekerja), so it is not held to these.
var nasalOpenings = map[string]string{
	"mem": "bpfv", "pem": "bpfv", "men": "dtcjzs", "pen": "dtcjzs", "meng": "ghkaeiou", "peng": "ghkaeiou",
	"meny": "s", "peny": "s", "me": "lmnrwy",
}

// fitsNasal says whether a root may follow a form of meN- and peN-; other prefixes take any root. men- and pen- go
// before sy only, of the roots that start with s (mensyukuri); before a plain s the form is meny- (menyapu).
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

// isNasal says whether a prefix is a form of meN- or peN-, which may swallow the first letter of the root (menulis is
// men-tulis), so a root found after it was not written plainly in the word.
func isNasal(prefix string) bool {
	return strings.HasPrefix(prefix, "me") || strings.HasPrefix(prefix, "pe")
}

// joins says whether Malay puts a prefix and a derivational suffix together. meN-, di- and ter- make verbs and take
// -kan or -i, never -an (mengatakan is meN-kata-kan); peN- and ke- make nouns and take -an, never -kan or -i (pelangi
// is no pe-…-i); -i needs a prefix (abadi, morfologi are words); per- goes with a suffix or after another prefix
// (perdana and perang are words), and se- with none.
func joins(outer, suffix string) bool {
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

// swallowedOpenings are the first letters of a root that a prefix may swallow or hold (meN- swallows k, p, t and s;
// ber-, pel- and ter- end in r and l), so a root found with one of them in front may be the shorter root after it.
const swallowedOpenings = "kptsrl"

// clashes says whether a root found may be the shorter one, its first letter belonging to the prefix (mengubah is
// meng-ubah, not meng-kubah) or its last k to the suffix (mengatakan is meng-kata-kan, not meng-katak-an).
func clashes(longer, shorter string) bool {
	return strings.ContainsRune(swallowedOpenings, rune(longer[0])) && shorter == longer[1:] ||
		strings.HasSuffix(longer, "k") && shorter == longer[:len(longer)-1]
}
