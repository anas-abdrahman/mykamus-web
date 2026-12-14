// Package wordforms finds the verb a written form comes from: تَعَلَّمْتُمْ is the past of تَعَلَّمَ for أَنْتُمْ. It
// conjugates every verb of the dictionary once and looks a word up among all the forms, so a reader who meets a form in
// a text can find the word to look up.
package wordforms

import (
	"slices"
	"strings"
	"sync"

	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/sarf"
)

// Entry is a dictionary headword.
type Entry struct {
	ID       int64
	Headword string
}

// The kinds of form a word can be, as the reader is told.
const (
	Past = iota
	Present
	Imperative
	Subjunctive
	Jussive
	PassivePast
	PassivePresent
	ActiveParticiple
	PassiveParticiple
	VerbalNoun
)

var kindNames = []string{
	"madi", "mudari'", "amr", "mudari' mansub", "mudari' majzum", "madi majhul", "mudari' majhul", "ism fa'il",
	"ism maf'ul", "masdar",
}

// Match is a verb that has the word among its forms.
type Match struct {
	EntryID int64  `json:"entry_id"`
	Form    string `json:"form"`
	// Kind names the tense, and Pronoun who it is for when the form is one of the table's persons.
	Kind    string `json:"kind"`
	Pronoun string `json:"pronoun,omitempty"`
	// Stripped is what was taken off the word to find it: a و or ف before it, a س before the present, or an object
	// pronoun after it.
	Stripped []string `json:"stripped,omitempty"`
}

// place is one form of one verb.
type place struct {
	entry  int32
	kind   uint8
	person uint8
}

// Index finds the verbs of forms. Build it once; it is then read only.
type Index struct {
	entries []Entry
	places  map[string][]place
}

// Build conjugates every verb of the entries and indexes its forms by their letters.
func Build(entries []Entry) *Index {
	index := &Index{places: map[string][]place{}}
	seenVerbs := map[string]bool{}
	// Entries that write the present come first, so a verb written in two entries is found under the fuller one.
	ordered := slices.Clone(entries)
	slices.SortStableFunc(ordered, func(first, second Entry) int {
		return presentRank(first.Headword) - presentRank(second.Headword)
	})
	for _, entry := range ordered {
		verb, _, err := sarf.ParsePhrase(entry.Headword)
		if err != nil {
			continue
		}
		table, err := sarf.Forms(verb)
		if err != nil {
			continue
		}
		written := writtenAs(table)
		if seenVerbs[written] {
			continue
		}
		seenVerbs[written] = true
		number := int32(len(index.entries))
		index.entries = append(index.entries, entry)
		added := map[string]bool{}
		add := func(text string, kind, person int) {
			key := key(text)
			// A verb may write two persons alike (تَكْتُبُ is هِيَ and أَنْتَ): both are kept, a form written twice once.
			mark := text + string(rune('a'+kind)) + string(rune('a'+person%26))
			if key == "" || added[mark] {
				return
			}
			added[mark] = true
			index.places[key] = append(index.places[key], place{number, uint8(kind), uint8(person)})
		}
		for kind, cells := range [][]sarf.Cell{table.Past, table.Present, table.Imperative, table.Subjunctive,
			table.Jussive, table.PassivePast, table.PassivePresent} {
			for _, cell := range cells {
				add(cell.Text, kind, personNumber(cell.Person.Key))
			}
		}
		add(table.Active, ActiveParticiple, noPerson)
		add(table.Passive, PassiveParticiple, noPerson)
		add(table.Noun, VerbalNoun, noPerson)
	}
	return index
}

// presentRank puts headwords that write the present (مع " - ") before those that write the past alone.
func presentRank(headword string) int {
	if strings.Contains(headword, " - ") {
		return 0
	}
	return 1
}

// writtenAs names a verb by how it is written, so one verb is indexed once.
func writtenAs(table sarf.Table) string {
	words := []string{}
	for _, cells := range [][]sarf.Cell{table.Past, table.Present, table.PassivePast, table.PassivePresent} {
		if len(cells) > 0 {
			words = append(words, cells[0].Text)
		}
	}
	return strings.Join(words, " ")
}

const noPerson = 255

func personNumber(personKey string) int {
	for number, person := range sarf.Persons {
		if person.Key == personKey {
			return number
		}
	}
	return noPerson
}

