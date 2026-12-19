package wordforms

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/sarf"
)

// letterKey is a word by its letters alone: no marks, and each way of writing a hamza or a final alif alike.
func letterKey(word string) string {
	letters := []rune{}
	for _, character := range arabic.Normal(word) {
		switch {
		case arabic.IsMark(character):
			continue
		case character == arabic.HamzaOnAlif || character == arabic.HamzaUnderAlif || character == arabic.AlifMadda:
			character = arabic.Alif
		case character == arabic.HamzaOnWaw || character == arabic.HamzaOnYa:
			character = arabic.Hamza
		case character == arabic.AlifMaqsura:
			character = arabic.Ya
		}
		letters = append(letters, character)
	}
	return string(letters)
}

// objectPronouns are the pronouns written after a verb, the longer before the shorter. This is a table of text a
// teacher reads, so it stays in Arabic.
var objectPronouns = []string{"هما", "كما", "هم", "هن", "كم", "كن", "ها", "نا", "ني", "ه", "ك"}

const (
	// longestUnstrippedWord is the longest word whose first letter is never taken as a و، ف or س: with three letters or
	// fewer, nothing would be left that could be a verb.
	longestUnstrippedWord = 3
	// fewestLettersBeforePronoun is how many letters must be left of a word when an object pronoun is taken off it.
	fewestLettersBeforePronoun = 2
	// mostPerVerb is how many matches of one verb are shown at most, as several persons can write a word alike.
	mostPerVerb = 3
)

// Find lists the verbs that write word as one of their forms. The word may carry a و or ف before it, a س before the
// present, and an object pronoun after it; they are only taken off when nothing is found with them on. When the word
// is written with marks, only forms that carry them are kept.
func (index *Index) Find(word string, most int) []Match {
	word = arabic.Normal(strings.TrimSpace(word))
	if letterKey(word) == "" || strings.ContainsRune(word, ' ') {
		return []Match{}
	}
	for _, reading := range readings(word) {
		found := index.matches(reading, most)
		if len(found) > 0 {
			return found
		}
	}
	return []Match{}
}

// reading is a word with something taken off it.
type reading struct {
	word     string
	stripped []string
	// presentOnly is set after a س, which only goes before a present.
	presentOnly bool
}

// afterFirstLetter is a word without its first letter and the marks on it.
func afterFirstLetter(letters []rune) string {
	rest := letters[1:]
	for len(rest) > 0 && arabic.IsMark(rest[0]) {
		rest = rest[1:]
	}
	return string(rest)
}

// readings are the ways to read a word, the whole word first.
func readings(word string) []reading {
	all := []reading{{word: word}}
	starts := all
	if letters := []rune(word); len(letters) > longestUnstrippedWord && (letters[0] == arabic.Waw || letters[0] == arabic.Fa) {
		starts = append(starts, reading{word: afterFirstLetter(letters), stripped: []string{string(letters[0])}})
	}
	for _, start := range starts {
		if start.word != word {
			all = append(all, start)
		}
		if letters := []rune(start.word); len(letters) > longestUnstrippedWord && letters[0] == arabic.Sin {
			all = append(all, reading{afterFirstLetter(letters), append(slices.Clone(start.stripped), string(arabic.Sin)), true})
		}
	}
	for _, start := range slices.Clone(all) {
		letters := letterKey(start.word)
		for _, pronoun := range objectPronouns {
			if rest, found := strings.CutSuffix(letters, pronoun); found && len([]rune(rest)) >= fewestLettersBeforePronoun {
				withoutPronoun := withoutLastLetters(start.word, len([]rune(pronoun)))
				all = append(all, reading{withoutPronoun, append(slices.Clone(start.stripped), pronoun), start.presentOnly})
				break
			}
		}
	}
	return all
}

// withoutLastLetters drops the last letters of a word, with their marks.
func withoutLastLetters(word string, count int) string {
	characters := []rune(word)
	for count > 0 && len(characters) > 0 {
		last := characters[len(characters)-1]
		characters = characters[:len(characters)-1]
		if !arabic.IsMark(last) {
			count--
		}
	}
	return string(characters)
}

