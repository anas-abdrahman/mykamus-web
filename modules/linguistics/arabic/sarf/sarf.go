// Package sarf conjugates Arabic verbs by the rules of sarf. It is deterministic: the same verb always gives the same
// table, and every form comes from a rule written here, never from a guess (ADR-008). Verbs it cannot yet conjugate
// correctly are refused with a reason, not approximated.
//
// What it covers:
//   - sound and hamzated verbs of the bare triliteral (all six abwab) and of the derived forms II to VIII and X;
//   - weak verbs of the bare triliteral: mithal (وَعَدَ), ajwaf (قَالَ، بَاعَ، خَافَ) and naqis (دَعَا، رَمَى، سَعَى، رَضِيَ);
//   - weak verbs of the derived forms: ajwaf in IV, VII, VIII and X (أَقَامَ، اِخْتَارَ), naqis in II to X (أَعْطَى،
//     اِشْتَرَى), and a weak letter that keeps its place (قَوَّمَ، أَوْجَدَ);
//   - doubled verbs (mudha'af) of forms I, III, IV, VI, VII, VIII and X (مَدَّ، أَحَبَّ، اِسْتَمَرَّ);
//   - lafif, a naqis verb with a second weak letter: وَقَى يَقِي قِ، رَوَى يَرْوِي، اِسْتَوْلَى، أَوْفَى.
//
// For each: the past, the present (indicative, subjunctive and jussive), the imperative and the prohibition for every
// person, and the active and passive
// participles; the verbal noun too for the derived forms, whose verbal nouns follow a rule.
//
// The three root letters are called firstLetter, middleLetter and lastLetter: in sarf, fa', 'ain and lam al-fi'l.
package sarf

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// Kinds of verb, by their root letters.
const (
	Sound  = "salim"
	Hamzah = "mahmuz"
	Mithal = "mithal"
	Ajwaf  = "ajwaf"
	Naqis  = "naqis"
	Mudaaf = "mudhaaf"
	// Lafif names a naqis verb with a second weak letter (وَقَى، رَوَى، اِسْتَوْلَى); it is conjugated as naqis.
	Lafif = "lafif"

	// unknownWeakLetter is a root letter that is waw or ya, when the dictionary does not show which.
	unknownWeakLetter = 0
)

// The forms of a four-letter root (ruba'i), numbered after the ten of the three-letter root.
const (
	// FormQuadriliteral is فَعْلَلَ يُفَعْلِلُ: دَحْرَجَ، تَرْجَمَ، زَلْزَلَ.
	FormQuadriliteral = 11
	// FormQuadriliteralReflexive is تَفَعْلَلَ يَتَفَعْلَلُ: تَدَحْرَجَ، تَزَلْزَلَ.
	FormQuadriliteralReflexive = 12
	// FormQuadriliteralDoubled is اِفْعَلَلَّ يَفْعَلِلُّ, its last letter doubled: اِطْمَأَنَّ، اِقْشَعَرَّ، اِشْمَأَزَّ.
	FormQuadriliteralDoubled = 13
	// FormNineLengthened is اِفْعَالَّ يَفْعَالُّ, form IX with a long alif, said of colours and looks, made stronger:
	// اِدْهَامَّ، اِمْلَاسَّ، اِحْمَارَّ. It has three root letters.
	FormNineLengthened = 14
)

// Verb is what the rules need: the form (1 for the bare triliteral, 2 to 10 for the derived forms), the kind, the three
// root letters (a hamza written ء) and, for form 1, the vowel of the middle root letter in the past and in the present
// (its bab). A sound verb with a hamza is conjugated as a sound one and then spelt by spellWord.
type Verb struct {
	Form         int
	Kind         string
	Root         [3]rune
	PastVowel    rune
	PresentVowel rune
	// DropsWaw says that a mithal verb loses its waw in the present: وَعَدَ يَعِدُ, but وَجِلَ يَوْجَلُ.
	DropsWaw bool
	// FourthLetter is the last root letter of a four-letter root (forms 11 and 12), whose first three are in Root.
	FourthLetter rune
	// FirstLetterUnknown says the first root letter was taken into the ta of form 8 (اِتَّصَلَ، اِتَّخَذَ), so the
	// headword does not show whether it was a waw, a ya, a ta or a hamza. It is conjugated alike either way.
	FirstLetterUnknown bool
	// DropsHamza says that the present of رَأَى loses its hamza: يَرَى، رَ، يُرَى, while its past keeps it (رَأَيْتُ).
	DropsHamza bool
	// Masdar is the masdar of a bare verb as its entry writes it (فَرَح), without tanwin; no rule makes it.
	Masdar string
	// WrittenMajhul says the headword is the passive of this verb (أُغْمِيَ for أَغْمَى), as the dictionary writes it.
	WrittenMajhul bool
	// ActiveUnknown says only the passive is known: a bare verb written in the passive does not show its bab.
	ActiveUnknown bool
}

