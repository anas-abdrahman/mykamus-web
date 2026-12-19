package mizan

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// The kinds of noun a heard pattern may be.
const (
	SifatMusyabbahah = "sifat musyabbahah"
	Mubalaghah       = "sighah mubalaghah"
	IsmAlat          = "ism alat"
	Masdar           = "masdar"
	IsmTafdil        = "ism tafdil"
)

// Pattern is a pattern of the three-letter root that is heard, not ruled, and the kinds of noun it makes. A pattern
// shared by several kinds names them all; which one a word is depends on the word.
type Pattern struct {
	Text  string
	Kinds []string
	// Shape is how the pattern is written when it differs from Text: a weak last root letter merges with the ya or
	// waw of فَعِيل and فَعُول, so غَنِيّ is written فَعِلّ and عَدُوّ فَعُلّ. Such a root ends in و or ي.
	Shape string
}

// shape is what a word is matched against.
func (pattern Pattern) shape() string {
	if pattern.Shape != "" {
		return pattern.Shape
	}
	return pattern.Text
}

// write makes a pattern from its letters and marks.
func write(pieces ...any) string { return arabic.Normal(arabic.Compose(pieces...)) }

const (
	fa, ain, lam                = arabic.Fa, arabic.Ain, arabic.Lam
	fatha, damma, kasra, sukun  = arabic.Fatha, arabic.Damma, arabic.Kasra, arabic.Sukun
	shadda, alif, ya, waw, mim  = arabic.Shadda, arabic.Alif, arabic.Ya, arabic.Waw, arabic.Mim
	taMarbuta, nun, hamzaOnAlif = arabic.TaMarbuta, arabic.Nun, arabic.HamzaOnAlif
)

// Patterns are the heard patterns read back, the longer first.
var Patterns = []Pattern{
	{Text: write(fa, fatha, ain, sukun, lam, fatha, alif, nun), Kinds: []string{SifatMusyabbahah}},              // فَعْلَان عَطْشَان
	{Text: write(fa, damma, ain, sukun, lam, fatha, alif, nun), Kinds: []string{Masdar}},                        // فُعْلَان غُفْرَان
	{Text: write(fa, fatha, ain, fatha, lam, fatha, alif, nun), Kinds: []string{Masdar}},                        // فَعَلَان غَلَيَان
	{Text: write(fa, kasra, ain, fatha, alif, lam, fatha, taMarbuta), Kinds: []string{Masdar}},                  // فِعَالَة كِتَابَة
	{Text: write(fa, fatha, ain, fatha, alif, lam, fatha, taMarbuta), Kinds: []string{Masdar}},                  // فَعَالَة فَصَاحَة
	{Text: write(fa, damma, ain, damma, waw, lam, fatha, taMarbuta), Kinds: []string{Masdar}},                   // فُعُولَة سُهُولَة
	{Text: write(fa, fatha, ain, shadda, fatha, alif, lam, fatha, taMarbuta), Kinds: []string{IsmAlat}},         // فَعَّالَة ثَلَّاجَة
	{Text: write(mim, kasra, fa, sukun, ain, fatha, lam, fatha, taMarbuta), Kinds: []string{IsmAlat}},           // مِفْعَلَة مِكْنَسَة
	{Text: write(mim, kasra, fa, sukun, ain, fatha, alif, lam), Kinds: []string{IsmAlat, Mubalaghah}},           // مِفْعَال مِفْتَاح
	{Text: write(fa, kasra, ain, shadda, kasra, ya, lam), Kinds: []string{Mubalaghah}},                          // فِعِّيل صِدِّيق
	{Text: write(fa, fatha, ain, shadda, fatha, alif, lam), Kinds: []string{Mubalaghah}},                        // فَعَّال كَذَّاب
	{Text: write(mim, kasra, fa, sukun, ain, fatha, lam), Kinds: []string{IsmAlat}},                             // مِفْعَل مِبْرَد
	{Text: write(hamzaOnAlif, fatha, fa, sukun, ain, fatha, lam), Kinds: []string{SifatMusyabbahah, IsmTafdil}}, // أَفْعَل أَحْمَر
	{Text: write(fa, fatha, ain, kasra, ya, lam), Kinds: []string{SifatMusyabbahah, Mubalaghah}},                // فَعِيل كَرِيم
	// غَنِيّ، شَهِيّ: فَعِيل of a weak last letter, written فَعِلّ.
	{Text: write(fa, fatha, ain, kasra, ya, lam), Kinds: []string{SifatMusyabbahah, Mubalaghah},
		Shape: write(fa, fatha, ain, kasra, lam, shadda)},
	// عَدُوّ: فَعُول of a weak last letter, written فَعُلّ.
	{Text: write(fa, fatha, ain, damma, waw, lam), Kinds: []string{SifatMusyabbahah, Mubalaghah},
		Shape: write(fa, fatha, ain, damma, lam, shadda)},
	{Text: write(fa, fatha, ain, damma, waw, lam), Kinds: []string{Mubalaghah, Masdar}},      // فَعُول شَكُور
	{Text: write(fa, damma, ain, damma, waw, lam), Kinds: []string{Masdar}},                  // فُعُول جُلُوس
	{Text: write(fa, kasra, ain, fatha, alif, lam), Kinds: []string{Masdar}},                 // فِعَال قِتَال
	{Text: write(fa, damma, ain, fatha, alif, lam), Kinds: []string{SifatMusyabbahah}},       // فُعَال شُجَاع
	{Text: write(fa, fatha, ain, fatha, alif, lam), Kinds: []string{SifatMusyabbahah}},       // فَعَال جَبَان
	{Text: write(fa, fatha, ain, kasra, lam), Kinds: []string{SifatMusyabbahah, Mubalaghah}}, // فَعِل فَرِح
	{Text: write(fa, fatha, ain, fatha, lam), Kinds: []string{Masdar}},                       // فَعَل طَلَب
	{Text: write(fa, damma, ain, sukun, lam), Kinds: []string{Masdar}},                       // فُعْل شُكْر
	{Text: write(fa, kasra, ain, sukun, lam), Kinds: []string{Masdar}},                       // فِعْل عِلْم
	{Text: write(fa, fatha, ain, sukun, lam), Kinds: []string{Masdar, SifatMusyabbahah}},     // فَعْل ضَرْب، سَهْل
}

