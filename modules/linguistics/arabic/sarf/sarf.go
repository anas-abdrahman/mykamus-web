// Package sarf conjugates Arabic verbs by the rules of sarf. It is deterministic: the same verb always gives the same
// table, and every form comes from a rule written here, never from a guess (ADR-008). Verbs it cannot yet conjugate
// correctly are refused with a reason, not approximated.
//
// What it covers:
//   - sound and hamzated verbs of the bare triliteral (all six abwab) and of the derived forms II to VIII and X;
//   - weak verbs of the bare triliteral: mithal (وَعَدَ), ajwaf (قَالَ، بَاعَ، خَافَ) and naqis (دَعَا، رَمَى، سَعَى، رَضِيَ).
//
// For each: the past, the present indicative and the imperative for every person, and the active and passive
// participles; the verbal noun too for the derived forms, whose verbal nouns follow a rule.
package sarf

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// Kinds of verb, by their root letters.
const (
	Sound   = "salim"
	Hamzah  = "mahmuz"
	Mithal  = "mithal"
	Ajwaf   = "ajwaf"
	Naqis   = "naqis"
	unknown = 0 // a root letter that is waw or ya, but which one the dictionary does not show
)

// Verb is what the rules need: the three root letters (hamza written ء), the form (1 for the bare triliteral, 2 to 10
// for the derived forms) and, for form 1, the vowel of the middle letter in the past and in the present (its bab).
// Kind is Sound, Mithal, Ajwaf or Naqis; a sound verb with a hamza is conjugated as a sound one and spelt by spell.
type Verb struct {
	Form    int
	Kind    string
	Root    [3]rune
	Past    rune
	Present rune
	// Drops says that a mithal verb loses its waw in the present: وَعَدَ يَعِدُ, but وَجِلَ يَوْجَلُ.
	Drops bool
}

// RootText is the root written with spaces: "ك ت ب". A waw or ya the dictionary does not show is "و/ي".
func (v Verb) RootText() string {
	letters := make([]string, 3)
	for i, r := range v.Root {
		letters[i] = string(r)
		if r == unknown {
			letters[i] = "و/ي"
		}
	}
	return strings.Join(letters, " ")
}

func (v Verb) kind() string {
	if v.Kind == Sound && slices.Contains(v.Root[:], arabic.Hamza) {
		return Hamzah
	}
	return v.Kind
}

// Person is who does it, in the order sarf tables list them.
type Person struct {
	Key    string `json:"key"`
	Arabic string `json:"arabic"`
}

// Persons are the fourteen of the past and the present.
var Persons = []Person{
	{"3ms", "هُوَ"}, {"3md", "هُمَا"}, {"3mp", "هُمْ"},
	{"3fs", "هِيَ"}, {"3fd", "هُمَا"}, {"3fp", "هُنَّ"},
	{"2ms", "أَنْتَ"}, {"2md", "أَنْتُمَا"}, {"2mp", "أَنْتُمْ"},
	{"2fs", "أَنْتِ"}, {"2fd", "أَنْتُمَا"}, {"2fp", "أَنْتُنَّ"},
	{"1s", "أَنَا"}, {"1p", "نَحْنُ"},
}

// Cell is one form and who it is for.
type Cell struct {
	Person Person `json:"person"`
	Text   string `json:"text"`
}

// Table is a verb conjugated.
type Table struct {
	Form       int    `json:"form"`
	Kind       string `json:"kind"`
	Root       string `json:"root"`
	Past       []Cell `json:"past"`
	Present    []Cell `json:"present"`
	Imperative []Cell `json:"imperative"`
	// Active is the active participle (ism fa'il), Passive the passive one (ism maf'ul), Noun the verbal noun (masdar).
	// Noun is empty for form 1: its verbal nouns are learnt by hearing, not made by a rule. Passive is empty when it
	// depends on a root letter the dictionary does not show.
	Active  string `json:"active"`
	Passive string `json:"passive"`
	Noun    string `json:"noun"`
}

// An ending: the vowel on the last root letter, then what follows it.
type ending struct {
	vowel rune
	rest  string
}

