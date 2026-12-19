// Package engine is the contract every language engine of MyKamus keeps: the sarf, nahwu and balaghah of Arabic, and
// the morphology, syntax and spelling of Malay and English. Each engine reads a text and answers in the same shape, so
// the website, the app, the API and the exercises can use any engine without code of their own for it.
//
// An engine stands on its own: it works from its written rules and the data teachers have checked, never from a
// service on the internet. Every answer says which rule gave it and how sure it is, and an engine says it does not
// know rather than call a right word wrong. The full reference is files/1-strategi/ENJIN_BAHASA_MYKAMUS.md.
package engine

import (
	"unicode"

	"app/models"
)

// Engine reads a text of its language and says what it finds.
type Engine interface {
	// Language is the language the engine reads.
	Language() models.Language
	// Name is the science the engine works by.
	Name() Name
	// Analyze reads the text and answers: what each part is, and what is wrong in it.
	Analyze(text string) Result
}

// Name is the science an engine works by.
type Name string

const (
	// Sarf reads the form of an Arabic word: its root, pattern and conjugation.
	Sarf Name = "sarf"
	// Nahwu reads the place of each Arabic word in its sentence and its ending (i'rab).
	Nahwu Name = "nahwu"
	// Balaghah reads the style of an Arabic sentence: ma'ani, bayan and badi'.
	Balaghah Name = "balaghah"
	// Morphology reads how a Malay or English word is built: its root and affixes.
	Morphology Name = "morphology"
	// Syntax reads how a Malay or English sentence is put together.
	Syntax Name = "syntax"
	// Spelling checks how a Malay or English word is written.
	Spelling Name = "spelling"
)

// Confidence is how sure an engine is of one answer.
type Confidence string

const (
	// Certain is an answer a written rule gives with no other reading possible.
	Certain Confidence = "certain"
	// Likely is the best of several readings, or an answer from rules that weigh the evidence (a root the meanings
	// use); it is shown as likely, never as certain.
	Likely Confidence = "likely"
	// Unknown says the engine cannot tell; nothing is claimed.
	Unknown Confidence = "unknown"
)

// Confidences are all the ways an engine can be sure, the surest first.
func Confidences() []Confidence { return []Confidence{Certain, Likely, Unknown} }

// Feature is one thing a reading says about a part of the text: its root, its pattern, its case…
type Feature string

const (
	// FeatureRoot is the root a word is built on (Malay kata dasar, Arabic jadhr).
	FeatureRoot Feature = "root"
	// FeatureMistake marks, with HasMistake, a part an engine finds written wrongly; a gold set flags the parts a
	// teacher finds so, and evaluation.CheckFlags compares the two.
	FeatureMistake Feature = "mistake"
	// FeatureSuggestion is the right form of a part written wrongly, when the engine knows it.
	FeatureSuggestion Feature = "suggestion"
	// FeatureClass is the kind of word a part is in its sentence (Malay golongan kata): noun, verb, pronoun…
	FeatureClass Feature = "class"
	// FeatureVoice says whether a verb is active or passive.
	FeatureVoice Feature = "voice"
)

// HasMistake is the value of FeatureMistake.
const HasMistake = "mistake"

// Span is a part of the text, from the letter at Start up to the one before End, counted in characters (runes), so
// an Arabic letter with its marks counts each mark.
type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// Rule names a written rule of an engine, such as "ms.morphology.nasal": a finding says which rule gave it, so a
// teacher can check the rule and a learner can read it.
type Rule string

// Reading is what an engine reads one part of the text as.
type Reading struct {
	Span       Span               `json:"span"`
	Text       string             `json:"text"`
	Features   map[Feature]string `json:"features"`
	Confidence Confidence         `json:"confidence"`
}

// Kind is what a finding says about the text.
type Kind string

const (
	// KindMistake is a part written wrongly, with the right form when the engine knows it.
	KindMistake Kind = "mistake"
	// KindNote explains a part that is right, such as why a word takes the ending it does.
	KindNote Kind = "note"
)

// Finding is something an engine says about a part of the text, with the rule that gave it.
type Finding struct {
	Span Span `json:"span"`
	Kind Kind `json:"kind"`
	Rule Rule `json:"rule"`
	// Explanation says why, in Malay, as a teacher would.
	Explanation string `json:"explanation"`
	// Suggestion is the right form of the part; empty when the engine does not know it.
	Suggestion string     `json:"suggestion,omitempty"`
	Confidence Confidence `json:"confidence"`
}

// Result is an engine's answer about one text.
type Result struct {
	Language models.Language `json:"language"`
	Engine   Name            `json:"engine"`
	Text     string          `json:"text"`
	Readings []Reading       `json:"readings"`
	Findings []Finding       `json:"findings"`
}

// Mistakes are the findings that say a part is wrong.
func (result Result) Mistakes() []Finding {
	mistakes := []Finding{}
	for _, finding := range result.Findings {
		if finding.Kind == KindMistake {
			mistakes = append(mistakes, finding)
		}
	}
	return mistakes
}

// Words are the parts of a text that are words: letters, with the marks written on them and the hyphens inside a word
// (kanak-kanak), in the order they are written.
func Words(text string) []Span {
	characters := []rune(text)
	words := []Span{}
	start := -1
	for position, character := range characters {
		inWord := unicode.IsLetter(character) || unicode.IsMark(character) ||
			character == hyphen && start >= 0 && position+1 < len(characters) && unicode.IsLetter(characters[position+1])
		switch {
		case inWord && start < 0:
			start = position
		case !inWord && start >= 0:
			words = append(words, Span{Start: start, End: position})
			start = -1
		}
	}
	if start >= 0 {
		words = append(words, Span{Start: start, End: len(characters)})
	}
	return words
}

// hyphen joins the parts of one word: kanak-kanak, well-known.
const hyphen = '-'

// TextOf is the part of a text a span covers.
func TextOf(text string, span Span) string {
	return string([]rune(text)[span.Start:span.End])
}
