package dictionary

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"app/models"
	"app/modules/linguistics/arabic"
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

// A Latin "word" longer than this many letters is usually two words with the space missing.
const longestWord = 20

// unusualSymbols are symbols a meaning is never written with. Arabic script in a meaning is as unusual (arabic.IsScript).
var unusualSymbols = regexp.MustCompile(`[{}<>|_=#*~^\\]|\?\?|\.\.\.\.`)

// Check returns the entries of each kind of problem, ordered by id. It is worked out once.
func (lexicon *Dictionary) Check() map[Problem][]*Entry {
	lexicon.checking.Do(lexicon.check)
	return lexicon.problems
}

// Suggestion is how the Malay and English of an entry might be told apart, if they seem to be mixed.
func (lexicon *Dictionary) Suggestion(entry *Entry) (Split, bool) {
	lexicon.Check()
	return lexicon.words.split(entry)
}

// sameMeanings is what makes two entries one: the same Arabic and the same meanings.
type sameMeanings struct {
	arabic, malay, english string
}

// check works out the problems of every entry.
func (lexicon *Dictionary) check() {
	lexicon.words = vocabularyOf(lexicon.entries)
	lexicon.problems = map[Problem][]*Entry{}
	firstOf := map[sameMeanings]*Entry{}
	listed := map[int64]bool{}

	for index := range lexicon.entries {
		entry := &lexicon.entries[index]
		for _, problem := range problemsOf(entry) {
			lexicon.problems[problem] = append(lexicon.problems[problem], entry)
		}
		if _, ok := lexicon.words.split(entry); ok {
			lexicon.problems[GluedEnglish] = append(lexicon.problems[GluedEnglish], entry)
		}

		key := sameMeanings{entry.Arabic, entry.searchMalay, entry.searchEnglish}
		if first, ok := firstOf[key]; ok {
			if !listed[first.ID] {
				listed[first.ID] = true
				lexicon.problems[Duplicate] = append(lexicon.problems[Duplicate], first)
			}
			lexicon.problems[Duplicate] = append(lexicon.problems[Duplicate], entry)
		} else {
			firstOf[key] = entry
		}
	}
}

// problemsOf are the problems that show in an entry by itself.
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
	if unusualSymbols.MatchString(meanings) || strings.ContainsFunc(meanings, arabic.IsScript) ||
		strings.Count(meanings, "(") != strings.Count(meanings, ")") {
		problems = append(problems, OddSymbols)
	}
	if hasLongWord(entry) {
		problems = append(problems, LongWord)
	}
	return problems
}

// hasLongWord says whether a meaning of an entry has a word longer than longestWord letters.
func hasLongWord(entry *Entry) bool {
	for _, term := range entry.record.Terms {
		if term.Kind != models.Meaning {
			continue
		}
		for _, word := range strings.FieldsFunc(term.Text, func(character rune) bool { return !unicode.IsLetter(character) }) {
			if utf8.RuneCountInString(word) > longestWord {
				return true
			}
		}
	}
	return false
}
