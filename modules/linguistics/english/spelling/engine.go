package spelling

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"app/models"
	"app/modules/linguistics/engine"
	"app/modules/linguistics/english/morphology"
	"app/modules/linguistics/stem"
)

// The rules the engine checks, so that a teacher can check each and a learner can read why a word is written wrongly.
const (
	RuleMisspelling engine.Rule = "en.spelling.misspelling"
	RuleBritish     engine.Rule = "en.spelling.british"
	RuleInflection  engine.Rule = "en.spelling.inflection"
)

const (
	// shortestWord is the fewest letters of a word whose inflection the engine checks.
	shortestWord = 4
	// dominantShare is how many times more often the dictionary's meanings must use one root than the next, for a
	// misspelt form near both to be taken as a form of the first (studing: study, not stud).
	dominantShare = 5
	letterL       = "l"
)

// singleLSuffixes are the suffixes before which British English doubles a final l that American English keeps single.
var singleLSuffixes = []morphology.Form{morphology.FormPast, morphology.FormPresentParticiple}

// Engine is the English spelling engine, in British English. It finds the misspellings of its table, the American
// spellings MyKamus writes the British way (color, organize, traveled), the irregular words inflected by the rules
// (runned, childs), and the forms written against the rules of spelling (stoped, makeing, studing). A rule that rests
// on the dictionary's words flags only a word its meanings never use, whose root they do.
type Engine struct {
	stemmer *stem.Stemmer
}

// NewEngine is the engine over an English stemmer, whose counts say which words the dictionary's meanings use.
func NewEngine(stemmer *stem.Stemmer) *Engine { return &Engine{stemmer: stemmer} }

// Language is English.
func (*Engine) Language() models.Language { return models.LanguageEnglish }

// Name is engine.Spelling.
func (*Engine) Name() engine.Name { return engine.Spelling }

// mistake is a word written wrongly, with its right form and why.
type mistake struct {
	suggestion  string
	rule        engine.Rule
	explanation string
	confidence  engine.Confidence
}

// Analyze reads each word of the text and flags those written wrongly, with the right form and why.
func (english *Engine) Analyze(text string) engine.Result {
	result := engine.Result{Language: english.Language(), Engine: english.Name(), Text: text,
		Readings: []engine.Reading{}, Findings: []engine.Finding{}}
	for position, span := range engine.Words(text) {
		word := engine.TextOf(text, span)
		reading := engine.Reading{Span: span, Text: word, Features: map[engine.Feature]string{},
			Confidence: engine.Likely}
		if found := english.check(word, position == 0); found != nil {
			reading.Features[engine.FeatureMistake] = engine.HasMistake
			reading.Features[engine.FeatureSuggestion] = found.suggestion
			reading.Confidence = found.confidence
			result.Findings = append(result.Findings, engine.Finding{Span: span, Kind: engine.KindMistake,
				Rule: found.rule, Explanation: found.explanation, Suggestion: found.suggestion,
				Confidence: found.confidence})
		}
		result.Readings = append(result.Readings, reading)
	}
	return result
}

// check is the mistake of a word, if any. A word with a capital letter inside a sentence is a name, and only the
// tables are checked against it.
func (english *Engine) check(word string, first bool) *mistake {
	lower := strings.ToLower(word)
	if right := misspellings[lower]; right != "" {
		return &mistake{likeCase(word, right), RuleMisspelling, fmt.Sprintf("Ejaan yang betul ialah %s.", right),
			engine.Certain}
	}
	if right := americans[lower]; right != "" {
		return &mistake{likeCase(word, right), RuleBritish, fmt.Sprintf(
			"%s ialah ejaan Amerika; MyKamus memakai ejaan British yang lazim di Malaysia: %s.", lower, right),
			engine.Certain}
	}
	if right, found := english.singleL(lower); found {
		return &mistake{likeCase(word, right), RuleBritish, fmt.Sprintf(
			"%s ialah ejaan Amerika; ejaan British menggandakan l akhir selepas satu vokal: %s.", lower, right),
			engine.Certain}
	}
	head, _ := utf8.DecodeRuneInString(word)
	if (unicode.IsUpper(head) && !first) || english.stemmer.Count(lower) > 0 {
		return nil
	}
	if wrong, found := morphology.FindOverregular(lower); found {
		return &mistake{likeCase(word, wrong.Right), RuleInflection, wrong.Explanation, engine.Certain}
	}
	return english.checkInflection(word, lower)
}

