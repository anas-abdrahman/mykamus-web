package morphology

import (
	"fmt"
	"strings"

	"app/modules/linguistics/engine"
)

// Form is a place in the inflection of an English word: a form of a verb, of a noun or of an adjective, or a word
// derived with a suffix.
type Form string

const (
	FormBase              Form = "base"
	FormThirdPerson       Form = "third_person"
	FormPast              Form = "past"
	FormPastParticiple    Form = "past_participle"
	FormPresentParticiple Form = "present_participle"
	FormPlural            Form = "plural"
	FormComparative       Form = "comparative"
	FormSuperlative       Form = "superlative"
	FormDerived           Form = "derived"
)

// InflectedForms are the forms Inflect makes, in the order a reading names them.
func InflectedForms() []Form {
	return []Form{FormThirdPerson, FormPast, FormPastParticiple, FormPresentParticiple, FormPlural, FormComparative,
		FormSuperlative}
}

// The rules the inflection follows, so that a teacher can check each and a learner can read why a word is written as
// it is.
const (
	RuleIrregular      engine.Rule = "en.morphology.irregular"
	RuleSuffix         engine.Rule = "en.morphology.suffix"
	RuleSibilant       engine.Rule = "en.morphology.sibilant"
	RuleYToI           engine.Rule = "en.morphology.y_to_i"
	RuleOEs            engine.Rule = "en.morphology.o_es"
	RuleFToV           engine.Rule = "en.morphology.f_to_v"
	RuleSilentE        engine.Rule = "en.morphology.silent_e"
	RuleIeToY          engine.Rule = "en.morphology.ie_to_y"
	RuleDouble         engine.Rule = "en.morphology.double"
	RuleDoubleL        engine.Rule = "en.morphology.double_l"
	RuleCToCk          engine.Rule = "en.morphology.c_to_ck"
	RulePeriphrastic   engine.Rule = "en.morphology.periphrastic"
	RuleDerivation     engine.Rule = "en.morphology.derivation"
	RuleUnexplained    engine.Rule = "en.morphology.unexplained"
	RuleLongAdjectives engine.Rule = "en.morphology.long_adjective"
)

// The suffixes of English inflection, and those of derivation the engine reads.
const (
	suffixS      = "s"
	suffixEs     = "es"
	suffixEd     = "ed"
	suffixIng    = "ing"
	suffixEr     = "er"
	suffixEst    = "est"
	suffixVes    = "ves"
	suffixLy     = "ly"
	suffixNess   = "ness"
	suffixMent   = "ment"
	suffixAlly   = "ally"
	more, most   = "more", "most"
	letterE      = "e"
	letterY      = "y"
	letterI      = "i"
	letterK      = "k"
	endingIe     = "ie"
	endingLe     = "le"
	endingIc     = "ic"
	endingUel    = "uel"
	vowels       = "aeiou"
	neverDoubled = "wxy"
)

// DerivationalSuffixes are the suffixes of derivation the engine reads: quickly, kindness, payment.
func DerivationalSuffixes() []string { return []string{suffixLy, suffixNess, suffixMent} }

// sibilantEndings are the endings after which -s is written -es (boxes, churches, wishes).
var sibilantEndings = []string{"s", "x", "z", "ch", "sh"}

// Step is a rule followed to write a word, and why, in Malay.
type Step struct {
	Rule        engine.Rule
	Explanation string
}

// Built is a word made from another, with the other forms British English allows and the rules followed to write it.
type Built struct {
	Word         string
	Alternatives []string
	Steps        []Step
}

// Writes says whether word is the built word or one of its alternatives.
func (built Built) Writes(word string) bool {
	if built.Word == word {
		return true
	}
	for _, alternative := range built.Alternatives {
		if alternative == word {
			return true
		}
	}
	return false
}

// Conjugation is every form of an English verb.
type Conjugation struct {
	Base, ThirdPerson, Past, PastParticiple, PresentParticiple Built
}

// Comparison is the comparative and superlative of an adjective or adverb.
type Comparison struct {
	Comparative, Superlative Built
}

// Inflect writes a form of a word; the word itself for the base and for a form Inflect does not make.
func Inflect(word string, form Form) Built {
	word = strings.ToLower(word)
	switch form {
	case FormThirdPerson:
		return thirdPerson(word)
	case FormPast:
		return past(word)
	case FormPastParticiple:
		return pastParticiple(word)
	case FormPresentParticiple:
		return presentParticiple(word)
	case FormPlural:
		return Plural(word)
	case FormComparative:
		return Compare(word).Comparative
	case FormSuperlative:
		return Compare(word).Superlative
	}
	return Built{Word: word}
}

