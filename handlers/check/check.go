// Package check reads a learner's own sentence with the language engines: the spelling and syntax of Malay and
// English, and the nahwu and balaghah of Arabic. Every answer comes with its explanation, as a teacher would give it.
package check

import (
	"strings"
	"unicode"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/modules/dictionary"
	"app/modules/linguistics/arabic/balaghah"
	"app/modules/linguistics/arabic/nahwu"
	"app/modules/linguistics/engine"
	"app/services"
)

// mostCharacters is the longest text one check reads: a paragraph, not an essay.
const mostCharacters = 2000

// Text is what a learner asks to be checked.
type Text struct {
	Text string `json:"text"`
	// Language is the language of a text in Latin letters; a text in Arabic letters is always read as Arabic.
	Language string `json:"language"`
}

// Rules says what a text to check must hold.
func (t *Text) Rules() validation.Rules {
	return validation.For(t,
		rule.Field(&t.Text,
			rule.Required.Message("Please write a sentence to check."),
			rule.Max(mostCharacters).Message("Please keep it under 2000 characters.")),
	)
}

// Finding is what an engine says about a part of the text, with the engine that says it.
type Finding struct {
	engine.Finding
	Engine engine.Name `json:"engine"`
}

// Checked is the answer of a check.
type Checked struct {
	Language dictionary.Language `json:"language"`
	Text     string              `json:"text"`
	Findings []Finding           `json:"findings"`
}

// Page is the form a learner writes the text in.
func Page(r *web.Request) *web.Response {
	head.Merge(r, head.Head{
		Title: "Check a sentence",
		Description: "Check the spelling and grammar of a Malay or English sentence, " +
			"and the nahwu and balaghah of an Arabic one.",
	})
	return inertia.Render("Check", inertia.Props{"most_characters": mostCharacters})
}

// Read checks a text and answers in JSON.
func Read(r *web.Request) *web.Response {
	form, err := r.Validate[Text]()
	if err != nil {
		return web.Fail(err)
	}
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	text := strings.TrimSpace(form.Text)
	language := languageOf(text, form.Language)

	findings := []Finding{}
	for _, reader := range readers(r, words, language) {
		result := reader.engine.Analyze(text)
		found := result.Findings
		if reader.mistakesOnly {
			found = result.Mistakes()
		}
		for _, finding := range found {
			findings = append(findings, Finding{Finding: finding, Engine: reader.engine.Name()})
		}
	}
	return web.JSON(Checked{Language: language, Text: text, Findings: findings}).WithHeader("Cache-Control", "no-store")
}

// reader is an engine the text is read with.
type reader struct {
	engine engine.Engine
	// mistakesOnly keeps the engine's mistakes and leaves its notes out: nahwu explains the ending of every word,
	// which is too much beside the corrections.
	mistakesOnly bool
}

// readers are the engines of a language, in the order their findings are shown.
func readers(r *web.Request, words *dictionary.Dictionary, language dictionary.Language) []reader {
	if language == dictionary.Arabic {
		verbs := services.From(r).WordForms.Index(words, words.FormEntries)
		return []reader{
			{engine: nahwu.New(verbs), mistakesOnly: true},
			{engine: balaghah.New(verbs)},
		}
	}
	found := []reader{}
	for _, each := range []engine.Engine{words.Spelling(language), words.Syntax(language)} {
		if each != nil {
			found = append(found, reader{engine: each})
		}
	}
	return found
}

// languageOf is the language a text is read in: Arabic when it has an Arabic letter, else the language asked
// for, else Malay.
func languageOf(text, asked string) dictionary.Language {
	for _, character := range text {
		if unicode.Is(unicode.Arabic, character) {
			return dictionary.Arabic
		}
	}
	if language, ok := dictionary.ParseLanguage(asked); ok && language != dictionary.Arabic {
		return language
	}
	return dictionary.Malay
}