// isQuadriliteral reports whether the verb has a four-letter root.
func (verb Verb) isQuadriliteral() bool {
	return verb.Form == FormQuadriliteral || verb.Form == FormQuadriliteralReflexive || verb.Form == FormQuadriliteralDoubled
}

func (verb Verb) firstLetter() rune  { return verb.Root[0] }
func (verb Verb) middleLetter() rune { return verb.Root[1] }

// thirdLetter is the third root letter of a four-letter root.
func (verb Verb) thirdLetter() rune { return verb.Root[2] }

func (verb Verb) lastLetter() rune {
	if verb.isQuadriliteral() {
		return verb.FourthLetter
	}
	return verb.Root[2]
}

// rootLetters are all the root letters, three or four.
func (verb Verb) rootLetters() []rune {
	if verb.isQuadriliteral() {
		return []rune{verb.Root[0], verb.Root[1], verb.Root[2], verb.FourthLetter}
	}
	return verb.Root[:]
}

// RootText is the root written with spaces: "ك ت ب". A waw or ya the dictionary does not show is "و/ي".
func (verb Verb) RootText() string {
	letters := verb.rootLetters()
	written := make([]string, len(letters))
	for index, rootLetter := range letters {
		written[index] = string(rootLetter)
		if rootLetter == unknownWeakLetter {
			written[index] = "و/ي"
		}
	}
	if verb.FirstLetterUnknown {
		written[0] = "و/ي/ت/ء"
	}
	return strings.Join(written, " ")
}

