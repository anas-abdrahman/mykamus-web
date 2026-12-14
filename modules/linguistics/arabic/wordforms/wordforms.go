// Package wordforms finds the verb a written form comes from: تَعَلَّمْتُمْ is the past of تَعَلَّمَ for أَنْتُمْ. It
// conjugates every verb of the dictionary once and looks a word up among all the forms, so a reader who meets a form in
// a text can find the word to look up.
package wordforms

import (
	"slices"
	"strings"
	"sync"

	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/mizan"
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
	PlaceNoun
	MimiMasdar
)

var kindNames = []string{
	"madi", "mudari'", "amr", "mudari' mansub", "mudari' majzum", "madi majhul", "mudari' majhul", "ism fa'il",
	"ism maf'ul", "masdar", "ism makan / zaman", "masdar mimi",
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

// Index finds the verbs of forms, and the words of one root. Build it once; it is then read only.
type Index struct {
	entries []Entry
	places  map[string][]place
	// nouns are the nouns each verb makes, by kind, to tell which dictionary nouns come from it.
	nouns map[int32]map[uint8]string
	// rootOf is the root of each entry that is a verb or a noun made from one; members are the entries of each root.
	rootOf  map[int64]string
	members map[string][]Member
}

// Member is an entry of a root's family: a verb with its form, or a noun with its kind.
type Member struct {
	EntryID int64  `json:"entry_id"`
	Label   string `json:"label"`
	// Form is the verb's form, 0 for a noun; members are listed by it.
	Form int `json:"form"`
	// Mizan is the word weighed on its root (فِعَال), or a verb's pattern (فَعَلَ - يَفْعُلُ).
	Mizan string `json:"mizan,omitempty"`
}

// Build conjugates every verb of the entries and indexes its forms by their letters.
func Build(entries []Entry) *Index {
	index := &Index{places: map[string][]place{}, nouns: map[int32]map[uint8]string{}, rootOf: map[int64]string{},
		members: map[string][]Member{}}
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
		index.rootOf[entry.ID] = table.Root
		if seenVerbs[written] {
			continue
		}
		seenVerbs[written] = true
		index.members[table.Root] = append(index.members[table.Root],
			Member{EntryID: entry.ID, Label: verbLabel(table), Form: table.Form, Mizan: table.Pattern})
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
		add(table.Place, PlaceNoun, noPerson)
		add(table.MimiMasdar, MimiMasdar, noPerson)
		index.nouns[number] = map[uint8]string{
			ActiveParticiple: table.Active, PassiveParticiple: table.Passive, VerbalNoun: table.Noun, PlaceNoun: table.Place,
			MimiMasdar: table.MimiMasdar,
		}
	}
	index.addNouns(entries)
	for root := range index.members {
		slices.SortStableFunc(index.members[root], func(first, second Member) int {
			if (first.Form == 0) != (second.Form == 0) {
				return map[bool]int{true: 1, false: -1}[first.Form == 0]
			}
			return first.Form - second.Form
		})
	}
	return index
}

// addNouns puts each dictionary noun that a verb makes (كَاتِب، مَكْتُوب، مَكْتَب، تَعْلِيم) into that verb's root. A noun
// written with marks must carry them as the verb makes it; one that two roots could make is left out.
func (index *Index) addNouns(entries []Entry) {
	for _, entry := range entries {
		headword := strings.TrimSpace(entry.Headword)
		if _, known := index.rootOf[entry.ID]; known || headword == "" || strings.ContainsAny(headword, " -()،,") {
			continue
		}
		roots, labels := map[string]bool{}, []string{}
		for _, at := range index.places[key(headword)] {
			text, isNoun := index.nouns[at.entry][at.kind]
			if !isNoun || at.kind < ActiveParticiple || !carriesMarks(text, headword) {
				continue
			}
			roots[index.rootOf[index.entries[at.entry].ID]] = true
			// One word may be two nouns of one verb, as مَذْهَب is a place and a masdar mimi.
			if !slices.Contains(labels, kindNames[at.kind]) {
				labels = append(labels, kindNames[at.kind])
			}
		}
		label := strings.Join(labels, " or ")
		if len(roots) != 1 {
			continue
		}
		for root := range roots {
			index.rootOf[entry.ID] = root
			index.members[root] = append(index.members[root], Member{EntryID: entry.ID, Label: label,
				Mizan: mizan.Weigh(headword, mizan.Root(root))})
		}
	}
	index.addHeardNouns(entries)
}