// Conjugate writes every form of a verb.
func Conjugate(verb string) Conjugation {
	verb = strings.ToLower(verb)
	return Conjugation{Base: Built{Word: verb}, ThirdPerson: thirdPerson(verb), Past: past(verb),
		PastParticiple: pastParticiple(verb), PresentParticiple: presentParticiple(verb)}
}

func thirdPerson(verb string) Built {
	if present, irregular := irregularPresents[verb]; irregular {
		return Built{Word: present, Steps: []Step{{RuleIrregular,
			fmt.Sprintf("%s ialah bentuk tidak sekata bagi %s untuk he, she dan it.", present, verb)}}}
	}
	built := addS(verb, true)
	built.Steps = append([]Step{{RuleSuffix,
		"Present simple bagi he, she dan it: kata kerja ditambah -s."}}, built.Steps...)
	return built
}

func past(verb string) Built {
	if irregular, found := irregularVerbs[verb]; found {
		return irregularForm(verb, irregular.past, "past")
	}
	built := attach(verb, suffixEd)
	built.Steps = append([]Step{{RuleSuffix, "Kata kerja sekata: past ditulis dengan -ed."}}, built.Steps...)
	return built
}

func pastParticiple(verb string) Built {
	if irregular, found := irregularVerbs[verb]; found {
		return irregularForm(verb, irregular.participle, "past participle")
	}
	built := attach(verb, suffixEd)
	built.Steps = append([]Step{{RuleSuffix,
		"Kata kerja sekata: past participle sama dengan past, ditulis dengan -ed."}}, built.Steps...)
	return built
}

func presentParticiple(verb string) Built {
	built := attach(verb, suffixIng)
	built.Steps = append([]Step{{RuleSuffix, "Present participle dan gerund ditulis dengan -ing."}}, built.Steps...)
	return built
}

// irregularForm is a form a table gives, the British form first.
func irregularForm(word string, forms []string, place string) Built {
	return Built{Word: forms[0], Alternatives: forms[1:], Steps: []Step{{RuleIrregular,
		fmt.Sprintf("%s tidak sekata: %s ialah %s.", word, strings.Join(forms, " atau "), place)}}}
}

// Plural writes the plural of a noun.
func Plural(noun string) Built {
	noun = strings.ToLower(noun)
	if plural, irregular := irregularNouns[noun]; irregular {
		if plural[0] == noun {
			return Built{Word: noun, Steps: []Step{{RuleIrregular,
				fmt.Sprintf("%s sama dalam bentuk tunggal dan jamak.", noun)}}}
		}
		return irregularForm(noun, plural, "jamak (plural)")
	}
	if fNouns[noun] {
		stem := strings.TrimSuffix(strings.TrimSuffix(noun, letterE), "f")
		return Built{Word: stem + suffixVes, Steps: []Step{{RuleFToV,
			fmt.Sprintf("%s: f atau fe ditukar kepada v, kemudian ditambah -es (jamak).", noun)}}}
	}
	built := addS(noun, false)
	built.Steps = append([]Step{{RuleSuffix, "Jamak (plural) kata nama ditulis dengan -s."}}, built.Steps...)
	return built
}

// addS writes -s or -es at the end of a word: a verb takes -es after a consonant and o, a noun only in oNouns.
func addS(word string, verb bool) Built {
	switch {
	case doubledEndings[word]:
		return Built{Word: word + word[len(word)-1:] + suffixEs, Steps: []Step{{RuleSibilant,
			fmt.Sprintf("%s: huruf akhirnya digandakan, kemudian ditambah -es.", word)}}}
	case endsWithAny(word, sibilantEndings):
		return Built{Word: word + suffixEs, Steps: []Step{{RuleSibilant,
			"Selepas s, x, z, ch atau sh, ditulis -es supaya boleh disebut."}}}
	case consonantBefore(word, letterY):
		return Built{Word: strings.TrimSuffix(word, letterY) + letterI + suffixEs, Steps: []Step{{RuleYToI,
			"Konsonan diikuti y: y ditukar kepada i, kemudian ditambah -es."}}}
	case consonantBefore(word, "o") && (verb || oNouns[word]):
		return Built{Word: word + suffixEs, Steps: []Step{{RuleOEs,
			fmt.Sprintf("%s berakhir dengan konsonan dan o, jadi ditambah -es.", word)}}}
	}
	return Built{Word: word + suffixS}
}

