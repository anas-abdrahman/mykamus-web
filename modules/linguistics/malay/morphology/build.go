package morphology

import (
	"fmt"
	"strings"

	"app/modules/linguistics/engine"
)

// The rules Build follows, so that a teacher can check each and a learner can read why a word is written as it is.
const (
	RuleParts         engine.Rule = "ms.morphology.parts"
	RuleNasal         engine.Rule = "ms.morphology.nasal"
	RuleNasalDrops    engine.Rule = "ms.morphology.nasal.drops"
	RuleNasalKeeps    engine.Rule = "ms.morphology.nasal.keeps"
	RuleMonosyllable  engine.Rule = "ms.morphology.monosyllable"
	RuleR             engine.Rule = "ms.morphology.r"
	RuleIrregular     engine.Rule = "ms.morphology.irregular"
	RuleReduplication engine.Rule = "ms.morphology.reduplication"
	RuleUnexplained   engine.Rule = "ms.morphology.unexplained"
)

// Step is a rule followed to write a word, and why, in Malay.
type Step struct {
	Rule        engine.Rule
	Explanation string
}

// Built is a word made from a root and affixes, with the rules followed to write it.
type Built struct {
	Word  string
	Steps []Step
}

// vowels are the Malay vowels; every other letter is a consonant.
const vowels = "aeiou"

// nasalForms are the forms meN- and peN- take before the first letter of a root, after me- or pe-: m before b, p, f
// and v; n before d, t, c, j, z and sy; ng before g, h, k and the vowels; ny before s; nothing before l, m, n, r, w
// and y.
var nasalForms = map[byte]string{
	'b': "m", 'p': "m", 'f': "m", 'v': "m",
	'd': "n", 't': "n", 'c': "n", 'j': "n", 'z': "n",
	'g': "ng", 'h': "ng", 'k': "ng", 'a': "ng", 'e': "ng", 'i': "ng", 'o': "ng", 'u': "ng",
	's': "ny",
}

// droppedOpenings are the first letters of a root that meN- and peN- swallow (luluh): memukul, menulis, mengira,
// menyapu.
const droppedOpenings = "ptks"

// keepsOpening are roots whose first letter meN- and peN- keep against the rule, as Malay writes them: mempunyai,
// mengkaji, mempercayai.
var keepsOpening = map[string]bool{"punya": true, "kaji": true, "percaya": true}

// irregularPrefixes are prefixes written in a form of their own before some roots: belajar, pelajar, pelajaran,
// mengetahui, pengetahuan.
var irregularPrefixes = map[Prefix]map[string]string{
	PrefixBer: {"ajar": "bel"},
	PrefixPe:  {"ajar": "pel"},
	PrefixPer: {"ajar": "pel"},
	PrefixMeN: {"tahu": "menge"},
	PrefixPeN: {"tahu": "penge"},
}

// Build writes a word from a root and affixes (menjana): tulis with meN- and -kan is menuliskan.
func Build(root string, affixes Affixes) Built {
	root = strings.ToLower(root)
	stem := root + written(affixes.Suffix)
	built := Built{Word: stem, Steps: []Step{}}
	if affixes.Prefix != NoPrefix {
		built = withPrefix(affixes.Prefix, root, stem)
	}
	built.Word += written(affixes.Possessive) + written(affixes.Particle)
	parts := []string{}
	if affixes.Prefix != NoPrefix {
		parts = append(parts, string(affixes.Prefix))
	}
	parts = append(parts, root)
	for _, ending := range []string{string(affixes.Suffix), string(affixes.Possessive), string(affixes.Particle)} {
		if ending != "" {
			parts = append(parts, ending)
		}
	}
	if len(parts) > 1 {
		built.Steps = append([]Step{{RuleParts, built.Word + " = " + strings.Join(parts, " + ") + "."}}, built.Steps...)
	}
	return built
}

// withPrefix puts a prefix before the stem, the root with its suffix, written as the root's first letters ask.
func withPrefix(prefix Prefix, root, stem string) Built {
	if form, irregular := irregularPrefixes[prefix][root]; irregular {
		return Built{Word: form + stem, Steps: []Step{{RuleIrregular,
			fmt.Sprintf("Bentuk khas: %s dengan %s ditulis %s.", prefix, root, form+root)}}}
	}
	switch prefix {
	case PrefixMeN:
		return withNasal("me", prefix, root, stem)
	case PrefixPeN:
		return withNasal("pe", prefix, root, stem)
	case PrefixBer, PrefixTer, PrefixPer:
		return withR(prefix, root, stem)
	case PrefixMemper, PrefixDiper:
		inner := withR(PrefixPer, root, stem)
		inner.Word = strings.TrimSuffix(written(prefix), written(PrefixPer)) + inner.Word
		return inner
	}
	return Built{Word: written(prefix) + stem, Steps: []Step{}}
}