// matches looks one reading up.
func (index *Index) matches(lookup reading, most int) []Match {
	type candidate struct {
		verb  int32
		match Match
	}
	all, marked := []candidate{}, []candidate{}
	tables := map[int32]sarf.Table{}
	for _, placed := range index.places[letterKey(lookup.word)] {
		if lookup.presentOnly && placed.kind != Present && placed.kind != PassivePresent {
			continue
		}
		table, made := tables[placed.entry]
		if !made {
			verb, _, err := sarf.ParsePhrase(index.entries[placed.entry].Headword)
			if err != nil {
				continue
			}
			if table, err = sarf.Forms(verb); err != nil {
				continue
			}
			tables[placed.entry] = table
		}
		text, pronoun := formAt(table, int(placed.kind), int(placed.person))
		if !keepsHamza(text, lookup.word) {
			continue
		}
		found := candidate{placed.entry, Match{
			EntryID: index.entries[placed.entry].ID, Form: text, Kind: kindNames[placed.kind], Pronoun: pronoun,
			Stripped: lookup.stripped,
		}}
		all = append(all, found)
		if carriesMarks(text, lookup.word) {
			marked = append(marked, found)
		}
	}
	// Marks the reader wrote are kept to: forms that do not carry them are not this word (شَهِيّ is not شَهَّى). Only a
	// word written without marks is answered with every form of its letters.
	if len(marked) > 0 || hasMarks(lookup.word) {
		all = marked
	}
	matches, listed := []Match{}, map[int32]int{}
	for _, found := range all {
		if listed[found.verb] < mostPerVerb && len(matches) < most {
			listed[found.verb]++
			matches = append(matches, found.match)
		}
	}
	return matches
}

// formAt reads back the form a place points to, and its pronoun.
func formAt(table sarf.Table, kind, person int) (text, pronoun string) {
	switch kind {
	case ActiveParticiple:
		return table.Active, ""
	case PassiveParticiple:
		return table.Passive, ""
	case VerbalNoun:
		return table.Noun, ""
	case PlaceNoun:
		return table.Place, ""
	case MimiMasdar:
		return table.MimiMasdar, ""
	}
	for _, cell := range tenseRows(table)[kind] {
		if personNumber(cell.Person.Key) == person {
			return cell.Text, cell.Person.Arabic
		}
	}
	return "", ""
}

// carriesMarks says whether every mark of the written word is on the form, letter by letter. A sukun is not held
// against it, as writers differ on where to put one. A word without marks carries none, so every form passes.
func carriesMarks(form, written string) bool {
	formLetters, writtenLetters := arabic.Split(form), arabic.Split(written)
	if len(formLetters) != len(writtenLetters) {
		return false
	}
	for position, writtenLetter := range writtenLetters {
		for _, mark := range writtenLetter.Marks {
			if mark != arabic.Sukun && !formLetters[position].HasMark(mark) {
				return false
			}
		}
	}
	return true
}

// keepsHamza says whether a form writes a hamza wherever the reader wrote one: بَأْس is not بَاسّ. The seat may differ, as
// tasrif moves it (سَأَلَ، يَسْأَلُ; قَرَأَ، يُقْرِئُ); a reader who writes a plain alif may mean either.
func keepsHamza(form, written string) bool {
	formLetters, writtenLetters := arabic.Split(form), arabic.Split(written)
	if len(formLetters) != len(writtenLetters) {
		return true
	}
	for position, writtenLetter := range writtenLetters {
		if writesHamza(writtenLetter.Character) && !writesHamza(formLetters[position].Character) {
			return false
		}
	}
	return true
}

// writesHamza says whether a letter writes a hamza, on any seat, including the madda (آ), which is a hamza and an alif.
// It is arabic.IsHamza and the madda: the madda is left out of that one, as a root never has it, but a reader who
// wrote آ wrote a hamza.
func writesHamza(letter rune) bool { return arabic.IsHamza(letter) || letter == arabic.AlifMadda }

// hasMarks says whether a word carries any mark.
func hasMarks(word string) bool { return strings.ContainsFunc(word, arabic.IsMark) }
