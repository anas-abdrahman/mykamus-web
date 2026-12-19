package syntax

import (
	"fmt"
	"slices"
	"strings"

	"app/modules/linguistics/engine"
	"app/modules/linguistics/english/morphology"
)

// The rules the engine checks, so that a teacher can check each and a learner can read why a sentence is wrong.
const (
	RuleAgreement  engine.Rule = "en.syntax.agreement"
	RuleArticle    engine.Rule = "en.syntax.article"
	RuleModal      engine.Rule = "en.syntax.modal"
	RuleModalTo    engine.Rule = "en.syntax.modal_to"
	RuleDo         engine.Rule = "en.syntax.do"
	RulePerfect    engine.Rule = "en.syntax.perfect"
	RuleComparison engine.Rule = "en.syntax.comparison"
)

// mistake is a run of words written wrongly, from first to last, with the right form of the first and why.
type mistake struct {
	first, last int
	suggestion  string
	rule        engine.Rule
	explanation string
	confidence  engine.Confidence
}

// check is the mistake that begins at a word, if any.
func (english *Engine) check(tokens []token, index int) *mistake {
	for _, rule := range []func([]token, int) *mistake{english.checkArticle, english.checkModalTo,
		english.checkComparison, english.checkAgreement, english.checkModal, english.checkDo, english.checkPerfect} {
		if found := rule(tokens, index); found != nil {
			return found
		}
	}
	return nil
}

// one is a mistake of a single word.
func one(index int, suggestion string, rule engine.Rule, confidence engine.Confidence, explanation string) *mistake {
	return &mistake{first: index, last: index, suggestion: suggestion, rule: rule, explanation: explanation,
		confidence: confidence}
}

// The sounds a or an goes before, as a learner reads them in Malay.
const (
	soundConsonant = "konsonan"
	soundVowel     = "vokal"
)

// checkArticle finds a or an before the wrong sound: an before a vowel sound (an apple, an hour), a before a
// consonant sound (a book, a university). A word whose sound its letters do not show (an x-ray, an FBI agent) is not
// checked.
func (*Engine) checkArticle(tokens []token, index int) *mistake {
	word := tokens[index]
	if word.lower != articleA && word.lower != articleAn || word.capitalised() && !word.clauseStart ||
		index+1 >= len(tokens) {
		return nil
	}
	next := tokens[index+1]
	if next.clauseStart || classOf(next) != "" || strings.ToUpper(next.text) == next.text ||
		strings.HasPrefix(next.lower, letterX) {
		return nil
	}
	right := ""
	switch first := string([]rune(next.lower)[:1]); {
	case hasPrefix(next.lower, consonantVowels):
		right = articleA
	case first == letterU:
		if hasPrefix(next.lower, vowelU) {
			right = articleAn
		}
	case strings.Contains(vowels, first), hasPrefix(next.lower, silentH):
		right = articleAn
	default:
		right = articleA
	}
	if right == "" || right == word.lower {
		return nil
	}
	sound := soundConsonant
	if right == articleAn {
		sound = soundVowel
	}
	return one(index, likeCase(word.text, right), RuleArticle, engine.Certain, fmt.Sprintf(
		"%s dipakai sebelum bunyi %s: %s %s.", right, sound, right, next.lower))
}