// Reading is a word read as a heard pattern: its root, the pattern and the kinds it may be.
type Reading struct {
	Root    []rune
	Pattern Pattern
}

// Recognize reads a word as each heard pattern it is written on. The word must carry its marks, as one written bare
// fits too many patterns; the marks it carries must be the pattern's, and a shadda must be where the pattern has one.
func Recognize(word string) []Reading {
	letters := splitWord(word)
	// A word ending in a fatha is a past verb (دَفَعَ), as the dictionary writes nouns without their case ending.
	if len(letters) == 0 || slices.Equal(letters[len(letters)-1].Marks, []rune{arabic.Fatha}) {
		return nil
	}
	written := withoutCaseEnding(letters)
	marked := slices.ContainsFunc(written, func(letter arabic.Letter) bool { return len(letter.Marks) > 0 })
	if len(written) < minimumRootLetters || !marked {
		return nil
	}
	readings := []Reading{}
	for _, pattern := range Patterns {
		root, ok := readRoot(written, withoutCaseEnding(splitWord(pattern.shape())))
		if ok && pattern.Shape != "" && !isWawOrYa(root[2]) {
			ok = false
		}
		if ok {
			readings = append(readings, Reading{root, pattern})
		}
	}
	return readings
}

// readRoot reads the root of a word written on a pattern: the letters that stand where the pattern has fa', 'ain and
// lam. It fails when the word does not fit the pattern.
func readRoot(written, pattern []arabic.Letter) ([]rune, bool) {
	if len(written) != len(pattern) {
		return nil, false
	}
	root := []rune{}
	for index, slot := range pattern {
		letter := written[index]
		if letter.HasMark(arabic.Shadda) != slot.HasMark(arabic.Shadda) {
			return nil, false
		}
		for _, mark := range letter.Marks {
			if !slot.HasMark(mark) {
				return nil, false
			}
		}
		isLast := index == len(pattern)-1
		if slot.Character == fa || slot.Character == ain || (slot.Character == lam && (isLast || pattern[index+1].Character != lam)) {
			character := arabic.BareHamza(letter.Character)
			if character == arabic.Alif || character == arabic.AlifMaqsura || character == taMarbuta {
				return nil, false
			}
			root = append(root, character)
			continue
		}
		if arabic.BareHamza(letter.Character) != arabic.BareHamza(slot.Character) {
			return nil, false
		}
	}
	return root, len(root) == minimumRootLetters
}

// Keys are the ways a root may be written in a table: its letters with spaces, and with a waw or ya as و/ي.
func Keys(root []rune) []string {
	keys := []string{}
	written := make([]string, len(root))
	for index, character := range root {
		written[index] = string(character)
	}
	keys = append(keys, strings.Join(written, " "))
	for index, character := range root {
		if character == arabic.Waw || character == arabic.Ya {
			unknown := slices.Clone(written)
			unknown[index] = arabic.UnknownWeakText
			keys = append(keys, strings.Join(unknown, " "))
		}
	}
	return keys
}

// Label names the kinds of a pattern for a reader: "pattern فَعِيل, possibly sifat musyabbahah or sighah
// mubalaghah". The pattern is certain; the kind is not, as nouns that are not derived share these patterns too (كَبْل
// is فَعْل but no masdar).
func (pattern Pattern) Label() string {
	return "pattern " + pattern.Text + ", possibly " + strings.Join(pattern.Kinds, " or ")
}
