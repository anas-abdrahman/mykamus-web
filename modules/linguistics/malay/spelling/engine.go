package spelling

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"app/models"
	"app/modules/linguistics/engine"
	"app/modules/linguistics/malay/morphology"
	"app/modules/linguistics/stem"
)

// The rules the engine checks, so that a teacher can check each and a learner can read why a word is written wrongly.
const (
	RuleCommon   engine.Rule = "ms.spelling.common"
	RulePlace    engine.Rule = "ms.spelling.place"
	RulePassive  engine.Rule = "ms.spelling.passive"
	RuleParticle engine.Rule = "ms.spelling.particle"
	RulePun      engine.Rule = "ms.spelling.pun"
	RuleAffix    engine.Rule = "ms.spelling.affix"
)

const (
	shortestRootLen = 3
	// typoShare is how many times more often the dictionary's meanings must use the right form than a wrong one it
	// also uses, for the wrong one to be a slip of the dictionary (berkerja 4 times, bekerja 74) and still flagged.
	typoShare = 10
)

// Engine is the Malay spelling engine. It finds words written against the rules of Malay spelling and gives the right
// form: a preposition joined to its place (disini), a passive prefix written apart (di tulis), a particle written
// apart (apa kah), a prefix that keeps a letter it swallows (mentulis), and the common mistakes of its table. A rule
// that rests on the dictionary's words (what is a word, what is a verb) only flags what the dictionary's meanings
// show; a table's rule is certain.
type Engine struct {
	stemmer    *stem.Stemmer
	morphology *morphology.Engine
}

// NewEngine is the engine over a Malay stemmer, whose counts say which words the dictionary's meanings use.
func NewEngine(stemmer *stem.Stemmer) *Engine {
	return &Engine{stemmer: stemmer, morphology: morphology.NewEngine(stemmer)}
}

// Language is Malay.
func (*Engine) Language() models.Language { return models.LanguageMalay }

// Name is engine.Spelling.
func (*Engine) Name() engine.Name { return engine.Spelling }

// token is a word of the text, as written and in lower case.
type token struct {
	span        engine.Span
	text, lower string
}

// mistake is a run of words written wrongly, from first to last, with their right form.
type mistake struct {
	first, last int
	suggestion  string
	rule        engine.Rule
	explanation string
	confidence  engine.Confidence
}

// Analyze reads each word of the text and flags those written wrongly, with the right form and why.
func (malay *Engine) Analyze(text string) engine.Result {
	tokens := tokensOf(text)
	result := engine.Result{Language: malay.Language(), Engine: malay.Name(), Text: text,
		Readings: make([]engine.Reading, len(tokens)), Findings: []engine.Finding{}}
	for index, word := range tokens {
		result.Readings[index] = engine.Reading{Span: word.span, Text: word.text, Features: map[engine.Feature]string{},
			Confidence: engine.Likely}
	}
	for index := 0; index < len(tokens); index++ {
		found := malay.check(tokens, index)
		if found == nil {
			continue
		}
		span := engine.Span{Start: tokens[found.first].span.Start, End: tokens[found.last].span.End}
		for position := found.first; position <= found.last; position++ {
			result.Readings[position].Features[engine.FeatureMistake] = engine.HasMistake
			result.Readings[position].Confidence = found.confidence
		}
		result.Readings[found.first].Features[engine.FeatureSuggestion] = found.suggestion
		result.Findings = append(result.Findings, engine.Finding{Span: span, Kind: engine.KindMistake, Rule: found.rule,
			Explanation: found.explanation, Suggestion: found.suggestion, Confidence: found.confidence})
		index = found.last
	}
	return result
}

// check is the mistake that begins at a word, if any: those of two words first.
func (malay *Engine) check(tokens []token, index int) *mistake {
	word := tokens[index]
	if index+1 < len(tokens) {
		if found := malay.checkPair(word, tokens[index+1]); found != nil {
			found.first, found.last = index, index+1
			return found
		}
	}
	if found := malay.checkWord(word); found != nil {
		found.first, found.last = index, index
		return found
	}
	return nil
}

func (malay *Engine) checkPair(word, next token) *mistake {
	pair := word.lower + " " + next.lower
	switch {
	case commonMistakes[pair] != "":
		return &mistake{suggestion: likeCase(word.text, commonMistakes[pair]), rule: RuleCommon,
			explanation: fmt.Sprintf("Ejaan baku ialah %s.", commonMistakes[pair]), confidence: engine.Certain}
	case boundParticles[next.lower]:
		return &mistake{suggestion: word.text + next.lower, rule: RuleParticle, confidence: engine.Certain,
			explanation: fmt.Sprintf("Partikel -%s ditulis rapat dengan perkataan sebelumnya.", next.lower)}
	case next.lower == particlePun && joinedPun[word.lower+particlePun]:
		return &mistake{suggestion: word.text + particlePun, rule: RulePun, confidence: engine.Certain,
			explanation: fmt.Sprintf("%s ialah kata hubung; pun ditulis rapat dengannya.", word.lower+particlePun)}
	case word.lower == prepositionDi && !places[next.lower] && malay.isPassive(next.lower):
		active := morphology.Build(next.lower, morphology.Affixes{Prefix: morphology.PrefixMeN}).Word
		return &mistake{suggestion: word.text + next.lower, rule: RulePassive, confidence: engine.Likely,
			explanation: fmt.Sprintf(
				"di- di sini ialah awalan kata kerja pasif (%s, bandingkan %s), jadi ditulis rapat.",
				prepositionDi+next.lower, active)}
	}
	return nil
}