var pastEndings = map[string]ending{
	"3ms": {arabic.Fatha, ""}, "3md": {arabic.Fatha, "ا"}, "3mp": {arabic.Damma, "وا"},
	"3fs": {arabic.Fatha, "تْ"}, "3fd": {arabic.Fatha, "تَا"}, "3fp": {arabic.Sukun, "نَ"},
	"2ms": {arabic.Sukun, "تَ"}, "2md": {arabic.Sukun, "تُمَا"}, "2mp": {arabic.Sukun, "تُمْ"},
	"2fs": {arabic.Sukun, "تِ"}, "2fd": {arabic.Sukun, "تُمَا"}, "2fp": {arabic.Sukun, "تُنَّ"},
	"1s": {arabic.Sukun, "تُ"}, "1p": {arabic.Sukun, "نَا"},
}

// presentEndings also say which letter comes first.
var presentEndings = map[string]struct {
	prefix rune
	ending
}{
	"3ms": {arabic.Ya, ending{arabic.Damma, ""}}, "3md": {arabic.Ya, ending{arabic.Fatha, "انِ"}}, "3mp": {arabic.Ya, ending{arabic.Damma, "ونَ"}},
	"3fs": {arabic.Ta, ending{arabic.Damma, ""}}, "3fd": {arabic.Ta, ending{arabic.Fatha, "انِ"}}, "3fp": {arabic.Ya, ending{arabic.Sukun, "نَ"}},
	"2ms": {arabic.Ta, ending{arabic.Damma, ""}}, "2md": {arabic.Ta, ending{arabic.Fatha, "انِ"}}, "2mp": {arabic.Ta, ending{arabic.Damma, "ونَ"}},
	"2fs": {arabic.Ta, ending{arabic.Kasra, "ينَ"}}, "2fd": {arabic.Ta, ending{arabic.Fatha, "انِ"}}, "2fp": {arabic.Ta, ending{arabic.Sukun, "نَ"}},
	"1s": {arabic.Hamza, ending{arabic.Damma, ""}}, "1p": {arabic.Nun, ending{arabic.Damma, ""}},
}

var imperativeEndings = map[string]ending{
	"2ms": {arabic.Sukun, ""}, "2md": {arabic.Fatha, "ا"}, "2mp": {arabic.Damma, "وا"},
	"2fs": {arabic.Kasra, "ي"}, "2fd": {arabic.Fatha, "ا"}, "2fp": {arabic.Sukun, "نَ"},
}

// attach writes the last root letter with its ending. When the letter is the one the ending starts with and would carry
// a sukun (سَكَنَ + ـْنَا), the two are written once with a shadda: سَكَنَّا.
func attach(before string, last rune, e ending) string {
	rest := []rune(e.rest)
	if e.vowel == arabic.Sukun && len(rest) > 0 && rest[0] == last {
		return s(before, last, arabic.Shadda, string(rest[1:]))
	}
	return s(before, last, e.vowel, e.rest)
}

func s(parts ...any) string {
	var b strings.Builder
	for _, part := range parts {
		switch p := part.(type) {
		case rune:
			b.WriteRune(p)
		case string:
			b.WriteString(p)
		}
	}
	return b.String()
}

// Refusal says why a verb is not conjugated.
type Refusal struct{ Reason string }

func (r Refusal) Error() string { return r.Reason }

// Reasons for refusing.
var (
	ErrWeak       = Refusal{"Kata kerja mu'tal jenis ini belum disokong."}
	ErrDoubled    = Refusal{"Kata kerja mudha'af belum disokong."}
	ErrAssimilate = Refusal{"Wazan ifta'ala dengan huruf ini berlaku ibdal; belum disokong."}
	ErrForm       = Refusal{"Wazan ini belum disokong."}
	ErrVowel      = Refusal{"Baris kata kerja tidak lengkap atau tidak dikenali."}
)

func isWeak(r rune) bool { return r == unknown || arabic.IsWeak(r) }

// Check refuses what the rules do not yet cover.
func (v Verb) Check() error {
	if v.Form < 1 || v.Form > 10 || v.Form == 9 {
		return ErrForm
	}
	switch v.Kind {
	case Mithal:
		return v.checkMithal()
	case Ajwaf:
		return v.checkAjwaf()
	case Naqis:
		return v.checkNaqis()
	}
	for _, r := range v.Root {
		if isWeak(r) {
			return ErrWeak
		}
	}
	if v.Root[1] == v.Root[2] {
		return ErrDoubled
	}
	if v.Form == 8 && slices.Contains(assimilating, v.Root[0]) {
		return ErrAssimilate
	}
	if v.Form == 7 && v.Root[0] == arabic.Nun {
		return ErrForm
	}
	if v.Form == 1 && (!arabic.IsVowel(v.Past) || !arabic.IsVowel(v.Present)) {
		return ErrVowel
	}
	return nil
}