// kindName is the kind shown to readers: a sound verb with a hamza is named mahmuz.
func (verb Verb) kindName() string {
	if verb.Kind == Sound && slices.Contains(verb.rootLetters(), arabic.Hamza) {
		return Hamzah
	}
	if verb.Kind == Naqis && (arabic.IsWeak(verb.firstLetter()) || arabic.IsWeak(verb.middleLetter())) {
		return Lafif
	}
	return verb.Kind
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

// forEachWord rewrites every form of the table.
func (table *Table) forEachWord(rewrite func(string) string) {
	for _, cells := range [][]Cell{table.Past, table.Present, table.Imperative, table.PassivePast, table.PassivePresent} {
		for index := range cells {
			cells[index].Text = rewrite(cells[index].Text)
		}
	}
	table.Active, table.Passive, table.Noun = rewrite(table.Active), rewrite(table.Passive), rewrite(table.Noun)
}

// Cell is one form and who it is for.
type Cell struct {
	Person Person `json:"person"`
	Text   string `json:"text"`
}

// Table is a verb conjugated.
type Table struct {
	Form int `json:"form"`
	// Category names the form as sarf books do ("Thulathi mazid, two letters added"), and Bab the bab of a bare verb (نَصَرَ).
	Category   string `json:"category"`
	Bab        string `json:"bab,omitempty"`
	Kind       string `json:"kind"`
	Root       string `json:"root"`
	Past       []Cell `json:"past"`
	Present    []Cell `json:"present"`
	Imperative []Cell `json:"imperative"`
	// Subjunctive is the present after لَنْ (mansub), Jussive after لَمْ (majzum), and Prohibition is لَا with the
	// jussive of the second person (nahi).
	Subjunctive []Cell `json:"subjunctive"`
	Jussive     []Cell `json:"jussive"`
	Prohibition []Cell `json:"prohibition"`
	// PassivePast and PassivePresent are the passive (majhul): كُتِبَ، يُكْتَبُ. Empty for form 7, which has none.
	PassivePast    []Cell `json:"passive_past"`
	PassivePresent []Cell `json:"passive_present"`
	// Pattern is the verb weighed with ف ع ل (its wazan and bab): فَعَلَ - يَفْعُلُ.
	Pattern string `json:"pattern"`
	// Place is the noun of place and time (مَكْتَب), Instance the noun of once (ضَرْبَة), Manner the noun of manner
	// (جِلْسَة), Elative and ElativeFeminine the noun of preference (أَكْبَر، كُبْرَى). Empty where no rule makes one.
	Place           string `json:"place"`
	MimiMasdar      string `json:"mimi_masdar"`
	Instance        string `json:"instance"`
	Manner          string `json:"manner"`
	Elative         string `json:"elative"`
	ElativeFeminine string `json:"elative_feminine"`
	// Notes say, in plain Malay, why the verb is conjugated as it is, with examples from this table.
	Notes []Note `json:"notes"`

	// Emphatic is the present and the imperative with the emphatic nun (لَيَكْتُبَنَّ، اُكْتُبَنَّ).
	Emphatic Emphatic `json:"emphatic"`

	// ActiveForms and PassiveForms are the participles for one, two and many, men and women.
	ActiveForms  *Declension `json:"active_forms,omitempty"`
	PassiveForms *Declension `json:"passive_forms,omitempty"`

	// Wonder is the verb of wonder (مَا أَكْرَمَهُ، أَكْرِمْ بِهِ), said only of a meaning that can be more or less.
	Wonder *Wonder `json:"wonder,omitempty"`

	// Line is the tasrif istilahi, one word after the other.
	Line []Part `json:"line,omitempty"`

	// PhraseVerb is set when the headword is a verb with what goes with it (اِبْتَعَدَ (عن)، اِتَّسَعَ لِـ): the words
	// read as the verb this table is of.
	PhraseVerb string `json:"phrase_verb,omitempty"`

	// Majhul says the headword is written in the passive; ActiveUnknown that only the passive can be shown.
	Majhul        bool `json:"majhul,omitempty"`
	ActiveUnknown bool `json:"active_unknown,omitempty"`
	// Active is the active participle (ism fa'il), Passive the passive one (ism maf'ul), Noun the verbal noun (masdar).
	// Noun is empty for form 1: its verbal nouns are learnt by hearing, not made by a rule. Passive is empty when it
	// depends on a root letter the dictionary does not show.
	Active  string `json:"active"`
	Passive string `json:"passive"`
	Noun    string `json:"noun"`
}

// personEnding is what follows the last root letter for one person: the vowel on that letter, then the rest.
type personEnding struct {
	vowel rune
	rest  string
}

var pastEndings = map[string]personEnding{
	"3ms": {arabic.Fatha, ""}, "3md": {arabic.Fatha, "ا"}, "3mp": {arabic.Damma, "وا"},
	"3fs": {arabic.Fatha, "تْ"}, "3fd": {arabic.Fatha, "تَا"}, "3fp": {arabic.Sukun, "نَ"},
	"2ms": {arabic.Sukun, "تَ"}, "2md": {arabic.Sukun, "تُمَا"}, "2mp": {arabic.Sukun, "تُمْ"},
	"2fs": {arabic.Sukun, "تِ"}, "2fd": {arabic.Sukun, "تُمَا"}, "2fp": {arabic.Sukun, "تُنَّ"},
	"1s": {arabic.Sukun, "تُ"}, "1p": {arabic.Sukun, "نَا"},
}

// presentPersonEnding also says which letter the present starts with for that person.
type presentPersonEnding struct {
	prefixLetter rune
	personEnding
}

var presentEndings = map[string]presentPersonEnding{
	"3ms": {arabic.Ya, personEnding{arabic.Damma, ""}},
	"3md": {arabic.Ya, personEnding{arabic.Fatha, "انِ"}},
	"3mp": {arabic.Ya, personEnding{arabic.Damma, "ونَ"}},
	"3fs": {arabic.Ta, personEnding{arabic.Damma, ""}},
	"3fd": {arabic.Ta, personEnding{arabic.Fatha, "انِ"}},
	"3fp": {arabic.Ya, personEnding{arabic.Sukun, "نَ"}},
	"2ms": {arabic.Ta, personEnding{arabic.Damma, ""}},
	"2md": {arabic.Ta, personEnding{arabic.Fatha, "انِ"}},
	"2mp": {arabic.Ta, personEnding{arabic.Damma, "ونَ"}},
	"2fs": {arabic.Ta, personEnding{arabic.Kasra, "ينَ"}},
	"2fd": {arabic.Ta, personEnding{arabic.Fatha, "انِ"}},
	"2fp": {arabic.Ta, personEnding{arabic.Sukun, "نَ"}},
	"1s":  {arabic.Hamza, personEnding{arabic.Damma, ""}},
	"1p":  {arabic.Nun, personEnding{arabic.Damma, ""}},
}

var imperativeEndings = map[string]personEnding{
	"2ms": {arabic.Sukun, ""}, "2md": {arabic.Fatha, "ا"}, "2mp": {arabic.Damma, "وا"},
	"2fs": {arabic.Kasra, "ي"}, "2fd": {arabic.Fatha, "ا"}, "2fp": {arabic.Sukun, "نَ"},
}

// attachEnding writes the last root letter with a person's ending. When the letter is the one the ending starts with
// and would carry a sukun (سَكَنَ + ـْنَا), the two are written once with a shadda: سَكَنَّا.
func attachEnding(written string, lastRootLetter rune, ending personEnding) string {
	rest := []rune(ending.rest)
	if ending.vowel == arabic.Sukun && len(rest) > 0 && rest[0] == lastRootLetter {
		return compose(written, lastRootLetter, arabic.Shadda, string(rest[1:]))
	}
	return compose(written, lastRootLetter, ending.vowel, ending.rest)
}

// compose writes letters, marks and pieces of words one after another.
func compose(pieces ...any) string {
	var word strings.Builder
	for _, piece := range pieces {
		switch value := piece.(type) {
		case rune:
			word.WriteRune(value)
		case string:
			word.WriteString(value)
		}
	}
	return word.String()
}

// Refusal says why a verb is not conjugated.
type Refusal struct{ Reason string }

func (refusal Refusal) Error() string { return refusal.Reason }

// Reasons for refusing.
var (
	ErrWeak    = Refusal{"Kata kerja mu'tal jenis ini belum disokong."}
	ErrDoubled = Refusal{"Kata kerja mudha'af belum disokong."}
	ErrForm    = Refusal{"Wazan ini belum disokong."}
	ErrVowel   = Refusal{"Baris kata kerja tidak lengkap atau tidak dikenali."}
)

func isWeakRootLetter(rootLetter rune) bool {
	return rootLetter == unknownWeakLetter || arabic.IsWeak(rootLetter)
}

// Check refuses what the rules do not yet cover.
func (verb Verb) Check() error {
	if verb.isQuadriliteral() {
		return verb.checkQuadriliteral()
	}
	isFormNine := verb.Form == 9 || verb.Form == FormNineLengthened
	if verb.Form < 1 || (verb.Form > 10 && verb.Form != FormNineLengthened) || (isFormNine && verb.Kind != Mudaaf) {
		return ErrForm
	}
	switch {
	case verb.Kind == Mithal:
		return verb.checkMithal()
	case verb.Kind == Ajwaf && verb.Form == 1:
		return verb.checkAjwaf()
	case verb.Kind == Ajwaf:
		return verb.checkAjwafDerived()
	case verb.Kind == Naqis && verb.Form == 1:
		return verb.checkNaqis()
	case verb.Kind == Naqis:
		return verb.checkNaqisDerived()
	case verb.Kind == Mudaaf:
		return verb.checkMudaaf()
	}
	for rootIndex, rootLetter := range verb.Root {
		if isWeakRootLetter(rootLetter) && !verb.keepsWeakLetter(rootIndex) {
			return ErrWeak
		}
	}
	if verb.middleLetter() == verb.lastLetter() && !slices.Contains(soundDoubledForms, verb.Form) {
		return ErrDoubled
	}
	if verb.Form == 7 && verb.firstLetter() == arabic.Nun {
		return ErrForm
	}
	if verb.Form == 1 && (!arabic.IsVowel(verb.PastVowel) || !arabic.IsVowel(verb.PresentVowel)) {
		return ErrVowel
	}
	return nil
}

// presentStem is the present without the letter that marks the person and without the last root letter: كْتُ in
// يَكْتُبُ. middleVowel is the vowel of the middle root letter, which the participles change.
func (verb Verb) presentStem(middleVowel rune) string {
	first, middle := verb.firstLetter(), verb.middleLetter()
	switch verb.Form {
	case 1:
		return compose(first, arabic.Sukun, middle, middleVowel)
	case 2:
		return compose(first, arabic.Fatha, middle, arabic.Shadda, middleVowel)
	case 3:
		return compose(first, arabic.Fatha, arabic.Alif, middle, middleVowel)
	case 4:
		return compose(first, arabic.Sukun, middle, middleVowel)
	case 5:
		return compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Shadda, middleVowel)
	case 6:
		return compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, arabic.Alif, middle, middleVowel)
	case 7:
		return compose(arabic.Nun, arabic.Sukun, first, arabic.Fatha, middle, middleVowel)
	case 8:
		return compose(first, arabic.Sukun, arabic.Ta, arabic.Fatha, middle, middleVowel)
	case 9:
		return compose(first, arabic.Sukun, middle, arabic.Fatha, verb.lastLetter(), middleVowel)
	case 10:
		return compose(arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Fatha, first, arabic.Sukun, middle, middleVowel)
	case FormNineLengthened:
		return compose(first, arabic.Sukun, middle, arabic.Fatha, arabic.Alif, verb.lastLetter(), middleVowel)
	case FormQuadriliteral:
		return compose(first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), middleVowel)
	case FormQuadriliteralReflexive:
		return compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), middleVowel)
	case FormQuadriliteralDoubled:
		return compose(first, arabic.Sukun, middle, arabic.Fatha, verb.thirdLetter(), arabic.Sukun, verb.lastLetter(),
			middleVowel)
	}
	return ""
}

