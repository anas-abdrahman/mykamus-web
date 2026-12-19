package morphology

import (
	"fmt"
	"slices"
	"strings"

	"app/models"
	"app/modules/linguistics/engine"
	"app/modules/linguistics/stem"
)

// The features an English reading gives besides its root (engine.FeatureRoot, the word it is a form of).
const (
	// FeatureForm names the forms the word is, joined by formSeparator when it is several (walked is past and past
	// participle).
	FeatureForm engine.Feature = "form"
	// FeatureSuffix is the suffix of a derived word (-ness of kindness).
	FeatureSuffix engine.Feature = "suffix"
)

const (
	formSeparator = "/"
	suffixMark    = "-"
	// shortestRoot is the fewest letters of a root the engine finds by its own rules (go of goes).
	shortestRoot = 2
)

// Analysis is how an English word is built: the word it is a form of, which forms, and why it is written so.
type Analysis struct {
	Root   string
	Forms  []Form
	Suffix string
	Steps  []Step
	// Irregular says the forms come from the tables of irregular words, not from the rules.
	Irregular bool
	// Explained is false when the rules do not write the word from its root.
	Explained bool
}

// Engine is the English morphology engine. It reads the root of each word from the tables of irregular words, or as
// the dictionary's meanings show it, then finds the forms that write the word from that root by the rules of Inflect
// and Derive, so that every analysis it gives is one it can also make.
type Engine struct {
	stemmer *stem.Stemmer
}

// NewEngine is the engine over an English stemmer, made by NewStemmer.
func NewEngine(stemmer *stem.Stemmer) *Engine { return &Engine{stemmer: stemmer} }

// Language is English.
func (*Engine) Language() models.Language { return models.LanguageEnglish }

// Name is engine.Morphology.
func (*Engine) Name() engine.Name { return engine.Morphology }

// Analyze reads how each word of the text is built, and explains it in notes.
func (english *Engine) Analyze(text string) engine.Result {
	result := engine.Result{Language: english.Language(), Engine: english.Name(), Text: text,
		Readings: []engine.Reading{}, Findings: []engine.Finding{}}
	for _, span := range engine.Words(text) {
		word := engine.TextOf(text, span)
		analysis := english.Read(word)
		confidence := engine.Likely
		switch {
		case !analysis.Explained:
			confidence = engine.Unknown
		case analysis.Irregular && !standalone[strings.ToLower(word)]:
			confidence = engine.Certain
		}
		result.Readings = append(result.Readings, engine.Reading{Span: span, Text: word,
			Features: analysis.features(), Confidence: confidence})
		for _, step := range analysis.Steps {
			result.Findings = append(result.Findings, engine.Finding{Span: span, Kind: engine.KindNote, Rule: step.Rule,
				Explanation: step.Explanation, Confidence: confidence})
		}
	}
	return result
}

// Root is the root a search takes a word to: ran is run, children is child, stopped is stop. A form that is also a
// word of its own (left, saw, data) and the forms of be, have and do stay as they are.
func (english *Engine) Root(word string) string {
	word = strings.ToLower(word)
	if standalone[word] {
		return word
	}
	return english.Read(word).Root
}

// Read reads how one word is built.
func (english *Engine) Read(word string) Analysis {
	word = strings.ToLower(word)
	if analysis, irregular := readIrregular(word); irregular {
		return analysis
	}
	root := english.stemmer.Stem(word)
	if root == word {
		root = english.ruledRoot(word)
	}
	if root == word {
		return Analysis{Root: word, Forms: []Form{FormBase}, Explained: true}
	}
	if forms, steps := formsOf(root, word); len(forms) > 0 {
		return Analysis{Root: root, Forms: forms, Steps: steps, Explained: true}
	}
	for _, suffix := range DerivationalSuffixes() {
		if built := Derive(root, suffix); built.Writes(word) {
			return Analysis{Root: root, Forms: []Form{FormDerived}, Suffix: suffixMark + suffix, Steps: built.Steps,
				Explained: true}
		}
	}
	return Analysis{Root: root, Explained: false, Steps: []Step{{RuleUnexplained,
		fmt.Sprintf("Kata dasar %s dijumpai, tetapi bentuk %s belum dapat dihuraikan oleh kaedah.", root, word)}}}
}

// formsOf are the forms of root that the rules write as word, with the rules of the first.
func formsOf(root, word string) ([]Form, []Step) {
	var forms []Form
	var steps []Step
	for _, form := range InflectedForms() {
		if built := Inflect(root, form); built.Writes(word) {
			if forms == nil {
				steps = built.Steps
			}
			forms = append(forms, form)
		}
	}
	return forms, steps
}

// ruledRoot is the root of a word the stemmer's suffixes cannot reach, found by undoing the rules of spelling
// (stopped is stop, studied is study, knives is knife, happily is happy, goes is go): the root the meanings use most
// of those the rules write back as the word. The word itself when there is none. A comparative in -er is not read:
// without the kind of word, bigger and runner cannot be told apart.
func (english *Engine) ruledRoot(word string) string {
	best, bestCount := word, 0
	for _, candidate := range undone(word) {
		count := english.stemmer.Count(candidate)
		if len(candidate) < shortestRoot || count <= bestCount || !writes(candidate, word) {
			continue
		}
		best, bestCount = candidate, count
	}
	return best
}

// writes says whether the rules write word from root, as a form other than the comparative alone, or as a word
// derived from it.
func writes(root, word string) bool {
	if forms, _ := formsOf(root, word); len(forms) > 0 && !onlyComparative(forms) {
		return true
	}
	for _, suffix := range DerivationalSuffixes() {
		if Derive(root, suffix).Writes(word) {
			return true
		}
	}
	return false
}