// checkAgreement finds a verb that does not agree with its subject pronoun: he go is he goes, they goes they go, they
// was they were, he don't he doesn't. A pronoun that may be an object (it, you) is read as the subject only at the
// start of a clause; one after an auxiliary (does he go), after and or nor that join it to another subject (he and
// she go), or after that (we ask that he go) is not checked.
func (english *Engine) checkAgreement(tokens []token, index int) *mistake {
	word := tokens[index]
	at := previous(tokens, index, skipAdverb)
	if at < 0 || tokens[at].subject == "" || tokens[at].verb != "" || tokens[at].shortened != "" ||
		word.subject != "" || clauseBetween(tokens, at, index) {
		return nil
	}
	pronoun := tokens[at]
	subject := subjects[pronoun.subject]
	if objectLikeSubjects[pronoun.lower] && !pronoun.clauseStart {
		return nil
	}
	if before := at - 1; before >= 0 && (tokens[before].verb != "" || joinsSubjects(tokens, before) ||
		mandative[tokens[before].lower]) {
		return nil
	}
	if right, agrees := agreementOf(word.lower, subject); agrees {
		if right == word.lower || subjunctive[word.lower] && subject != personOther {
			return nil
		}
		return one(index, likeCase(word.text, right), RuleAgreement, engine.Certain, fmt.Sprintf(
			"Subjek %s mengambil %s, bukan %s.", pronoun.lower, right, word.lower))
	}
	if word.verb != "" || semiModals[word.lower] {
		return nil
	}
	forms, isVerb := english.verbForms(word.lower)
	if !isVerb {
		return nil
	}
	root := english.morphology.Read(word.lower).Root
	switch {
	case subject == personThird && slices.Contains(forms, morphology.FormBase) &&
		!slices.Contains(forms, morphology.FormPast):
		right := morphology.Inflect(root, morphology.FormThirdPerson).Word
		return one(index, likeCase(word.text, right), RuleAgreement, engine.Likely, fmt.Sprintf(
			"Subjek %s (orang ketiga tunggal) mengambil kata kerja dengan -s dalam present simple: %s %s.",
			pronoun.lower, pronoun.lower, right))
	case subject != personThird && slices.Contains(forms, morphology.FormThirdPerson) &&
		!slices.Contains(forms, morphology.FormBase):
		if next := following(tokens, index, skipAdverb); next >= 0 {
			if _, nextIsVerb := english.verbForms(tokens[next].lower); nextIsVerb || tokens[next].verb != "" {
				return nil
			}
		}
		return one(index, likeCase(word.text, root), RuleAgreement, engine.Likely, fmt.Sprintf(
			"Subjek %s mengambil kata kerja dasar tanpa -s: %s %s.", pronoun.lower, pronoun.lower, root))
	}
	return nil
}

// joinsSubjects says whether a word is and, or or nor joining two subjects (he and she go), not two clauses: the
// clause before it holds no subject pronoun with a word after it (she goes to school and he has a book).
func joinsSubjects(tokens []token, index int) bool {
	if !joiningConjunctions[tokens[index].lower] {
		return false
	}
	for position := index - 1; position >= 0; position-- {
		if tokens[position].subject != "" && position+1 < index {
			return false
		}
		if tokens[position].clauseStart {
			break
		}
	}
	return true
}

// helperBefore is the position of the nearest auxiliary or modal before a word, past the adverbs, not, and a
// subject pronoun of a question (does he go), or -1.
func helperBefore(tokens []token, index int) int {
	at := previous(tokens, index, func(word token) bool {
		return skipAdverb(word) || word.subject != "" && word.verb == "" && word.shortened == ""
	})
	if at < 0 || tokens[at].verb == "" || clauseBetween(tokens, at, index) {
		return -1
	}
	return at
}

// clauseBetween says whether a new clause begins after one word and up to another: if I can, he goes.
func clauseBetween(tokens []token, from, to int) bool {
	for position := from + 1; position <= to; position++ {
		if tokens[position].clauseStart {
			return true
		}
	}
	return false
}

// baseOf is the base form of a verb written after a modal or do in another form, if it is in another.
func (english *Engine) baseOf(word string) (string, bool) {
	if helper, auxiliary := auxiliaries[word]; auxiliary {
		return helper.verb, word != helper.verb
	}
	forms, isVerb := english.verbForms(word)
	if !isVerb || slices.Contains(forms, morphology.FormBase) {
		return "", false
	}
	if !slices.Contains(forms, morphology.FormThirdPerson) && !slices.Contains(forms, morphology.FormPast) {
		return "", false
	}
	return english.morphology.Read(word).Root, true
}

// checkModal finds a verb after a modal not in its base form: can goes is can go, will went will go, must has must
// have.
func (english *Engine) checkModal(tokens []token, index int) *mistake {
	at := helperBefore(tokens, index)
	if at < 0 || !modals[tokens[at].verb] || english.isNoun(tokens, at) || tokens[at].verb == modalOught {
		return nil
	}
	base, wrong := english.baseOf(tokens[index].lower)
	if !wrong {
		return nil
	}
	return one(index, likeCase(tokens[index].text, base), RuleModal, engine.Certain, fmt.Sprintf(
		"Selepas kata kerja modal %s, kata kerja ditulis dalam bentuk dasar: %s %s.", tokens[at].verb,
		tokens[at].verb, base))
}