// presentMiddleVowel is the vowel of the middle root letter in the present.
func (verb Verb) presentMiddleVowel() rune {
	switch verb.Form {
	case 1:
		return verb.PresentVowel
	case 5, 6, FormQuadriliteralReflexive:
		return arabic.Fatha
	}
	return arabic.Kasra
}

// pastStem is the past without the last root letter: كَتَ in كَتَبَ.
func (verb Verb) pastStem() string {
	first, middle := verb.firstLetter(), verb.middleLetter()
	switch verb.Form {
	case 1:
		return compose(first, arabic.Fatha, middle, verb.PastVowel)
	case 2:
		return compose(first, arabic.Fatha, middle, arabic.Shadda, arabic.Fatha)
	case 3:
		return compose(first, arabic.Fatha, arabic.Alif, middle, arabic.Fatha)
	case 4:
		return compose(arabic.Hamza, arabic.Fatha, first, arabic.Sukun, middle, arabic.Fatha)
	case 5:
		return compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Shadda, arabic.Fatha)
	case 6:
		return compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, arabic.Alif, middle, arabic.Fatha)
	case 7:
		return compose(arabic.Alif, arabic.Kasra, arabic.Nun, arabic.Sukun, first, arabic.Fatha, middle, arabic.Fatha)
	case 8:
		return compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, arabic.Ta, arabic.Fatha, middle, arabic.Fatha)
	case 9:
		return compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Fatha, verb.lastLetter(), arabic.Fatha)
	case 10:
		return compose(arabic.Alif, arabic.Kasra, arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Fatha, first, arabic.Sukun,
			middle, arabic.Fatha)
	case FormNineLengthened:
		return compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Fatha, arabic.Alif, verb.lastLetter(),
			arabic.Fatha)
	case FormQuadriliteral:
		return compose(first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), arabic.Fatha)
	case FormQuadriliteralReflexive:
		return compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), arabic.Fatha)
	case FormQuadriliteralDoubled:
		return compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Fatha, verb.thirdLetter(),
			arabic.Sukun, verb.lastLetter(), arabic.Fatha)
	}
	return ""
}

