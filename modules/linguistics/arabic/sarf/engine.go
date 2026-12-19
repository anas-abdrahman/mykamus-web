package sarf

import (
	"errors"
	"strconv"
	"strings"
	"unicode/utf8"

	"app/models"
	"app/modules/linguistics/engine"
)

// The features a sarf reading gives besides its root (engine.FeatureRoot). The forms of the past, present and
// imperative are written one after the other with a space, in the order of Persons.
const (
	FeatureForm              engine.Feature = "form"
	FeatureCategory          engine.Feature = "category"
	FeatureBab               engine.Feature = "bab"
	FeatureKind              engine.Feature = "kind"
	FeaturePattern           engine.Feature = "pattern"
	FeaturePast              engine.Feature = "past"
	FeaturePresent           engine.Feature = "present"
	FeatureImperative        engine.Feature = "imperative"
	FeatureActiveParticiple  engine.Feature = "active_participle"
	FeaturePassiveParticiple engine.Feature = "passive_participle"
	FeatureVerbalNoun        engine.Feature = "verbal_noun"
)

// RuleRefused is the rule of a note that the rules of sarf refuse a verb, with the reason.
const RuleRefused engine.Rule = "ar.sarf.refused"

// Engine reads an Arabic verb as a dictionary writes it (كَتَبَ - يَكْتُبُ، اِسْتَخْرَجَ) by the rules of sarf: its root,
// form, bab and conjugation. A verb is read only when the rules write it exactly as the text does, so every reading
// is certain; a verb the rules cannot write is refused with a note that says why.
type Engine struct{}

// Language is Arabic.
func (Engine) Language() models.Language { return models.LanguageArabic }

// Name is engine.Sarf.
func (Engine) Name() engine.Name { return engine.Sarf }

// Analyze reads the text as one verb.
func (sarfEngine Engine) Analyze(text string) engine.Result {
	result := engine.Result{Language: sarfEngine.Language(), Engine: sarfEngine.Name(), Text: text,
		Readings: []engine.Reading{}, Findings: []engine.Finding{}}
	whole := engine.Span{Start: 0, End: utf8.RuneCountInString(text)}
	verb, verbText, err := ParsePhrase(strings.TrimSpace(text))
	if err == nil {
		var table Table
		if table, err = Conjugate(verb); err == nil {
			result.Readings = append(result.Readings, engine.Reading{Span: spanOf(text, verbText, whole), Text: verbText,
				Features: features(table), Confidence: engine.Certain})
			return result
		}
	}
	var refusal Refusal
	if errors.As(err, &refusal) {
		result.Findings = append(result.Findings, engine.Finding{Span: whole, Kind: engine.KindNote, Rule: RuleRefused,
			Explanation: refusal.Reason, Confidence: engine.Certain})
	}
	return result
}

// features are what a conjugated table says about its verb.
func features(table Table) map[engine.Feature]string {
	return map[engine.Feature]string{
		engine.FeatureRoot:       table.Root,
		FeatureForm:              strconv.Itoa(table.Form),
		FeatureCategory:          table.Category,
		FeatureBab:               table.Bab,
		FeatureKind:              table.Kind,
		FeaturePattern:           table.Pattern,
		FeaturePast:              cellTexts(table.Past),
		FeaturePresent:           cellTexts(table.Present),
		FeatureImperative:        cellTexts(table.Imperative),
		FeatureActiveParticiple:  table.Active,
		FeaturePassiveParticiple: table.Passive,
		FeatureVerbalNoun:        table.Noun,
	}
}

// cellTexts writes the forms of a row one after the other, with a space between them.
func cellTexts(cells []Cell) string {
	forms := make([]string, len(cells))
	for index, cell := range cells {
		forms[index] = cell.Text
	}
	return strings.Join(forms, " ")
}

// spanOf is where the verb is written in the text, or the whole text when the verb was read from it rewritten (its
// brackets taken out).
func spanOf(text, verbText string, whole engine.Span) engine.Span {
	byteStart := strings.Index(text, verbText)
	if byteStart < 0 {
		return whole
	}
	start := utf8.RuneCountInString(text[:byteStart])
	return engine.Span{Start: start, End: start + utf8.RuneCountInString(verbText)}
}