// isPassive says whether di joined to a word makes a passive verb the dictionary's meanings use, whose active form in
// meN- they use at least as often as the word alone, so that the word is mostly a verb: di tulis is ditulis (menulis
// 53, tulis 30), but di rumah and di gudang (menggudang 1, gudang 34) stay apart.
func (malay *Engine) isPassive(word string) bool {
	active := malay.stemmer.Count(morphology.Build(word, morphology.Affixes{Prefix: morphology.PrefixMeN}).Word)
	return malay.stemmer.Count(prepositionDi+word) > 0 && active > 0 && active >= malay.stemmer.Count(word)
}

func (malay *Engine) checkWord(word token) *mistake {
	if right := commonMistakes[word.lower]; right != "" {
		return &mistake{suggestion: likeCase(word.text, right), rule: RuleCommon, confidence: engine.Certain,
			explanation: fmt.Sprintf("Ejaan baku ialah %s.", right)}
	}
	for _, preposition := range []string{prepositionDi, prepositionKe} {
		place, joined := strings.CutPrefix(word.lower, preposition)
		if joined && places[place] && !(preposition == prepositionKe && notAfterKe[place]) {
			return &mistake{suggestion: likeCase(word.text, preposition+" "+place), rule: RulePlace,
				confidence: engine.Certain, explanation: fmt.Sprintf(
					"%s di sini ialah kata sendi nama, jadi ditulis terpisah daripada kata tempat: %s %s.",
					preposition, preposition, place)}
		}
	}
	if strings.ContainsRune(word.lower, '-') {
		return nil
	}
	if found := malay.checkAffix(word); found != nil {
		return found
	}
	if malay.stemmer.Count(word.lower) > 0 {
		return nil
	}
	if base, joined := strings.CutSuffix(word.lower, particlePun); joined && !joinedPun[word.lower] &&
		malay.stemmer.Count(base) > 0 {
		return &mistake{suggestion: likeCase(word.text, base+" "+particlePun), rule: RulePun,
			confidence: engine.Likely, explanation: fmt.Sprintf(
				"pun selepas %s ditulis terpisah; hanya kata hubung seperti walaupun ditulis rapat.", base)}
	}
	return nil
}

// writtenPrefix is how a prefix may be written at the front of a word, and the suffixes it goes with.
type writtenPrefix struct {
	written  string
	prefix   morphology.Prefix
	suffixes []morphology.Suffix
}

// writtenPrefixes are the prefixes whose writing depends on the root: meN- and peN- swallow p, t, k and s, and ber-,
// ter- and per- lose their r before some roots (bekerja).
var writtenPrefixes = func() []writtenPrefix {
	verb := []morphology.Suffix{morphology.NoSuffix, morphology.SuffixKan, morphology.SuffixI}
	noun := []morphology.Suffix{morphology.NoSuffix, morphology.SuffixAn}
	return []writtenPrefix{
		{"meng", morphology.PrefixMeN, verb}, {"meny", morphology.PrefixMeN, verb}, {"mem", morphology.PrefixMeN, verb},
		{"men", morphology.PrefixMeN, verb}, {"peng", morphology.PrefixPeN, noun}, {"peny", morphology.PrefixPeN, noun},
		{"pem", morphology.PrefixPeN, noun}, {"pen", morphology.PrefixPeN, noun},
		{"ber", morphology.PrefixBer, []morphology.Suffix{morphology.NoSuffix}},
		{"ter", morphology.PrefixTer, []morphology.Suffix{morphology.NoSuffix}},
		{"per", morphology.PrefixPer, noun},
	}
}()

// checkAffix finds a word made of a prefix and a root the dictionary uses, written otherwise than the rules of the
// prefix write it, when the dictionary's meanings use the right form, and the word itself never or far less often
// (typoShare): mentulis is menulis, pentulis penulis, berkerja bekerja. A word the rules build from the root the
// stemmer finds is right, though another root would read it as a slip: menyangkut is meN- sangkut, not angkut.
func (malay *Engine) checkAffix(word token) *mistake {
	used := malay.stemmer.Count(word.lower)
	if used > 0 && malay.morphology.Read(word.lower).Explained {
		return nil
	}
	for _, written := range writtenPrefixes {
		rest, found := strings.CutPrefix(word.lower, written.written)
		if !found {
			continue
		}
		for _, suffix := range written.suffixes {
			root, found := strings.CutSuffix(rest, strings.TrimPrefix(string(suffix), "-"))
			if !found || utf8.RuneCountInString(root) < shortestRootLen || malay.stemmer.Count(root) == 0 {
				continue
			}
			built := morphology.Build(root, morphology.Affixes{Prefix: written.prefix, Suffix: suffix})
			right := malay.stemmer.Count(built.Word)
			if built.Word == word.lower || right == 0 || right < typoShare*used {
				continue
			}
			explanation := fmt.Sprintf("%s ialah %s %s; ejaannya %s.", word.lower, written.prefix,
				strings.TrimSpace(root+" "+string(suffix)), built.Word)
			for _, step := range built.Steps {
				explanation += " " + step.Explanation
			}
			return &mistake{suggestion: likeCase(word.text, built.Word), rule: RuleAffix, confidence: engine.Likely,
				explanation: explanation}
		}
	}
	return nil
}

// tokensOf are the words of a text.
func tokensOf(text string) []token {
	spans := engine.Words(text)
	tokens := make([]token, len(spans))
	for index, span := range spans {
		written := engine.TextOf(text, span)
		tokens[index] = token{span: span, text: written, lower: strings.ToLower(written)}
	}
	return tokens
}

// likeCase writes a suggestion with a capital first letter when the word written had one.
func likeCase(written, suggestion string) string {
	first, _ := utf8.DecodeRuneInString(written)
	if !unicode.IsUpper(first) {
		return suggestion
	}
	head, size := utf8.DecodeRuneInString(suggestion)
	return string(unicode.ToUpper(head)) + suggestion[size:]
}