// prefixVowel is the vowel of the letter that marks the person in the present: يُ for forms 2 to 4 and the
// four-letter فَعْلَلَ (يُدَحْرِجُ), يَ for the rest.
func (verb Verb) prefixVowel() rune {
	if (verb.Form >= 2 && verb.Form <= 4) || verb.Form == FormQuadriliteral {
		return arabic.Damma
	}
	return arabic.Fatha
}

// heardImperatives are the imperatives heard without their hamza: خُذْ، كُلْ، مُرْ.
var heardImperatives = [][3]rune{
	{arabic.Hamza, arabic.Kha, arabic.Thal}, {arabic.Hamza, arabic.Kaf, arabic.Lam}, {arabic.Hamza, arabic.Mim, arabic.Ra},
}

// imperativeStem is the imperative without the last root letter.
func (verb Verb) imperativeStem() string {
	if verb.Form == 1 && slices.Contains(heardImperatives, verb.Root) {
		return compose(verb.middleLetter(), arabic.Damma)
	}
	if verb.Kind == Mithal && verb.DropsWaw {
		return compose(verb.middleLetter(), verb.PresentVowel)
	}
	stem := verb.presentStem(verb.presentMiddleVowel())
	switch verb.Form {
	case 1:
		if verb.PresentVowel == arabic.Damma {
			return compose(arabic.Alif, arabic.Damma, stem)
		}
		return compose(arabic.Alif, arabic.Kasra, stem)
	case 4:
		return compose(arabic.Hamza, arabic.Fatha, stem)
	case 7, 8, 9, 10, FormQuadriliteralDoubled, FormNineLengthened:
		return compose(arabic.Alif, arabic.Kasra, stem)
	}
	return stem
}