// withNasal puts meN- or peN- before the stem: its nasal takes the place of the root's first letter (menulis), or
// goes before it (membaca), and before a root of one syllable it is menge- or penge- (mengecat).
func withNasal(base string, prefix Prefix, root, stem string) Built {
	name := base + "N-"
	if syllables(root) == 1 {
		return Built{Word: base + "nge" + stem, Steps: []Step{{RuleMonosyllable,
			fmt.Sprintf("%s menjadi %snge- kerana %s hanya satu suku kata.", name, base, root)}}}
	}
	first := root[0]
	nasal, hasNasal := nasalForms[first]
	if first == 's' && strings.HasPrefix(root, "sy") {
		nasal = "n"
	}
	if !hasNasal {
		return Built{Word: base + stem, Steps: []Step{{RuleNasal,
			fmt.Sprintf("%s menjadi %s- sebelum %c.", name, base, first)}}}
	}
	form := base + nasal
	step := Step{RuleNasal, fmt.Sprintf("%s menjadi %s- sebelum %c.", name, form, first)}
	if !strings.ContainsRune(droppedOpenings, rune(first)) || nasal == "n" && first == 's' {
		return Built{Word: form + stem, Steps: []Step{step}}
	}
	switch {
	case keepsOpening[root]:
		return Built{Word: form + stem, Steps: []Step{step, {RuleNasalKeeps,
			fmt.Sprintf("%c tidak luluh dalam %s: bentuk yang diterima.", first, root)}}}
	case startsWithCluster(root):
		// A root borrowed with two consonants first keeps its first letter (memproses, mengkritik), and before them
		// meny- is men- (menstruktur).
		if first == 's' {
			form = base + "n"
			step = Step{RuleNasal, fmt.Sprintf("%s menjadi %s- sebelum gugus konsonan %s.", name, form, root[:2])}
		}
		return Built{Word: form + stem, Steps: []Step{step, {RuleNasalKeeps,
			fmt.Sprintf("%c tidak luluh kerana diikuti konsonan (%s).", first, root[:2])}}}
	}
	return Built{Word: form + stem[1:], Steps: []Step{step, {RuleNasalDrops,
		fmt.Sprintf("%c luluh: %s + %s menjadi %s.", first, name, root, form+root[1:])}}}
}

// withR puts ber-, ter- or per- before the stem. The r drops before a root that starts with r (berehat) and before
// one whose first syllable ends in -er (bekerja, tepercaya).
func withR(prefix Prefix, root, stem string) Built {
	full := written(prefix)
	short := strings.TrimSuffix(full, "r")
	switch {
	case strings.HasPrefix(root, "r"):
		return Built{Word: short + stem, Steps: []Step{{RuleR,
			fmt.Sprintf("%s menjadi %s- sebelum r.", prefix, short)}}}
	case len(root) > 3 && !strings.ContainsRune(vowels, rune(root[0])) && root[1:3] == "er":
		return Built{Word: short + stem, Steps: []Step{{RuleR,
			fmt.Sprintf("%s menjadi %s- kerana suku kata pertama %s berakhir dengan -er.", prefix, short, root)}}}
	}
	return Built{Word: full + stem, Steps: []Step{}}
}

// syllables counts the syllables of a word by its vowels: a diphthong (ai, au, oi) is one.
func syllables(word string) int {
	count := 0
	for index := 0; index < len(word); index++ {
		if !strings.ContainsRune(vowels, rune(word[index])) {
			continue
		}
		if index > 0 && strings.ContainsRune(vowels, rune(word[index-1])) && isDiphthong(word[index-1:index+1]) {
			continue
		}
		count++
	}
	return count
}

// isDiphthong says whether two vowels are said as one.
func isDiphthong(pair string) bool { return pair == "ai" || pair == "au" || pair == "oi" }

// startsWithCluster says whether a root starts with two consonants said together, as borrowed words do (proses,
// kritik, struktur). kh, ny, ng and sy are single sounds, not clusters.
func startsWithCluster(root string) bool {
	if len(root) < 2 || strings.ContainsRune(vowels, rune(root[0])) || strings.ContainsRune(vowels, rune(root[1])) {
		return false
	}
	switch root[:2] {
	case "kh", "ny", "ng", "sy":
		return false
	}
	return true
}