// key is a word by its letters alone: no marks, and each way of writing a hamza or a final alif alike.
func key(word string) string {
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

// objectPronouns are the pronouns written after a verb, the longer before the shorter.
var objectPronouns = []string{"هما", "كما", "هم", "هن", "كم", "كن", "ها", "نا", "ني", "ه", "ك"}

// Find lists the verbs that write word as one of their forms. The word may carry a و or ف before it, a س before the
// present, and an object pronoun after it; they are only taken off when nothing is found with them on. When the word
// is written with marks, only forms that carry them are kept, unless none does.
func (index *Index) Find(word string, most int) []Match {
	word = arabic.Normal(strings.TrimSpace(word))
	if key(word) == "" || strings.ContainsAny(word, " ") {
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

// readings are the ways to read a word, the whole word first.
func readings(word string) []reading {
	all := []reading{{word: word}}
	starts := all
	if letters := []rune(word); len(letters) > 3 && (letters[0] == arabic.Waw || letters[0] == arabic.Fa) {
		rest := letters[1:]
		for len(rest) > 0 && arabic.IsMark(rest[0]) {
			rest = rest[1:]
		}
		starts = append(starts, reading{word: string(rest), stripped: []string{string(letters[0])}})
	}
	for _, start := range starts {
		if start.word != word {
			all = append(all, start)
		}
		if letters := []rune(start.word); len(letters) > 3 && letters[0] == arabic.Sin {
			rest := letters[1:]
			for len(rest) > 0 && arabic.IsMark(rest[0]) {
				rest = rest[1:]
			}
			all = append(all, reading{string(rest), append(slices.Clone(start.stripped), string(arabic.Sin)), true})
		}
	}
	for _, start := range slices.Clone(all) {
		bare := key(start.word)
		for _, pronoun := range objectPronouns {
			if rest, found := strings.CutSuffix(bare, pronoun); found && len([]rune(rest)) >= 2 {
				cut := withoutLastLetters(start.word, len([]rune(pronoun)))
				all = append(all, reading{cut, append(slices.Clone(start.stripped), pronoun), start.presentOnly})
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

// Matches of one verb shown at most, as several persons can write a word alike.
const mostPerVerb = 3

// matches looks one reading up.
func (index *Index) matches(one reading, most int) []Match {
	type candidate struct {
		verb  int32
		match Match
	}
	all, marked := []candidate{}, []candidate{}
	tables := map[int32]sarf.Table{}
	for _, at := range index.places[key(one.word)] {
		if one.presentOnly && at.kind != Present && at.kind != PassivePresent {
			continue
		}
		table, made := tables[at.entry]
		if !made {
			verb, _, err := sarf.ParsePhrase(index.entries[at.entry].Headword)
			if err != nil {
				continue
			}
			if table, err = sarf.Forms(verb); err != nil {
				continue
			}
			tables[at.entry] = table
		}
		text, pronoun := formAt(table, int(at.kind), int(at.person))
		found := candidate{at.entry, Match{
			EntryID: index.entries[at.entry].ID, Form: text, Kind: kindNames[at.kind], Pronoun: pronoun, Stripped: one.stripped,
		}}
		all = append(all, found)
		if carriesMarks(text, one.word) {
			marked = append(marked, found)
		}
	}
	if len(marked) > 0 {
		all = marked
	}
	matches, listed := []Match{}, map[int32]int{}
	for _, one := range all {
		if listed[one.verb] < mostPerVerb && len(matches) < most {
			listed[one.verb]++
			matches = append(matches, one.match)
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
	}
	cells := [][]sarf.Cell{table.Past, table.Present, table.Imperative, table.Subjunctive, table.Jussive,
		table.PassivePast, table.PassivePresent}[kind]
	for _, cell := range cells {
		if personNumber(cell.Person.Key) == person {
			return cell.Text, cell.Person.Arabic
		}
	}
	return "", ""
}

// carriesMarks says whether every mark of the written word is on the form, letter by letter. A sukun is not held
// against it, as writers differ on where to put one. A word without marks carries none, so every form passes.
func carriesMarks(form, written string) bool {
	formMarks, writtenMarks := marksOf(form), marksOf(written)
	if len(formMarks) != len(writtenMarks) {
		return false
	}
	for letter, marks := range writtenMarks {
		for _, mark := range marks {
			if mark != arabic.Sukun && !slices.Contains(formMarks[letter], mark) {
				return false
			}
		}
	}
	return true
}

// marksOf lists the marks of each letter of a word.
func marksOf(word string) [][]rune {
	marks := [][]rune{}
	for _, character := range arabic.Normal(word) {
		if arabic.IsMark(character) {
			if len(marks) > 0 {
				marks[len(marks)-1] = append(marks[len(marks)-1], character)
			}
			continue
		}
		marks = append(marks, nil)
	}
	return marks
}

// Cache keeps the index of the dictionary, building it when first asked and again when the dictionary changes. It is
// safe for concurrent use; a request that arrives while the index builds waits for it.
type Cache struct {
	lock       sync.Mutex
	dictionary any
	index      *Index
}

// Index returns the index of the dictionary, building it only when it is not the one indexed last.
func (cache *Cache) Index(dictionary any, entries func() []Entry) *Index {
	cache.lock.Lock()
	defer cache.lock.Unlock()
	if cache.dictionary != nil && cache.dictionary == dictionary {
		return cache.index
	}
	cache.index = Build(entries())
	cache.dictionary = dictionary
	return cache.index
}
