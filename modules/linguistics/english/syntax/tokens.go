package syntax

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"app/modules/linguistics/engine"
)

// token is a word of a sentence, with an apostrophe's short forms read: don't is do, not; I'm is I, am.
type token struct {
	span        engine.Span
	text, lower string
	// clauseStart says the word begins a sentence or a clause: after a full stop, a comma or a conjunction.
	clauseStart bool
	// subject is the subject pronoun the word is or begins with (I of I'm); verb is the auxiliary or modal it is or
	// ends with (do of don't, am of I'm); negative says it ends with n't.
	subject, verb string
	negative      bool
	// shortened is the ending 's or 'd of a pronoun, which stands for is or has, had or would, as the next word shows.
	shortened string
}

// The marks that end a sentence or a clause, and the brackets around a part that stands apart.
const clauseMarks = ".,;:!?()"

// shortEndings are the endings an apostrophe joins to a word: don't, I'm, they're, we've, she'll, I'd, he's.
var shortEndings = wordSet("t s re ve ll d m")

// apostrophes are the ways of writing an apostrophe.
var apostrophes = strings.NewReplacer("’", apostrophe)

// tokensOf are the words of a text, each with what it says of the sentence.
func tokensOf(text string) []token {
	spans := engine.Words(text)
	var tokens []token
	for index := 0; index < len(spans); index++ {
		span := spans[index]
		if index+1 < len(spans) {
			between := apostrophes.Replace(engine.TextOf(text, engine.Span{Start: span.End, End: spans[index+1].Start}))
			if between == apostrophe && shortEndings[strings.ToLower(engine.TextOf(text, spans[index+1]))] {
				span.End = spans[index+1].End
				index++
			}
		}
		written := engine.TextOf(text, span)
		before := ""
		if len(tokens) > 0 {
			before = engine.TextOf(text, engine.Span{Start: tokens[len(tokens)-1].span.End, End: span.Start})
		}
		word := token{span: span, text: written, lower: apostrophes.Replace(strings.ToLower(written))}
		word.clauseStart = len(tokens) == 0 || strings.ContainsAny(before, clauseMarks) ||
			conjunctions[tokens[len(tokens)-1].lower]
		word.read()
		tokens = append(tokens, word)
	}
	return tokens
}

// read finds the subject pronoun and the auxiliary a word is or is written with.
func (word *token) read() {
	switch stem, negative := strings.CutSuffix(word.lower, negativeEnding); {
	case word.lower == cannot:
		word.verb, word.negative = modalCan, true
	case negative:
		if full, found := negativeStems[stem]; found {
			stem = full
		}
		if _, auxiliary := auxiliaries[stem]; auxiliary || modals[stem] {
			word.verb, word.negative = stem, true
		}
	case subjects[word.lower] != "":
		word.subject = word.lower
	case modals[word.lower]:
		word.verb = word.lower
	default:
		if _, found := auxiliaries[word.lower]; found {
			word.verb = word.lower
		}
		head, ending, found := strings.Cut(word.lower, apostrophe)
		if !found || subjects[head] == "" {
			return
		}
		word.subject = head
		switch ending = apostrophe + ending; ending {
		case endingIsOrHas, endingHadOrWould:
			word.shortened = ending
		default:
			word.verb = pronounEndings[ending]
		}
	}
}

// capitalised says whether a word is written with a capital first letter.
func (word token) capitalised() bool {
	first, _ := utf8.DecodeRuneInString(word.text)
	return unicode.IsUpper(first)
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