// attach writes a suffix that begins with a vowel (-ed, -ing, -er, -est) at the end of a word, by the rules of
// English spelling.
func attach(word, suffix string) Built {
	switch {
	case suffix == suffixIng && strings.HasSuffix(word, endingIe):
		return Built{Word: strings.TrimSuffix(word, endingIe) + letterY + suffix, Steps: []Step{{RuleIeToY,
			"ie ditukar kepada y sebelum -ing (die, dying)."}}}
	case strings.HasSuffix(word, letterE) && suffix == suffixIng:
		if keepsFinalE(word) {
			return Built{Word: word + suffix}
		}
		return Built{Word: strings.TrimSuffix(word, letterE) + suffix, Steps: []Step{{RuleSilentE,
			"e senyap di hujung digugurkan sebelum -ing."}}}
	case strings.HasSuffix(word, letterE):
		return Built{Word: word + suffix[1:], Steps: []Step{{RuleSilentE,
			fmt.Sprintf("%s sudah berakhir dengan e, jadi hanya ditambah -%s.", word, suffix[1:])}}}
	case suffix != suffixIng && consonantBefore(word, letterY):
		return Built{Word: strings.TrimSuffix(word, letterY) + letterI + suffix, Steps: []Step{{RuleYToI,
			fmt.Sprintf("Konsonan diikuti y: y ditukar kepada i sebelum -%s.", suffix)}}}
	case ckVerbs[word]:
		return Built{Word: word + letterK + suffix, Steps: []Step{{RuleCToCk,
			fmt.Sprintf("c di hujung ditulis ck sebelum -%s supaya bunyinya kekal keras.", suffix)}}}
	}
	if eitherDoubling[word] {
		return Built{Word: word + suffix, Alternatives: []string{word + word[len(word)-1:] + suffix},
			Steps: []Step{{RuleDouble, fmt.Sprintf(
				"Ejaan British menerima kedua-duanya: %s atau %s.", word+suffix, word+word[len(word)-1:]+suffix)}}}
	}
	if rule, doubled := doubles(word); doubled {
		explanation := "Satu vokal pendek sebelum satu konsonan pada suku kata yang ditekan: konsonan akhir " +
			"digandakan."
		switch {
		case rule == RuleDoubleL:
			explanation = "Ejaan British: l akhir selepas satu vokal digandakan (travelled, cancelling)."
		case doublesInBritish[word]:
			explanation = "Ejaan British menggandakan konsonan akhir perkataan ini (worshipped, kidnapped)."
		}
		return Built{Word: word + word[len(word)-1:] + suffix, Steps: []Step{{rule, explanation}}}
	}
	return Built{Word: word + suffix}
}

// keepsFinalE says whether a word keeps its final e before -ing: after another e, an o or a y (seeing, hoeing,
// dyeing), when it is the word's only vowel (being), and in keepsLongE.
func keepsFinalE(word string) bool {
	stem := strings.TrimSuffix(word, letterE)
	return keepsLongE[word] || strings.ContainsAny(stem[len(stem)-1:], "eoy") || !strings.ContainsAny(stem, vowels)
}

// doubles says whether a word doubles its last consonant before a suffix that begins with a vowel, and by which
// rule: a word of one syllable ending in one vowel and one consonant (stop, stopped), a word stressed on its last
// syllable (begin, beginning), and in British English a word ending in one vowel and l (travel, travelled).
func doubles(word string) (engine.Rule, bool) {
	if strings.HasSuffix(word, endingUel) {
		// The ue of fuel, duel and cruel is said as two vowels, so British English doubles the l (fuelled).
		return RuleDoubleL, true
	}
	if len(word) < 3 || !endsInOneVowelAndConsonant(word) {
		return "", false
	}
	switch {
	case strings.HasSuffix(word, "l") && syllables(word) > 1 && !keepsSingleL[word]:
		return RuleDoubleL, true
	case syllables(word) == 1 || stressedLast[word] || doublesInBritish[word]:
		return RuleDouble, true
	}
	return "", false
}

