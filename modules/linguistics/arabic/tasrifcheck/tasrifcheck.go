// Package tasrifcheck lists the dictionary entries whose verb the rules of sarf refuse because of how the entry is
// written, so an admin can correct them: a present that is missing where the headword could be a noun, a headword
// that reads as two forms, marks that are wrong, and a verb written irregularly.
package tasrifcheck

import (
	"errors"
	"sync"

	"app/modules/linguistics/arabic/sarf"
)

// The kinds of problem, in the order the screen shows them.
const (
	NeedsPresent = "perlu-mudari"
	TwoForms     = "dua-wazan"
	WrongMarks   = "baris"
	Irregular    = "tidak-teratur"
)

// Kinds lists the kinds of problem in the order they are shown.
var Kinds = []string{NeedsPresent, TwoForms, WrongMarks, Irregular}

// kindOf names the problem a refusal points to, or "" when the refusal is not one an admin can fix in the entry.
func kindOf(err error) string {
	switch {
	case errors.Is(err, sarf.ErrNeedsPresent):
		return NeedsPresent
	case errors.Is(err, sarf.ErrAmbiguous):
		return TwoForms
	case errors.Is(err, sarf.ErrVowel):
		return WrongMarks
	case errors.Is(err, sarf.ErrIrregular):
		return Irregular
	}
	return ""
}

// Entry is a dictionary headword with its Malay meaning.
type Entry struct {
	ID       int64
	Headword string
	Malay    string
}

// Problem is an entry whose verb the rules refuse, the kind of problem and the reason the rules give.
type Problem struct {
	Entry
	Kind   string
	Reason string
}

// Find lists the problems of the entries, in their order.
func Find(entries []Entry) []Problem {
	problems := []Problem{}
	for _, entry := range entries {
		_, _, err := sarf.ParsePhrase(entry.Headword)
		if kind := kindOf(err); kind != "" {
			problems = append(problems, Problem{entry, kind, err.Error()})
		}
	}
	return problems
}

// Cache keeps the last list, so a screen opened again and again reads the dictionary once. It reads again when asked
// about another dictionary, as after every publication. It is safe for concurrent use.
type Cache struct {
	lock       sync.Mutex
	dictionary any
	problems   []Problem
}

// Problems returns the problems of the dictionary, working them out only when it is not the one read last.
func (cache *Cache) Problems(dictionary any, entries func() []Entry) []Problem {
	cache.lock.Lock()
	defer cache.lock.Unlock()
	if cache.dictionary != nil && cache.dictionary == dictionary {
		return cache.problems
	}
	cache.problems = Find(entries())
	cache.dictionary = dictionary
	return cache.problems
}