// checkModalTo finds to after a modal: must to go is must go. Ought to stays.
func (english *Engine) checkModalTo(tokens []token, index int) *mistake {
	word := tokens[index]
	if !modals[word.verb] || word.verb == modalOught || index+2 >= len(tokens) || tokens[index+1].lower != wordTo ||
		clauseBetween(tokens, index, index+2) || english.isNoun(tokens, index) {
		return nil
	}
	forms, isVerb := english.verbForms(tokens[index+2].lower)
	if !isVerb || !slices.Contains(forms, morphology.FormBase) {
		return nil
	}
	return &mistake{first: index, last: index + 1, suggestion: word.text, rule: RuleModalTo, confidence: engine.Certain,
		explanation: fmt.Sprintf("Kata kerja modal %s tidak diikuti to: %s %s.", word.verb, word.verb,
			tokens[index+2].lower)}
}

// checkDo finds a verb after do, does or did not in its base form: didn't went is didn't go, does he likes does he
// like.
func (english *Engine) checkDo(tokens []token, index int) *mistake {
	at := helperBefore(tokens, index)
	if at < 0 || auxiliaries[tokens[at].verb].verb != verbDo || english.isNoun(tokens, at) {
		return nil
	}
	if _, auxiliary := auxiliaries[tokens[index].lower]; auxiliary {
		return nil
	}
	base, wrong := english.baseOf(tokens[index].lower)
	if !wrong {
		return nil
	}
	return one(index, likeCase(tokens[index].text, base), RuleDo, engine.Likely, fmt.Sprintf(
		"Selepas %s, kata kerja ditulis dalam bentuk dasar, kerana %s sudah menunjukkan masa: %s %s.",
		tokens[at].verb, tokens[at].verb, tokens[at].lower, base))
}

// checkPerfect finds the past of an irregular verb after have where its past participle goes: has went is has gone,
// had ate had eaten.
func (english *Engine) checkPerfect(tokens []token, index int) *mistake {
	at := helperBefore(tokens, index)
	if at < 0 || auxiliaries[english.verbOf(tokens, at)].verb != verbHave {
		return nil
	}
	analysis := english.morphology.Read(tokens[index].lower)
	if !analysis.Irregular || !english.isVerb(analysis.Root) || !slices.Contains(analysis.Forms, morphology.FormPast) ||
		slices.Contains(analysis.Forms, morphology.FormPastParticiple) ||
		slices.Contains(analysis.Forms, morphology.FormBase) {
		return nil
	}
	right := morphology.Inflect(analysis.Root, morphology.FormPastParticiple).Word
	return one(index, likeCase(tokens[index].text, right), RulePerfect, engine.Certain, fmt.Sprintf(
		"Selepas have/has/had, kata kerja ditulis dalam bentuk past participle: %s ialah past bagi %s; past "+
			"participle ialah %s.", tokens[index].lower, analysis.Root, right))
}

// checkComparison finds more or most before a word that already compares: more better is better, most biggest
// biggest.
func (*Engine) checkComparison(tokens []token, index int) *mistake {
	word := tokens[index]
	if word.lower != comparisonMore && word.lower != comparisonMost || index+1 >= len(tokens) ||
		!compared[tokens[index+1].lower] || tokens[index+1].clauseStart {
		return nil
	}
	next := tokens[index+1]
	return &mistake{first: index, last: index + 1, suggestion: likeCase(word.text, next.lower), rule: RuleComparison,
		confidence: engine.Certain, explanation: fmt.Sprintf(
			"%s sudah dalam bentuk perbandingan; %s tidak perlu ditambah.", next.lower, word.lower)}
}

// compared are the comparatives and superlatives of the short adjectives and of the irregular ones.
var compared = func() map[string]bool {
	words := wordSet("better worse further farther best worst furthest farthest")
	for adjective := range shortAdjectives {
		comparison := morphology.Compare(adjective)
		for _, built := range []morphology.Built{comparison.Comparative, comparison.Superlative} {
			if !strings.Contains(built.Word, " ") {
				words[built.Word] = true
			}
		}
	}
	return words
}()