// endsInOneVowelAndConsonant says whether a word ends in one consonant other than w, x and y after one vowel (stop,
// quit; not rain, not fix).
func endsInOneVowelAndConsonant(word string) bool {
	last, before := word[len(word)-1:], word[len(word)-2:len(word)-1]
	if isVowel(last) || strings.Contains(neverDoubled, last) || !isVowel(before) {
		return false
	}
	if len(word) < 3 {
		return true
	}
	third := word[len(word)-3 : len(word)-2]
	// The u of qu is a consonant (quit, quitting).
	return !isVowel(third) || (third == "u" && len(word) > 3 && word[len(word)-4:len(word)-3] == "q")
}

// syllables counts the groups of vowels of a word, y being a vowel after a consonant, and a final silent e not
// counted.
func syllables(word string) int {
	count, inVowels := 0, false
	for index := range word {
		letter := word[index : index+1]
		vowel := isVowel(letter) || (letter == letterY && index > 0 && !isVowel(word[index-1:index]))
		if vowel && !inVowels {
			count++
		}
		inVowels = vowel
	}
	if strings.HasSuffix(word, letterE) && !strings.HasSuffix(word, endingLe) && count > 1 {
		count--
	}
	return count
}

// Compare writes the comparative and superlative of an adjective or adverb: with -er and -est when it is short (one
// syllable, or two ending in -y, -er, -le or -ow), with more and most otherwise.
func Compare(adjective string) Comparison {
	adjective = strings.ToLower(adjective)
	if forms, irregular := irregularAdjectives[adjective]; irregular {
		return Comparison{irregularForm(adjective, forms[0], "comparative"),
			irregularForm(adjective, forms[1], "superlative")}
	}
	count := syllables(adjective)
	short := count == 1 || (count == 2 && endsWithAny(adjective, []string{letterY, suffixEr, endingLe, "ow"}))
	if !short {
		why := Step{RuleLongAdjectives,
			fmt.Sprintf("%s mempunyai %d suku kata, jadi dibandingkan dengan more dan most.", adjective, count)}
		return Comparison{Built{Word: more + " " + adjective, Steps: []Step{why}},
			Built{Word: most + " " + adjective, Steps: []Step{why}}}
	}
	comparative, superlative := attach(adjective, suffixEr), attach(adjective, suffixEst)
	comparative.Steps = append([]Step{{RuleSuffix, "Adjektif pendek: comparative ditulis dengan -er."}},
		comparative.Steps...)
	superlative.Steps = append([]Step{{RuleSuffix, "Adjektif pendek: superlative ditulis dengan -est."}},
		superlative.Steps...)
	return Comparison{comparative, superlative}
}

// Derive writes a word derived from another with a suffix of derivation: -ly, -ness or -ment.
func Derive(word, suffix string) Built {
	word = strings.ToLower(word)
	step := Step{RuleDerivation, fmt.Sprintf("%s ditambah akhiran -%s membentuk perkataan baru.", word, suffix)}
	consonantAndLe := strings.HasSuffix(word, endingLe) && consonantBefore(strings.TrimSuffix(word, letterE), "l")
	switch {
	case suffix == suffixLy && consonantAndLe:
		return Built{Word: strings.TrimSuffix(word, letterE) + letterY, Steps: []Step{step, {RuleSilentE,
			"Kata berakhir dengan konsonan dan -le: e ditukar kepada y (gentle, gently)."}}}
	case suffix == suffixLy && strings.HasSuffix(word, endingIc):
		return Built{Word: word + suffixAlly, Steps: []Step{step, {RuleDerivation,
			"Kata berakhir dengan -ic ditulis -ically (basic, basically)."}}}
	case consonantBefore(word, letterY) && syllables(word) > 1:
		return Built{Word: strings.TrimSuffix(word, letterY) + letterI + suffix, Steps: []Step{step, {RuleYToI,
			fmt.Sprintf("Konsonan diikuti y: y ditukar kepada i sebelum -%s.", suffix)}}}
	}
	return Built{Word: word + suffix, Steps: []Step{step}}
}

// isVowel says whether a letter is a, e, i, o or u.
func isVowel(letter string) bool { return letter != "" && strings.Contains(vowels, letter) }

// consonantBefore says whether a word ends in ending after a consonant (study, hero).
func consonantBefore(word, ending string) bool {
	stem, found := strings.CutSuffix(word, ending)
	return found && stem != "" && !isVowel(stem[len(stem)-1:])
}

// endsWithAny says whether a word ends with one of the endings.
func endsWithAny(word string, endings []string) bool {
	for _, ending := range endings {
		if strings.HasSuffix(word, ending) {
			return true
		}
	}
	return false
}
