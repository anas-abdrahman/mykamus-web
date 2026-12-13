package dictionary

import (
	"regexp"
	"strings"
	"unicode"

	"app/models"
)

// Problem is a kind of thing in an entry that a person should look at. None of them is changed by itself.
type Problem string

// The kinds of problem.
const (
	NoEnglish    Problem = "no_english"
	NoMalay      Problem = "no_malay"
	SameMeaning  Problem = "same_meaning"
	Numbers      Problem = "numbers"
	OddSymbols   Problem = "odd_symbols"
	LongWord     Problem = "long_word"
	GluedEnglish Problem = "english_in_malay"
	Duplicate    Problem = "duplicate"
)

// Problems are all the kinds, the most useful to look at first.
var Problems = []Problem{GluedEnglish, NoMalay, Duplicate, OddSymbols, LongWord, SameMeaning, Numbers, NoEnglish}

// A Latin "word" longer than this is usually two words with the space missing.
const longestWord = 20

var odd = regexp.MustCompile(`[{}<>|_=#*~^\\]|\?\?|\.\.\.\.|[\x{0600}-\x{06FF}]`)

// Check returns the entries of each kind of problem, ordered by id. It is worked out once.
func (d *Dictionary) Check() map[Problem][]*Entry {
	d.checking.Do(d.check)
	return d.problems
}

// Suggestion is how the Malay and English of an entry might be told apart, if they seem to be mixed.
func (d *Dictionary) Suggestion(entry *Entry) (Split, bool) {
	d.Check()
	return d.words.split(entry)
}

func (d *Dictionary) check() {
	d.words = vocabularyOf(d.entries)
	d.problems = map[Problem][]*Entry{}
	first := map[string]*Entry{}
	listed := map[int64]bool{}

	for i := range d.entries {
		entry := &d.entries[i]
		for _, problem := range problemsOf(entry) {
			d.problems[problem] = append(d.problems[problem], entry)
		}
		if _, ok := d.words.split(entry); ok {
			d.problems[GluedEnglish] = append(d.problems[GluedEnglish], entry)
		}

		key := entry.Arabic + "\x00" + entry.searchMalay + "\x00" + entry.searchEnglish
		if other, ok := first[key]; ok {
			if !listed[other.ID] {
				listed[other.ID] = true
				d.problems[Duplicate] = append(d.problems[Duplicate], other)
			}
			d.problems[Duplicate] = append(d.problems[Duplicate], entry)
		} else {
			first[key] = entry
		}
	}
}

func problemsOf(entry *Entry) []Problem {
	var problems []Problem
	meanings := entry.Malay + " " + entry.English

	if entry.Malay == "" {
		problems = append(problems, NoMalay)
	}
	if entry.English == "" {
		problems = append(problems, NoEnglish)
	}
	if entry.Malay != "" && strings.EqualFold(entry.Malay, entry.English) {
		problems = append(problems, SameMeaning)
	}
	if strings.ContainsFunc(meanings, unicode.IsDigit) {
		problems = append(problems, Numbers)
	}
	if odd.MatchString(meanings) || strings.Count(meanings, "(") != strings.Count(meanings, ")") {
		problems = append(problems, OddSymbols)
	}
	if hasLongWord(entry) {
		problems = append(problems, LongWord)
	}
	return problems
}

func hasLongWord(entry *Entry) bool {
	for _, term := range entry.record.Terms {
		if term.Kind != models.Meaning {
			continue
		}
		for _, word := range strings.FieldsFunc(term.Text, func(r rune) bool { return !unicode.IsLetter(r) }) {
			if len(word) > longestWord {
				return true
			}
		}
	}
	return false
}