// assimilating are the first root letters that change the ta of form 8 (اِصْطَبَرَ، اِتَّصَلَ، اِدَّعَى).
var assimilating = []rune{
	arabic.Ta, arabic.Tha, arabic.Dal, arabic.Thal, arabic.Zay, arabic.Sad, arabic.Dad, arabic.Tah, arabic.Zah, arabic.Hamza,
}

// stem is the present stem without its first letter and without the last root letter: كْتُ in يَكْتُبُ. middle is
// the vowel of the middle root letter, which the participles change.
func (v Verb) stem(middle rune) string {
	f, a := v.Root[0], v.Root[1]
	switch v.Form {
	case 1:
		return s(f, arabic.Sukun, a, middle)
	case 2:
		return s(f, arabic.Fatha, a, arabic.Shadda, middle)
	case 3:
		return s(f, arabic.Fatha, arabic.Alif, a, middle)
	case 4:
		return s(f, arabic.Sukun, a, middle)
	case 5:
		return s(arabic.Ta, arabic.Fatha, f, arabic.Fatha, a, arabic.Shadda, middle)
	case 6:
		return s(arabic.Ta, arabic.Fatha, f, arabic.Fatha, arabic.Alif, a, middle)
	case 7:
		return s(arabic.Nun, arabic.Sukun, f, arabic.Fatha, a, middle)
	case 8:
		return s(f, arabic.Sukun, arabic.Ta, arabic.Fatha, a, middle)
	case 10:
		return s(arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Fatha, f, arabic.Sukun, a, middle)
	}
	return ""
}

// presentMiddle is the vowel of the middle root letter in the present.
func (v Verb) presentMiddle() rune {
	switch v.Form {
	case 1:
		return v.Present
	case 5, 6:
		return arabic.Fatha
	}
	return arabic.Kasra
}

// past is the past without the last root letter: كَتَ in كَتَبَ.
func (v Verb) past() string {
	f, a := v.Root[0], v.Root[1]
	switch v.Form {
	case 1:
		return s(f, arabic.Fatha, a, v.Past)
	case 2:
		return s(f, arabic.Fatha, a, arabic.Shadda, arabic.Fatha)
	case 3:
		return s(f, arabic.Fatha, arabic.Alif, a, arabic.Fatha)
	case 4:
		return s(arabic.Hamza, arabic.Fatha, f, arabic.Sukun, a, arabic.Fatha)
	case 5:
		return s(arabic.Ta, arabic.Fatha, f, arabic.Fatha, a, arabic.Shadda, arabic.Fatha)
	case 6:
		return s(arabic.Ta, arabic.Fatha, f, arabic.Fatha, arabic.Alif, a, arabic.Fatha)
	case 7:
		return s(arabic.Alif, arabic.Kasra, arabic.Nun, arabic.Sukun, f, arabic.Fatha, a, arabic.Fatha)
	case 8:
		return s(arabic.Alif, arabic.Kasra, f, arabic.Sukun, arabic.Ta, arabic.Fatha, a, arabic.Fatha)
	case 10:
		return s(arabic.Alif, arabic.Kasra, arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Fatha, f, arabic.Sukun, a, arabic.Fatha)
	}
	return ""
}

// presentVowel is the vowel of the letter that marks the person: يُ for forms 2 to 4, يَ for the rest.
func (v Verb) presentVowel() rune {
	if v.Form >= 2 && v.Form <= 4 {
		return arabic.Damma
	}
	return arabic.Fatha
}

// shortImperatives are the imperatives heard without their hamza: خُذْ، كُلْ، مُرْ.
var shortImperatives = [][3]rune{{arabic.Hamza, arabic.Kha, arabic.Thal}, {arabic.Hamza, arabic.Kaf, arabic.Lam}, {arabic.Hamza, arabic.Mim, arabic.Ra}}