// onlyComparative says whether the forms are the comparative alone.
func onlyComparative(forms []Form) bool { return len(forms) == 1 && forms[0] == FormComparative }

// undoing is an ending the rules of spelling write, and what it stands for at the end of the root. A plain suffix,
// which the stemmer already tried, is undone only for the roots of irregular verbs (goes, does), too short for the
// stemmer; for others the stemmer's judgement stands (news is not new, meaning is not mean). Its doubled consonant
// made single is a change of spelling the stemmer cannot undo, so it is always tried (stopped, swimming).
type undoing struct {
	ending, root string
	plain        bool
}

var undoings = []undoing{
	{"ies", letterY, false}, {"ied", letterY, false}, {"iest", letterY, false}, {"ying", endingIe, false},
	{"cked", endingIc[1:], false}, {"cking", endingIc[1:], false}, {suffixVes, "f", false},
	{suffixVes, "fe", false}, {"ily", letterY, false}, {"iness", letterY, false}, {"iment", letterY, false},
	{"ically", endingIc, false}, {suffixLy, endingLe, false}, {suffixEst, "", false}, {"st", "", false},
	{suffixEd, "", true}, {suffixIng, "", true}, {suffixEs, "", true}, {suffixS, "", true},
}

// undone are the roots a word may come from by the rules of spelling: a doubled consonant made single (stopped), a
// letter changed back (studied, knives), a final e put back (largest, gently).
func undone(word string) []string {
	var roots []string
	for _, undoing := range undoings {
		stem, found := strings.CutSuffix(word, undoing.ending)
		if !found || stem == "" {
			continue
		}
		if root := stem + undoing.root; !undoing.plain || IsIrregularVerb(root) {
			roots = append(roots, root)
		}
		if last := len(stem) - 1; last > 0 && stem[last] == stem[last-1] && !isVowel(stem[last:]) {
			roots = append(roots, stem[:last])
		}
	}
	return roots
}

// IsIrregularVerb says whether a word is the root of an irregular verb (go, write), which the syntax engine reads as
// a verb.
func IsIrregularVerb(word string) bool {
	_, found := irregularVerbs[word]
	return found
}

// irregularReading is a word of the irregular tables: the word it is a form of, and which form.
type irregularReading struct {
	root string
	form Form
}

// irregularReadings are the irregular words, each with every word and form it may be, in the order of the tables.
var irregularReadings = readIrregularForms()

func readIrregularForms() map[string][]irregularReading {
	readings := map[string][]irregularReading{}
	add := func(table string, forms ...Form) {
		for line := range strings.Lines(table) {
			fields := strings.Fields(line)
			for index, form := range forms {
				if index+1 >= len(fields) {
					break
				}
				for _, written := range strings.Split(fields[index+1], alternative) {
					readings[written] = append(readings[written], irregularReading{fields[0], form})
				}
			}
		}
	}
	add(irregularVerbTable, FormPast, FormPastParticiple)
	add(irregularNounTable, FormPlural)
	add(irregularAdjectiveTable, FormComparative, FormSuperlative)
	for verb, present := range irregularPresents {
		readings[present] = append(readings[present], irregularReading{verb, FormThirdPerson})
	}
	return readings
}

// readIrregular reads a word of the irregular tables. A word that is itself the root of a table (read, cut, sheep)
// is read as that root, its base first.
func readIrregular(word string) (Analysis, bool) {
	readings := irregularReadings[word]
	if len(readings) == 0 {
		return Analysis{}, false
	}
	root := readings[0].root
	if isIrregularRoot(word) {
		root = word
	}
	analysis := Analysis{Root: root, Irregular: true, Explained: true}
	if root == word {
		analysis.Forms = []Form{FormBase}
	}
	for _, reading := range readings {
		if reading.root == root && !slices.Contains(analysis.Forms, reading.form) {
			analysis.Forms = append(analysis.Forms, reading.form)
		}
	}
	names := make([]string, len(analysis.Forms))
	for index, form := range analysis.Forms {
		names[index] = formNames[form]
	}
	analysis.Steps = []Step{{RuleIrregular, fmt.Sprintf("%s ialah bentuk tidak sekata bagi %s: %s.", word, root,
		strings.Join(names, ", "))}}
	return analysis, true
}

// isIrregularRoot says whether a word is the root of one of the irregular tables.
func isIrregularRoot(word string) bool {
	_, verb := irregularVerbs[word]
	_, noun := irregularNouns[word]
	_, adjective := irregularAdjectives[word]
	return verb || noun || adjective
}

// formNames are the names of the forms as a learner reads them.
var formNames = map[Form]string{
	FormBase: "bentuk dasar", FormThirdPerson: "present bagi he, she dan it", FormPast: "past",
	FormPastParticiple: "past participle", FormPresentParticiple: "present participle", FormPlural: "jamak (plural)",
	FormComparative: "comparative", FormSuperlative: "superlative", FormDerived: "kata terbitan",
}

// features are what an analysis says about its word, leaving out what it does not know.
func (analysis Analysis) features() map[engine.Feature]string {
	features := map[engine.Feature]string{engine.FeatureRoot: analysis.Root}
	if len(analysis.Forms) > 0 {
		names := make([]string, len(analysis.Forms))
		for index, form := range analysis.Forms {
			names[index] = string(form)
		}
		features[FeatureForm] = strings.Join(names, formSeparator)
	}
	if analysis.Suffix != "" {
		features[FeatureSuffix] = analysis.Suffix
	}
	return features
}