// singleL is the British form of a word written the American way with one l (traveled, labeling), of a root the
// dictionary uses whose l British English doubles. A word another root writes so (paling, of pale) is right.
func (english *Engine) singleL(word string) (string, bool) {
	if english.writtenByARoot(word) {
		return "", false
	}
	for _, form := range singleLSuffixes {
		suffix := strings.TrimPrefix(morphology.Inflect("walk", form).Word, "walk")
		root, found := strings.CutSuffix(word, suffix)
		if !found || !strings.HasSuffix(root, letterL) || english.stemmer.Count(root) == 0 {
			continue
		}
		if right := morphology.Inflect(root, form).Word; right == root+letterL+suffix {
			return right, true
		}
	}
	return "", false
}

// inflectionSuffixes are the suffixes whose spelling rules the engine checks.
var inflectionSuffixes = []string{"ing", "ed", "es", "s", "est"}

// checkInflection finds a word the dictionary does not use, written as a form of a root it uses but one letter away
// from the form the rules write: stoped is stopped, makeing making, studing studying, traveled travelled. A word that
// is itself a form of some root the dictionary uses (planed, of plane) is right.
func (english *Engine) checkInflection(word, lower string) *mistake {
	if utf8.RuneCountInString(lower) < shortestWord || morphology.IsIrregularForm(lower) {
		return nil
	}
	type nearForm struct {
		built morphology.Built
		used  int
	}
	if english.writtenByARoot(lower) {
		return nil
	}
	var near []nearForm
	for _, root := range english.rootsOf(lower) {
		for _, form := range morphology.InflectedForms() {
			built := morphology.Inflect(root, form)
			if oneEditApart(built.Word, lower) && !slices.ContainsFunc(near, func(other nearForm) bool {
				return other.built.Word == built.Word
			}) {
				near = append(near, nearForm{built, english.stemmer.Count(root)})
			}
		}
	}
	slices.SortStableFunc(near, func(one, other nearForm) int { return other.used - one.used })
	if len(near) == 0 || (len(near) > 1 && near[0].used < dominantShare*near[1].used) {
		return nil
	}
	chosen := near[0].built
	explanation := fmt.Sprintf("Ejaan yang betul ialah %s.", chosen.Word)
	for _, step := range chosen.Steps {
		explanation += " " + step.Explanation
	}
	return &mistake{likeCase(word, chosen.Word), RuleInflection, explanation, engine.Likely}
}

// writtenByARoot says whether the rules write the word as a form of a root the dictionary uses.
func (english *Engine) writtenByARoot(word string) bool {
	for _, root := range english.rootsOf(word) {
		for _, form := range morphology.InflectedForms() {
			if morphology.Inflect(root, form).Writes(word) {
				return true
			}
		}
	}
	return false
}

// rootsOf are the roots the dictionary uses that a word may be a form of, however its spelling went: the suffix taken
// off, with an e, a y or a doubled letter put back or taken away.
func (english *Engine) rootsOf(word string) []string {
	var roots []string
	for _, suffix := range inflectionSuffixes {
		stem, found := strings.CutSuffix(word, suffix)
		if !found || stem == "" {
			continue
		}
		candidates := []string{stem, stem + "e", stem + "y", stem + stem[len(stem)-1:]}
		if last := len(stem) - 1; last > 0 && stem[last] == stem[last-1] {
			candidates = append(candidates, stem[:last])
		}
		if trimmed, found := strings.CutSuffix(stem, "i"); found {
			candidates = append(candidates, trimmed+"y")
		}
		for _, candidate := range candidates {
			if english.stemmer.Count(candidate) > 0 && !slices.Contains(roots, candidate) {
				roots = append(roots, candidate)
			}
		}
	}
	return roots
}

// oneEditApart says whether two words differ by one letter put in or taken out.
func oneEditApart(longer, shorter string) bool {
	if len(longer) < len(shorter) {
		longer, shorter = shorter, longer
	}
	if len(longer) != len(shorter)+1 {
		return false
	}
	for index := range shorter {
		if longer[index] != shorter[index] {
			return longer[index+1:] == shorter[index:]
		}
	}
	return true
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
