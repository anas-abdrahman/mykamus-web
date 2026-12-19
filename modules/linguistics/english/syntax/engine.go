package syntax

import (
	"slices"
	"strings"

	"app/models"
	"app/modules/linguistics/engine"
	"app/modules/linguistics/english/morphology"
	"app/modules/linguistics/stem"
)

// Engine is the English syntax engine, in British English. It reads the kind of each word it can be sure of (the
// pronouns, determiners, prepositions, conjunctions, auxiliaries and modals, and the verbs of a verb group), the
// tense and voice of each verb group, and the grammar mistakes a learner makes: a verb that does not agree with its
// subject (he go), a or an before the wrong sound, a verb after a modal or do not in its base form (can goes, didn't
// went), the past for the past participle (has went), and a double comparison (more better). A verb is a word the
// irregular tables or the dictionary's meanings (to write) give as one.
type Engine struct {
	morphology *morphology.Engine
	verbs      map[string]bool
}

// NewEngine is the engine over an English stemmer, whose counts say which words the dictionary's meanings use, and
// the verbs those meanings give (to write).
func NewEngine(stemmer *stem.Stemmer, verbs map[string]bool) *Engine {
	return &Engine{morphology: morphology.NewEngine(stemmer), verbs: verbs}
}

// Language is English.
func (*Engine) Language() models.Language { return models.LanguageEnglish }

// Name is engine.Syntax.
func (*Engine) Name() engine.Name { return engine.Syntax }

