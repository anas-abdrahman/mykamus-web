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
)

// Marks.
const (
	fatha       = 'َ'
	damma       = 'ُ'
	kasra       = 'ِ'
	shadda      = 'ّ'
	sukun       = 'ْ'
	tanwinKasra = 'ٍ'
)

// Letters that the rules write. hamza is written bare while a word is made; spell gives it its seat at the end.
const (
	alif  = 'ا'
	hamza = 'ء'
	waw   = 'و'
	ya    = 'ي'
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
	if v.Kind == Sound && slices.Contains(v.Root[:], hamza) {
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
type ending struct{ vowel, rest string }

var pastEndings = map[string]ending{
	"3ms": {"َ", ""}, "3md": {"َ", "ا"}, "3mp": {"ُ", "وا"},
	"3fs": {"َ", "تْ"}, "3fd": {"َ", "تَا"}, "3fp": {"ْ", "نَ"},
	"2ms": {"ْ", "تَ"}, "2md": {"ْ", "تُمَا"}, "2mp": {"ْ", "تُمْ"},
	"2fs": {"ْ", "تِ"}, "2fd": {"ْ", "تُمَا"}, "2fp": {"ْ", "تُنَّ"},
	"1s": {"ْ", "تُ"}, "1p": {"ْ", "نَا"},
}

// presentEndings also say which letter comes first.
var presentEndings = map[string]struct {
	prefix rune
	ending
}{
	"3ms": {'ي', ending{"ُ", ""}}, "3md": {'ي', ending{"َ", "انِ"}}, "3mp": {'ي', ending{"ُ", "ونَ"}},
	"3fs": {'ت', ending{"ُ", ""}}, "3fd": {'ت', ending{"َ", "انِ"}}, "3fp": {'ي', ending{"ْ", "نَ"}},
	"2ms": {'ت', ending{"ُ", ""}}, "2md": {'ت', ending{"َ", "انِ"}}, "2mp": {'ت', ending{"ُ", "ونَ"}},
	"2fs": {'ت', ending{"ِ", "ينَ"}}, "2fd": {'ت', ending{"َ", "انِ"}}, "2fp": {'ت', ending{"ْ", "نَ"}},
	"1s": {hamza, ending{"ُ", ""}}, "1p": {'ن', ending{"ُ", ""}},
}

var imperativeEndings = map[string]ending{
	"2ms": {"ْ", ""}, "2md": {"َ", "ا"}, "2mp": {"ُ", "وا"},
	"2fs": {"ِ", "ي"}, "2fd": {"َ", "ا"}, "2fp": {"ْ", "نَ"},
}

// attach writes the last root letter with its ending. When the letter is the one the ending starts with and would carry
// a sukun (سَكَنَ + ـْنَا), the two are written once with a shadda: سَكَنَّا.
func attach(before string, last rune, e ending) string {
	rest := []rune(e.rest)
	if e.vowel == string(sukun) && len(rest) > 0 && rest[0] == last {
		return before + string(last) + string(shadda) + string(rest[1:])
	}
	return before + string(last) + e.vowel + e.rest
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

// weak letters.
const weak = "اويى"

func isWeak(r rune) bool { return r == unknown || strings.ContainsRune(weak, r) }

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
	if v.Form == 8 && strings.ContainsRune("تثدذزصضطظء", v.Root[0]) {
		return ErrAssimilate
	}
	if v.Form == 7 && v.Root[0] == 'ن' {
		return ErrForm
	}
	if v.Form == 1 && (!vowel(v.Past) || !vowel(v.Present)) {
		return ErrVowel
	}
	return nil
}

func vowel(r rune) bool { return r == fatha || r == damma || r == kasra }

// stem is the present stem without its first letter and without the last root letter: كْتُ in يَكْتُبُ. middle is
// the vowel of the middle root letter, which the participles change.
func (v Verb) stem(middle rune) string {
	f, a := v.Root[0], v.Root[1]
	switch v.Form {
	case 1:
		return s(f, sukun, a, middle)
	case 2:
		return s(f, fatha, a, shadda, middle)
	case 3:
		return s(f, fatha, alif, a, middle)
	case 4:
		return s(f, sukun, a, middle)
	case 5:
		return s('ت', fatha, f, fatha, a, shadda, middle)
	case 6:
		return s('ت', fatha, f, fatha, alif, a, middle)
	case 7:
		return s('ن', sukun, f, fatha, a, middle)
	case 8:
		return s(f, sukun, 'ت', fatha, a, middle)
	case 10:
		return s('س', sukun, 'ت', fatha, f, sukun, a, middle)
	}
	return ""
}

// presentMiddle is the vowel of the middle root letter in the present.
func (v Verb) presentMiddle() rune {
	switch v.Form {
	case 1:
		return v.Present
	case 5, 6:
		return fatha
	}
	return kasra
}

// past is the past without the last root letter: كَتَ in كَتَبَ.
func (v Verb) past() string {
	f, a := v.Root[0], v.Root[1]
	switch v.Form {
	case 1:
		return s(f, fatha, a, v.Past)
	case 2:
		return s(f, fatha, a, shadda, fatha)
	case 3:
		return s(f, fatha, alif, a, fatha)
	case 4:
		return s(hamza, fatha, f, sukun, a, fatha)
	case 5:
		return s('ت', fatha, f, fatha, a, shadda, fatha)
	case 6:
		return s('ت', fatha, f, fatha, alif, a, fatha)
	case 7:
		return s(alif, kasra, 'ن', sukun, f, fatha, a, fatha)
	case 8:
		return s(alif, kasra, f, sukun, 'ت', fatha, a, fatha)
	case 10:
		return s(alif, kasra, 'س', sukun, 'ت', fatha, f, sukun, a, fatha)
	}
	return ""
}

// presentVowel is the vowel of the letter that marks the person: يُ for forms 2 to 4, يَ for the rest.
func (v Verb) presentVowel() rune {
	if v.Form >= 2 && v.Form <= 4 {
		return damma
	}
	return fatha
}

// shortImperatives are the imperatives heard without their hamza: خُذْ، كُلْ، مُرْ.
var shortImperatives = [][3]rune{{hamza, 'خ', 'ذ'}, {hamza, 'ك', 'ل'}, {hamza, 'م', 'ر'}}

// imperative is the imperative without the last root letter.
func (v Verb) imperative() string {
	if v.Form == 1 && slices.Contains(shortImperatives, v.Root) {
		return s(v.Root[1], damma)
	}
	if v.Kind == Mithal && v.Drops {
		return s(v.Root[1], v.Present)
	}
	stem := v.stem(v.presentMiddle())
	switch v.Form {
	case 1:
		if v.Present == damma {
			return s(alif, damma, stem)
		}
		return s(alif, kasra, stem)
	case 4:
		return s(hamza, fatha, stem)
	case 7, 8, 10:
		return s(alif, kasra, stem)
	}
	return stem
}

func (v Verb) noun() string {
	f, a, l := v.Root[0], v.Root[1], v.Root[2]
	switch v.Form {
	case 2:
		return s('ت', fatha, f, sukun, a, kasra, 'ي', l)
	case 3:
		return s('م', damma, f, fatha, alif, a, fatha, l, fatha, 'ة')
	case 4:
		return s(hamza, kasra, f, sukun, a, fatha, alif, l)
	case 5:
		return s('ت', fatha, f, fatha, a, shadda, damma, l)
	case 6:
		return s('ت', fatha, f, fatha, alif, a, damma, l)
	case 7:
		return s(alif, kasra, 'ن', sukun, f, kasra, a, fatha, alif, l)
	case 8:
		return s(alif, kasra, f, sukun, 'ت', kasra, a, fatha, alif, l)
	case 10:
		return s(alif, kasra, 'س', sukun, 'ت', kasra, f, sukun, a, fatha, alif, l)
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
		table.Active = s(f, fatha, alif, a, kasra, l)
		table.Passive = s('م', fatha, f, sukun, a, damma, 'و', l)
	} else {
		table.Active = s('م', damma, v.stem(kasra), l)
		table.Passive = s('م', damma, v.stem(fatha), l)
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

func isMark(r rune) bool { return r >= 'ً' && r <= 'ْ' }

// Normal writes the marks on each letter in one order, shadda first, so that the same word is always the same text.
func Normal(text string) string {
	runes := []rune(text)
	out := make([]rune, 0, len(runes))
	for i := 0; i < len(runes); {
		out = append(out, runes[i])
		j := i + 1
		for j < len(runes) && isMark(runes[j]) {
			j++
		}
		marks := slices.Clone(runes[i+1 : j])
		slices.SortStableFunc(marks, func(x, y rune) int {
			if x == shadda {
				return -1
			}
			if y == shadda {
				return 1
			}
			return 0
		})
		out = append(out, marks...)
		i = j
	}
	return string(out)
}