// verbalNoun is the masdar of a derived form, which follows a rule.
func (verb Verb) verbalNoun() string {
	first, middle, last := verb.firstLetter(), verb.middleLetter(), verb.lastLetter()
	switch verb.Form {
	case 2:
		return compose(arabic.Ta, arabic.Fatha, first, arabic.Sukun, middle, arabic.Kasra, arabic.Ya, last)
	case 3:
		return compose(arabic.Mim, arabic.Damma, first, arabic.Fatha, arabic.Alif, middle, arabic.Fatha, last, arabic.Fatha,
			arabic.TaMarbuta)
	case 4:
		return compose(arabic.Hamza, arabic.Kasra, first, arabic.Sukun, middle, arabic.Fatha, arabic.Alif, last)
	case 5:
		return compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Shadda, arabic.Damma, last)
	case 6:
		return compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, arabic.Alif, middle, arabic.Damma, last)
	case 7:
		return compose(arabic.Alif, arabic.Kasra, arabic.Nun, arabic.Sukun, first, arabic.Kasra, middle, arabic.Fatha,
			arabic.Alif, last)
	case 8:
		return compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, arabic.Ta, arabic.Kasra, middle, arabic.Fatha,
			arabic.Alif, last)
	case 10:
		return compose(arabic.Alif, arabic.Kasra, arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Kasra, first, arabic.Sukun,
			middle, arabic.Fatha, arabic.Alif, last)
	case FormQuadriliteral:
		return compose(first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), arabic.Fatha, last, arabic.Fatha,
			arabic.TaMarbuta)
	case FormQuadriliteralReflexive:
		return compose(arabic.Ta, arabic.Fatha, first, arabic.Fatha, middle, arabic.Sukun, verb.thirdLetter(), arabic.Damma,
			last)
	case 9:
		return compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Kasra, last, arabic.Fatha, arabic.Alif,
			last)
	case FormNineLengthened:
		// اِفْعِيلَال: اِدْهِيمَام، اِحْمِيرَار
		return compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Kasra, arabic.Ya, last, arabic.Fatha,
			arabic.Alif, last)
	case FormQuadriliteralDoubled:
		// اِفْعِلَّال: اِقْشِعْرَار، اِطْمِئْنَان
		return compose(arabic.Alif, arabic.Kasra, first, arabic.Sukun, middle, arabic.Kasra, verb.thirdLetter(), arabic.Sukun,
			last, arabic.Fatha, arabic.Alif, last)
	}
	return ""
}

