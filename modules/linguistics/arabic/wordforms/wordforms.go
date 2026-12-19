// Package wordforms finds the verb a written form comes from: تَعَلَّمْتُمْ is the past of تَعَلَّمَ for أَنْتُمْ. It
// conjugates every verb of the dictionary once and looks a word up among all the forms, so a reader who meets a form in
// a text can find the word to look up.
package wordforms

import (
	"slices"
	"strings"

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

// KindName is how a Match names a kind of form, one of Past to MimiMasdar.
func KindName(kind int) string { return kindNames[kind] }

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

// addedForm names a form of a verb already indexed: its text, its kind (the constants above) and its person.
type addedForm struct {
	text         string
	kind, person int
}

// tenseRows are the tenses of a table, one row for each kind from Past to PassivePresent: a kind is the position of its
// row, so the order here must be the order of the kinds.
func tenseRows(table sarf.Table) [][]sarf.Cell {
	return [][]sarf.Cell{table.Past, table.Present, table.Imperative, table.Subjunctive, table.Jussive, table.PassivePast,
		table.PassivePresent}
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
		added := map[addedForm]bool{}
		add := func(text string, kind, person int) {
			textKey := letterKey(text)
			// A verb may write two persons alike (تَكْتُبُ is هِيَ and أَنْتَ): both are kept, a form written twice once.
			form := addedForm{text, kind, person}
			if textKey == "" || added[form] {
				return
			}
			added[form] = true
			index.places[textKey] = append(index.places[textKey], place{number, uint8(kind), uint8(person)})
		}
		for kind, cells := range tenseRows(table) {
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
			// A noun has no form: nouns come after the verbs.
			if (first.Form == 0) != (second.Form == 0) {
				if first.Form == 0 {
					return 1
				}
				return -1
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
		if _, known := index.rootOf[entry.ID]; known || headword == "" || arabic.IsPhraseOrFormList(headword) {
			continue
		}
		roots, labels := map[string]bool{}, []string{}
		for _, placed := range index.places[letterKey(headword)] {
			text, isNoun := index.nouns[placed.entry][placed.kind]
			if !isNoun || placed.kind < ActiveParticiple || !carriesMarks(text, headword) {
				continue
			}
			roots[index.rootOf[index.entries[placed.entry].ID]] = true
			// One word may be two nouns of one verb, as مَذْهَب is a place and a masdar mimi.
			if !slices.Contains(labels, kindNames[placed.kind]) {
				labels = append(labels, kindNames[placed.kind])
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
		if _, known := index.rootOf[entry.ID]; known || headword == "" || arabic.IsPhraseOrFormList(headword) {
			continue
		}
		var chosenRoot string
		var chosen mizan.Pattern
		count := 0
		for _, reading := range mizan.Recognize(headword) {
			for _, rootKey := range mizan.Keys(reading.Root) {
				if index.hasVerb(rootKey) {
					if rootKey != chosenRoot {
						count++
					}
					chosenRoot, chosen = rootKey, reading.Pattern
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
	label := "verb"
	if table.Category != "" {
		label += ", " + strings.ToLower(table.Category)
	}
	if table.Bab != "" {
		label += ", bab " + table.Bab
	}
	return label
}

// presentRank puts headwords that write the present (after the past, with arabic.FormSeparator between them) before
// those that write the past alone.
func presentRank(headword string) int {
	if strings.Contains(headword, arabic.FormSeparator) {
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

// noPerson is the person of a form that has none: a participle or a noun.
const noPerson = 255

// personNumber is where a person is in sarf.Persons, as a place stores it.
func personNumber(personKey sarf.PersonKey) int {
	for number, person := range sarf.Persons {
		if person.Key == personKey {
			return number
		}
	}
	return noPerson
}