// imperative is the imperative without the last root letter.
func (v Verb) imperative() string {
	if v.Form == 1 && slices.Contains(shortImperatives, v.Root) {
		return s(v.Root[1], arabic.Damma)
	}
	if v.Kind == Mithal && v.Drops {
		return s(v.Root[1], v.Present)
	}
	stem := v.stem(v.presentMiddle())
	switch v.Form {
	case 1:
		if v.Present == arabic.Damma {
			return s(arabic.Alif, arabic.Damma, stem)
		}
		return s(arabic.Alif, arabic.Kasra, stem)
	case 4:
		return s(arabic.Hamza, arabic.Fatha, stem)
	case 7, 8, 10:
		return s(arabic.Alif, arabic.Kasra, stem)
	}
	return stem
}

func (v Verb) noun() string {
	f, a, l := v.Root[0], v.Root[1], v.Root[2]
	switch v.Form {
	case 2:
		return s(arabic.Ta, arabic.Fatha, f, arabic.Sukun, a, arabic.Kasra, arabic.Ya, l)
	case 3:
		return s(arabic.Mim, arabic.Damma, f, arabic.Fatha, arabic.Alif, a, arabic.Fatha, l, arabic.Fatha, arabic.TaMarbuta)
	case 4:
		return s(arabic.Hamza, arabic.Kasra, f, arabic.Sukun, a, arabic.Fatha, arabic.Alif, l)
	case 5:
		return s(arabic.Ta, arabic.Fatha, f, arabic.Fatha, a, arabic.Shadda, arabic.Damma, l)
	case 6:
		return s(arabic.Ta, arabic.Fatha, f, arabic.Fatha, arabic.Alif, a, arabic.Damma, l)
	case 7:
		return s(arabic.Alif, arabic.Kasra, arabic.Nun, arabic.Sukun, f, arabic.Kasra, a, arabic.Fatha, arabic.Alif, l)
	case 8:
		return s(arabic.Alif, arabic.Kasra, f, arabic.Sukun, arabic.Ta, arabic.Kasra, a, arabic.Fatha, arabic.Alif, l)
	case 10:
		return s(arabic.Alif, arabic.Kasra, arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Kasra, f, arabic.Sukun, a, arabic.Fatha, arabic.Alif, l)
	}
	return ""
}

// sound conjugates a verb whose root letters keep their place: sound, hamzated and mithal verbs.
func (v Verb) sound() Table {
	l := v.Root[2]
	table := Table{}
	past := v.past()
	stem := v.stem(v.presentMiddle())
	if v.Kind == Mithal && v.Drops {
		stem = s(v.Root[1], v.Present)
	}
	for _, person := range Persons {
		table.Past = append(table.Past, Cell{person, attach(past, l, pastEndings[person.Key])})
		e := presentEndings[person.Key]
		table.Present = append(table.Present, Cell{person, attach(s(e.prefix, v.presentVowel(), stem), l, e.ending)})
		if e, ok := imperativeEndings[person.Key]; ok {
			table.Imperative = append(table.Imperative, Cell{person, attach(v.imperative(), l, e)})
		}
	}

	f, a := v.Root[0], v.Root[1]
	if v.Form == 1 {
		table.Active = s(f, arabic.Fatha, arabic.Alif, a, arabic.Kasra, l)
		table.Passive = s(arabic.Mim, arabic.Fatha, f, arabic.Sukun, a, arabic.Damma, arabic.Waw, l)
	} else {
		table.Active = s(arabic.Mim, arabic.Damma, v.stem(arabic.Kasra), l)
		table.Passive = s(arabic.Mim, arabic.Damma, v.stem(arabic.Fatha), l)
		table.Noun = v.noun()
	}
	return table
}

// Conjugate writes the table of a verb, or says why it cannot.
func Conjugate(v Verb) (Table, error) {
	if v.Kind == "" {
		v.Kind = Sound
	}
	if err := v.Check(); err != nil {
		return Table{}, err
	}
	var table Table
	switch v.Kind {
	case Ajwaf:
		table = v.ajwaf()
	case Naqis:
		table = v.naqis()
	default:
		table = v.sound()
	}
	table.Form, table.Kind, table.Root = v.Form, v.kind(), v.RootText()
	for _, cells := range [][]Cell{table.Past, table.Present, table.Imperative} {
		for i := range cells {
			cells[i].Text = spell(cells[i].Text)
		}
	}
	table.Active, table.Passive, table.Noun = spell(table.Active), spell(table.Passive), spell(table.Noun)
	return table, nil
}
