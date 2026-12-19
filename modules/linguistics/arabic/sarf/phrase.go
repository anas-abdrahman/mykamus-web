package sarf

import (
	"errors"
	"regexp"
	"strings"

	"app/modules/linguistics/arabic"
)

// bracketed is a part of a headword in brackets: the preposition or object a verb takes (اِبْتَعَدَ (عن)).
var bracketed = regexp.MustCompile(`\([^)]*\)`)

// ParsePhrase reads a headword that is a verb with what goes with it: a preposition or object in brackets
// (اِبْتَعَدَ (عن)، اِشْمَأَزَّ (مِنْ)) or after it (اِتَّسَعَ لِـ، اِتَّخَذَ قَرَاراً). It gives the verb and the words of the
// headword that are the verb, which are the whole headword when it is a verb alone. Only the first word is read, so a
// phrase starting with a noun is refused as Parse refuses that noun. A refusal says why the verb in the phrase was
// refused (كَتَبَ (عَلَيْهِ) needs its present), when there was one.
func ParsePhrase(headword string) (verb Verb, verbText string, err error) {
	verb, err = Parse(headword)
	if err == nil {
		return verb, headword, nil
	}
	words := strings.Fields(bracketed.ReplaceAllString(headword, " "))
	// The headword without its brackets, then its first two parts when it is a past and a present with words after, then
	// its first word alone.
	shorter := []string{strings.Join(words, " ")}
	if len(words) >= 3 && words[1] == arabic.Hyphen {
		shorter = append(shorter, words[0]+arabic.FormSeparator+words[2])
	}
	if len(words) >= 1 {
		shorter = append(shorter, words[0])
	}
	refusal := err
	for _, candidate := range shorter {
		if candidate == headword || candidate == "" {
			continue
		}
		found, candidateErr := Parse(candidate)
		if candidateErr == nil {
			return found, candidate, nil
		}
		if errors.Is(refusal, ErrNotVerb) && !errors.Is(candidateErr, ErrNotVerb) {
			refusal = candidateErr
		}
	}
	// Last, a verb written in the passive (أُغْمِيَ عَلَيْهِ): the whole headword first, as Parse did not read it, then the
	// shorter ones.
	for _, candidate := range append([]string{headword}, shorter...) {
		pastText, presentText, _ := strings.Cut(candidate, arabic.FormSeparator)
		if arabic.IsPhrase(pastText) || arabic.IsPhrase(presentText) {
			continue
		}
		if found, majhulErr := readMajhul(strings.TrimSpace(pastText), strings.TrimSpace(presentText)); majhulErr == nil {
			return found, candidate, nil
		}
	}
	return Verb{}, "", refusal
}