// conjugateSound conjugates a verb whose root letters keep their place: sound, hamzated and mithal verbs.
func (verb Verb) conjugateSound() Table {
	last := verb.lastLetter()
	table := Table{}
	pastStem := verb.pastStem()
	presentStem := verb.presentStem(verb.presentMiddleVowel())
	if verb.Kind == Mithal && verb.DropsWaw {
		presentStem = compose(verb.middleLetter(), verb.PresentVowel)
	}
	for _, person := range Persons {
		table.Past = append(table.Past, Cell{person, attachEnding(pastStem, last, pastEndings[person.Key])})

		presentEnding := presentEndings[person.Key]
		present := compose(presentEnding.prefixLetter, verb.prefixVowel(), presentStem)
		table.Present = append(table.Present, Cell{person, attachEnding(present, last, presentEnding.personEnding)})

		if imperativeEnding, isSecondPerson := imperativeEndings[person.Key]; isSecondPerson {
			table.Imperative = append(table.Imperative,
				Cell{person, attachEnding(verb.imperativeStem(), last, imperativeEnding)})
		}
	}

	first, middle := verb.firstLetter(), verb.middleLetter()
	if verb.Form == 1 {
		table.Active = compose(first, arabic.Fatha, arabic.Alif, middle, arabic.Kasra, last)
		table.Passive = compose(arabic.Mim, arabic.Fatha, first, arabic.Sukun, middle, arabic.Damma, arabic.Waw, last)
	} else {
		table.Active = compose(arabic.Mim, arabic.Damma, verb.presentStem(arabic.Kasra), last)
		table.Passive = compose(arabic.Mim, arabic.Damma, verb.presentStem(arabic.Fatha), last)
		table.Noun = verb.verbalNoun()
	}
	return table
}

// Conjugate writes the table of a verb, with the nouns made from it, or says why it cannot.
func Conjugate(verb Verb) (Table, error) {
	table, err := conjugateTable(verb)
	if err != nil {
		return Table{}, err
	}
	if verb.Kind == "" {
		verb.Kind = Sound
	}
	verb.addNouns(&table)
	table.Notes = verb.explain(table)
	if verb.Masdar != "" && verb.Form == 1 {
		table.Noun = arabic.Normal(verb.Masdar)
	}
	table.Line = table.Istilahi()
	table.Wonder = verb.wonder(table)
	if table.Active != "" {
		table.ActiveForms = decline(table.Active)
	}
	if table.Passive != "" {
		table.PassiveForms = decline(table.Passive)
	}
	if verb.WrittenMajhul {
		table.Majhul = true
		table.Notes = append([]Note{verb.majhulEntryNote(table)}, table.Notes...)
	}
	if verb.ActiveUnknown {
		table.ActiveUnknown = true
		table.keepPassiveOnly()
		// Without the active, a weak letter not shown leaves the participle unknown: دُعِيَ is مَدْعُوّ, رُمِيَ is مَرْمِيّ.
		if slices.Contains(verb.rootLetters(), unknownWeakLetter) {
			table.Passive = ""
		}
		table.Notes = []Note{verb.majhulEntryNote(table)}
	}
	return table, nil
}

// conjugateTable writes the verb's own forms: its tenses, moods, imperative, participles and verbal noun.
func conjugateTable(verb Verb) (Table, error) {
	if verb.Kind == "" {
		verb.Kind = Sound
	}
	if err := verb.Check(); err != nil {
		return Table{}, err
	}
	var table Table
	switch {
	case verb.Kind == Ajwaf && verb.Form == 1:
		table = verb.conjugateAjwaf()
	case verb.Kind == Ajwaf:
		table = verb.conjugateAjwafDerived()
	case verb.Kind == Naqis && verb.Form == 1:
		table = verb.conjugateNaqis()
	case verb.Kind == Naqis:
		table = verb.conjugateNaqisDerived()
	case verb.Kind == Mudaaf:
		table = verb.conjugateMudaaf()
	default:
		table = verb.conjugateSound()
	}
	table.Form, table.Kind, table.Root = verb.Form, verb.kindName(), verb.RootText()
	table.Category, table.Bab = Category(verb.Form), verb.bab()
	table.PassivePast, table.PassivePresent = verb.conjugatePassive()
	// Every form is written whole first; then the ta of form 8 takes in its first letter, and then each word is spelt.
	table.forEachWord(func(word string) string { return spellWord(verb.assimilateFormEight(word)) })
	verb.addMoods(&table)
	verb.addEmphatic(&table)
	return table, nil
}