// addHeardNouns puts into its root each dictionary noun written on a heard pattern (كَرِيم on فَعِيل، مِفْتَاح on
// مِفْعَال), when the dictionary has a verb of that root. A noun two roots could be read from is left out.
func (index *Index) addHeardNouns(entries []Entry) {
	for _, entry := range entries {
		headword := strings.TrimSpace(entry.Headword)
		if _, known := index.rootOf[entry.ID]; known || headword == "" || strings.ContainsAny(headword, " -()،,") {
			continue
		}
		var chosenRoot string
		var chosen mizan.Pattern
		count := 0
		for _, reading := range mizan.Recognize(headword) {
			for _, key := range mizan.Keys(reading.Root) {
				if index.hasVerb(key) {
					if key != chosenRoot {
						count++
					}
					chosenRoot, chosen = key, reading.Pattern
					break
				}
			}
		}
		if count != 1 {
			continue
		}
		index.rootOf[entry.ID] = chosenRoot
		index.members[chosenRoot] = append(index.members[chosenRoot],
			Member{EntryID: entry.ID, Label: chosen.Label(), Mizan: chosen.Text})
	}
}

// hasVerb says whether the dictionary has a verb of the root.
func (index *Index) hasVerb(root string) bool {
	return slices.ContainsFunc(index.members[root], func(member Member) bool { return member.Form > 0 })
}

// Family is the root of an entry and the entries of that root, verbs by form first, or "" when its root is not known.
func (index *Index) Family(entryID int64) (root string, members []Member) {
	root = index.rootOf[entryID]
	if root == "" {
		return "", nil
	}
	return root, index.members[root]
}

// verbLabel names a verb as sarf books do: "verb, thulathi mujarrad, bab نَصَرَ".
func verbLabel(table sarf.Table) string {
	label := "verb, " + strings.ToLower(table.Category[:1]) + table.Category[1:]
	if table.Bab != "" {
		label += ", bab " + table.Bab
	}
	return label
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
// is written with marks, only forms that carry them are kept.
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
		if !keepsHamza(text, one.word) {
			continue
		}
		found := candidate{at.entry, Match{
			EntryID: index.entries[at.entry].ID, Form: text, Kind: kindNames[at.kind], Pronoun: pronoun, Stripped: one.stripped,
		}}
		all = append(all, found)
		if carriesMarks(text, one.word) {
			marked = append(marked, found)
		}
	}
	// Marks the reader wrote are kept to: forms that do not carry them are not this word (شَهِيّ is not شَهَّى). Only a
	// word written without marks is answered with every form of its letters.
	if len(marked) > 0 || hasMarks(one.word) {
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
	case PlaceNoun:
		return table.Place, ""
	case MimiMasdar:
		return table.MimiMasdar, ""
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

// keepsHamza says whether a form writes a hamza wherever the reader wrote one: بَأْس is not بَاسّ. The seat may differ, as
// tasrif moves it (سَأَلَ، يَسْأَلُ; قَرَأَ، يُقْرِئُ); a reader who writes a plain alif may mean either.
func keepsHamza(form, written string) bool {
	formLetters, writtenLetters := lettersOf(form), lettersOf(written)
	if len(formLetters) != len(writtenLetters) {
		return true
	}
	for position, letter := range writtenLetters {
		if isHamza(letter) && !isHamza(formLetters[position]) {
			return false
		}
	}
	return true
}

// isHamza says whether a letter writes a hamza, on any seat.
func isHamza(letter rune) bool {
	switch letter {
	case arabic.Hamza, arabic.HamzaOnAlif, arabic.HamzaUnderAlif, arabic.AlifMadda, arabic.HamzaOnWaw, arabic.HamzaOnYa:
		return true
	}
	return false
}

// lettersOf are the letters of a word, without its marks.
func lettersOf(word string) []rune {
	letters := []rune{}
	for _, character := range arabic.Normal(word) {
		if !arabic.IsMark(character) {
			letters = append(letters, character)
		}
	}
	return letters
}

// hasMarks says whether a word carries any mark.
func hasMarks(word string) bool {
	for _, character := range word {
		if arabic.IsMark(character) {
			return true
		}
	}
	return false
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
// safe for concurrent use; a request that arrives while the index builds waits for it, or with IndexIfReady goes on
// without it.
type Cache struct {
	lock       sync.Mutex
	dictionary any
	index      *Index
	// building is the dictionary an index is being built for in the background, if any.
	building any
}

// IndexIfReady returns the index of the dictionary when it is built, and otherwise starts building it in the
// background and returns nil, so a page is not held up by it.
func (cache *Cache) IndexIfReady(dictionary any, entries func() []Entry) *Index {
	cache.lock.Lock()
	defer cache.lock.Unlock()
	if cache.dictionary != nil && cache.dictionary == dictionary {
		return cache.index
	}
	if cache.building != dictionary {
		cache.building = dictionary
		listed := entries()
		go func() {
			index := Build(listed)
			cache.lock.Lock()
			defer cache.lock.Unlock()
			if cache.building == dictionary {
				cache.index, cache.dictionary, cache.building = index, dictionary, nil
			}
		}()
	}
	return nil
}

// Index returns the index of the dictionary, building it only when it is not the one indexed last.
func (cache *Cache) Index(dictionary any, entries func() []Entry) *Index {
	cache.lock.Lock()
	defer cache.lock.Unlock()
	if cache.dictionary != nil && cache.dictionary == dictionary {
		return cache.index
	}
	cache.index = Build(entries())
	cache.dictionary, cache.building = dictionary, nil
	return cache.index
}
