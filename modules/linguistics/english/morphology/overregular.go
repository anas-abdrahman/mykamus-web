package morphology

import (
	"fmt"
	"slices"
	"strings"

	"app/modules/linguistics/engine"
)

// RuleOverregular names the mistake of inflecting an irregular word by the rules: runned for ran, childs for
// children, gooder for better.
const RuleOverregular engine.Rule = "en.morphology.overregular"

// Overregular is a form written by the rules of a word that does not follow them, with the right form and why.
type Overregular struct {
	Root        string
	Form        Form
	Right       string
	Wrong       string
	Explanation string
}

// overregulars are the forms the rules would write of every irregular word, by how they are written; a form that is
// right too (acceptedRegular, or one of the word's own forms) is left out.
var overregulars = func() map[string]Overregular {
	found := map[string]Overregular{}
	add := func(root string, form Form, wrong string, right []string) {
		if _, taken := found[wrong]; taken || acceptedRegular[wrong] || slices.Contains(right, wrong) ||
			irregularReadings[wrong] != nil {
			return
		}
		found[wrong] = Overregular{Root: root, Form: form, Right: right[0], Wrong: wrong, Explanation: fmt.Sprintf(
			"%s tidak sekata: %s ialah %s, bukan %s.", root, strings.Join(right, " atau "), formNames[form], wrong)}
	}
	for _, verb := range sortedKeys(irregularVerbs) {
		irregular := irregularVerbs[verb]
		regular := attach(verb, suffixEd).Word
		add(verb, FormPast, regular, irregular.past)
		if found[regular].Root == verb {
			// The regular past stands for the participle too: say both.
			entry := found[regular]
			entry.Explanation = fmt.Sprintf("%s tidak sekata: past ialah %s dan past participle ialah %s, bukan %s.",
				verb, strings.Join(irregular.past, " atau "), strings.Join(irregular.participle, " atau "), regular)
			found[regular] = entry
		}
	}
	for _, noun := range sortedKeys(irregularNouns) {
		add(noun, FormPlural, addS(noun, false).Word, irregularNouns[noun])
	}
	for _, adjective := range sortedKeys(irregularAdjectives) {
		forms := irregularAdjectives[adjective]
		add(adjective, FormComparative, attach(adjective, suffixEr).Word, forms[0])
		add(adjective, FormSuperlative, attach(adjective, suffixEst).Word, forms[1])
	}
	return found
}()

// FindOverregular says whether a word is an irregular word inflected by the rules, and its right form.
func FindOverregular(word string) (Overregular, bool) {
	found, ok := overregulars[strings.ToLower(word)]
	return found, ok
}

// IsIrregularForm says whether a word is a form in the tables of irregular words.
func IsIrregularForm(word string) bool { return irregularReadings[strings.ToLower(word)] != nil }

// sortedKeys are the keys of a map in order, so that what is built from it is the same each time.
func sortedKeys[Value any](values map[string]Value) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}