// Analyze reads the words, verb groups and mistakes of a text.
func (english *Engine) Analyze(text string) engine.Result {
	tokens := tokensOf(text)
	result := engine.Result{Language: english.Language(), Engine: english.Name(), Text: text,
		Readings: make([]engine.Reading, len(tokens)), Findings: []engine.Finding{}}
	for index, word := range tokens {
		result.Readings[index] = engine.Reading{Span: word.span, Text: word.text, Features: map[engine.Feature]string{},
			Confidence: engine.Likely}
		if class := classOf(word); class != "" {
			result.Readings[index].Features[engine.FeatureClass] = string(class)
		}
	}
	for _, verbGroup := range english.groups(tokens) {
		english.readGroup(&result, tokens, verbGroup)
	}
	for index := 0; index < len(tokens); index++ {
		found := english.check(tokens, index)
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

// classOf is the kind of a word of the closed classes, or "" for a word whose kind its place in a verb group says.
func classOf(word token) Class {
	switch {
	case word.subject != "", objectPronouns[word.lower]:
		return ClassPronoun
	case modals[word.verb]:
		return ClassModal
	case word.verb != "":
		return ClassAuxiliary
	case word.lower == negationWord:
		return ClassNegation
	case determiners[word.lower]:
		return ClassDeterminer
	case prepositions[word.lower]:
		return ClassPreposition
	case conjunctions[word.lower]:
		return ClassConjunction
	case adverbs[word.lower]:
		return ClassAdverb
	}
	return ""
}

// group is a verb group: the positions of its auxiliaries, modals and main verb, without the adverbs and the subject
// between them; the words as the tenses read them; and the person of its subject, if a pronoun.
type group struct {
	positions []int
	words     []verbal
	subject   person
}

// readGroup gives each word of a verb group its kind, tense and voice, and notes the tense for a learner.
func (english *Engine) readGroup(result *engine.Result, tokens []token, verbGroup group) {
	tense, voice, found := tenseOf(verbGroup.words, verbGroup.subject)
	last := len(verbGroup.positions) - 1
	for index, position := range verbGroup.positions {
		features := result.Readings[position].Features
		if verbGroup.words[index].main || index == last && features[engine.FeatureClass] == string(ClassAuxiliary) {
			features[engine.FeatureClass] = string(ClassVerb)
		}
		if found {
			features[FeatureTense] = string(tense)
			features[engine.FeatureVoice] = string(voice)
		}
	}
	if !found {
		return
	}
	note := tenseNotes[tense]
	if voice == VoicePassive {
		note += " " + passiveNote
	}
	span := engine.Span{Start: tokens[verbGroup.positions[0]].span.Start,
		End: tokens[verbGroup.positions[last]].span.End}
	result.Findings = append(result.Findings, engine.Finding{Span: span, Kind: engine.KindNote, Explanation: note,
		Confidence: engine.Likely})
}

// groups are the verb groups of a sentence: each begins with an auxiliary or a modal, or with a verb after a subject
// pronoun, and goes on while each word may follow the one before (will have been writing).
func (english *Engine) groups(tokens []token) []group {
	var groups []group
	for index := 0; index < len(tokens); index++ {
		word := tokens[index]
		verb := english.verbOf(tokens, index)
		subjectAt := previous(tokens, index, skipAdverb)
		subject := person("")
		if subjectAt >= 0 && tokens[subjectAt].verb == "" && tokens[subjectAt].shortened == "" {
			subject = subjects[tokens[subjectAt].subject]
		}
		if word.subject != "" {
			subject = subjects[word.subject]
		}
		switch {
		case verb != "" && !english.isNoun(tokens, index):
			verbGroup := english.extend(tokens, index, group{positions: []int{index},
				words: []verbal{{word: verb}}, subject: subject})
			groups = append(groups, verbGroup)
			index = verbGroup.positions[len(verbGroup.positions)-1]
		case subject != "" && subjectAt >= 0 && tokens[subjectAt].subject != "":
			if forms, isVerb := english.verbForms(word.lower); isVerb {
				groups = append(groups, group{positions: []int{index},
					words: []verbal{{word: word.lower, forms: forms, main: true}}, subject: subject})
			}
		}
	}
	return groups
}

// extend adds to a verb group the words that may follow its last: be or have after a modal, been after have, being
// after be, and the main verb in the form the last asks for (base after a modal or do, past participle after have,
// -ing or past participle after be). A subject pronoun after the first word is skipped, as in a question (have you
// written).
func (english *Engine) extend(tokens []token, start int, verbGroup group) group {
	for index := start + 1; index < len(tokens); index++ {
		word := tokens[index]
		last := verbGroup.words[len(verbGroup.words)-1].word
		helping := auxiliaries[last].verb
		if modals[last] {
			helping = helpingModal
		}
		switch {
		case skipAdverb(word):
			continue
		case word.subject != "" && word.verb == "" && len(verbGroup.words) == 1:
			if verbGroup.subject == "" {
				verbGroup.subject = subjects[word.subject]
			}
			continue
		case helping == helpingModal && (word.lower == verbBe || word.lower == verbHave),
			helping == verbHave && word.lower == formBeen, helping == verbBe && word.lower == formBeing:
			verbGroup.positions = append(verbGroup.positions, index)
			verbGroup.words = append(verbGroup.words, verbal{word: word.lower})
			continue
		}
		if forms, isVerb := english.verbForms(word.lower); isVerb && followsHelping(helping, forms) {
			verbGroup.positions = append(verbGroup.positions, index)
			verbGroup.words = append(verbGroup.words, verbal{word: word.lower, forms: forms, main: true})
		}
		break
	}
	return verbGroup
}

// followsHelping says whether a verb in its forms may follow a helping verb.
func followsHelping(helping string, forms []morphology.Form) bool {
	switch helping {
	case helpingModal, verbDo:
		return slices.Contains(forms, morphology.FormBase)
	case verbHave:
		return slices.Contains(forms, morphology.FormPastParticiple)
	case verbBe:
		return slices.Contains(forms, morphology.FormPresentParticiple) ||
			slices.Contains(forms, morphology.FormPastParticiple)
	}
	return false
}

// verbOf is the auxiliary or modal a word is, with a pronoun's 's and 'd read from the next word: he's been is has,
// he's going is; I'd gone is had, I'd go would.
func (english *Engine) verbOf(tokens []token, index int) string {
	word := tokens[index]
	if word.shortened == "" {
		return word.verb
	}
	next := following(tokens, index, skipAdverb)
	nextWord := ""
	var forms []morphology.Form
	if next >= 0 {
		nextWord = tokens[next].lower
		forms, _ = english.verbForms(nextWord)
	}
	switch {
	case word.shortened == endingIsOrHas && (nextWord == formBeen || nextWord == formGot):
		return formHas
	case word.shortened == endingIsOrHas:
		return formIs
	case nextWord == formBeen || nextWord == wordBetter ||
		slices.Contains(forms, morphology.FormPastParticiple) && !slices.Contains(forms, morphology.FormBase):
		return formHad
	}
	return modalWould
}

// isNoun says whether a modal or a form of do is used as a noun: the will, a can, the does.
func (*Engine) isNoun(tokens []token, index int) bool {
	before := previous(tokens, index, func(token) bool { return false })
	if before < 0 || tokens[index].subject != "" {
		return false
	}
	return determiners[tokens[before].lower] || prepositions[tokens[before].lower] ||
		tokens[index].capitalised() && !tokens[index].clauseStart
}

// verbForms are the forms of a word whose root is a verb: one of the irregular tables, or one the dictionary's
// meanings give. The auxiliaries, modals and the other closed classes are not read here (to and fro is no verb).
func (english *Engine) verbForms(word string) ([]morphology.Form, bool) {
	if _, auxiliary := auxiliaries[word]; auxiliary || modals[word] || word == "" || subjects[word] != "" ||
		classOf(token{lower: word}) != "" {
		return nil, false
	}
	analysis := english.morphology.Read(word)
	if !analysis.Explained || !english.isVerb(analysis.Root) {
		return nil, false
	}
	return analysis.Forms, true
}

// isVerb says whether a root is a verb.
func (english *Engine) isVerb(root string) bool {
	return morphology.IsIrregularVerb(root) || english.verbs[strings.ToLower(root)]
}

// skipAdverb says whether a word may stand between the words of a verb group: an adverb or not.
func skipAdverb(word token) bool { return adverbs[word.lower] || word.lower == negationWord }

// previous is the position of the nearest word before one that is not skipped, or -1.
func previous(tokens []token, index int, skip func(token) bool) int {
	for position := index - 1; position >= 0; position-- {
		if !skip(tokens[position]) {
			return position
		}
	}
	return -1
}

// following is the position of the nearest word after one that is not skipped, or -1.
func following(tokens []token, index int, skip func(token) bool) int {
	for position := index + 1; position < len(tokens); position++ {
		if !skip(tokens[position]) {
			return position
		}
	}
	return -1
}
