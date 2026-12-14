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
}

// write makes a pattern from its letters and marks.
func write(characters ...rune) string { return arabic.Normal(string(characters)) }

const (
	fa, ain, lam                = arabic.Fa, arabic.Ain, arabic.Lam
	fatha, damma, kasra, sukun  = arabic.Fatha, arabic.Damma, arabic.Kasra, arabic.Sukun
	shadda, alif, ya, waw, mim  = arabic.Shadda, arabic.Alif, arabic.Ya, arabic.Waw, arabic.Mim
	taMarbuta, nun, hamzaOnAlif = arabic.TaMarbuta, arabic.Nun, arabic.HamzaOnAlif
)

// Patterns are the heard patterns read back, the longer first.
var Patterns = []Pattern{
	{write(fa, fatha, ain, sukun, lam, fatha, alif, nun), []string{SifatMusyabbahah}},              // فَعْلَان عَطْشَان
	{write(fa, damma, ain, sukun, lam, fatha, alif, nun), []string{Masdar}},                        // فُعْلَان غُفْرَان
	{write(fa, fatha, ain, fatha, lam, fatha, alif, nun), []string{Masdar}},                        // فَعَلَان غَلَيَان
	{write(fa, kasra, ain, fatha, alif, lam, fatha, taMarbuta), []string{Masdar}},                  // فِعَالَة كِتَابَة
	{write(fa, fatha, ain, fatha, alif, lam, fatha, taMarbuta), []string{Masdar}},                  // فَعَالَة فَصَاحَة
	{write(fa, damma, ain, damma, waw, lam, fatha, taMarbuta), []string{Masdar}},                   // فُعُولَة سُهُولَة
	{write(fa, fatha, ain, shadda, fatha, alif, lam, fatha, taMarbuta), []string{IsmAlat}},         // فَعَّالَة ثَلَّاجَة
	{write(mim, kasra, fa, sukun, ain, fatha, lam, fatha, taMarbuta), []string{IsmAlat}},           // مِفْعَلَة مِكْنَسَة
	{write(mim, kasra, fa, sukun, ain, fatha, alif, lam), []string{IsmAlat, Mubalaghah}},           // مِفْعَال مِفْتَاح
	{write(fa, kasra, ain, shadda, kasra, ya, lam), []string{Mubalaghah}},                          // فِعِّيل صِدِّيق
	{write(fa, fatha, ain, shadda, fatha, alif, lam), []string{Mubalaghah}},                        // فَعَّال كَذَّاب
	{write(mim, kasra, fa, sukun, ain, fatha, lam), []string{IsmAlat}},                             // مِفْعَل مِبْرَد
	{write(hamzaOnAlif, fatha, fa, sukun, ain, fatha, lam), []string{SifatMusyabbahah, IsmTafdil}}, // أَفْعَل أَحْمَر
	{write(fa, fatha, ain, kasra, ya, lam), []string{SifatMusyabbahah, Mubalaghah}},                // فَعِيل كَرِيم
	{write(fa, fatha, ain, damma, waw, lam), []string{Mubalaghah, Masdar}},                         // فَعُول شَكُور
	{write(fa, damma, ain, damma, waw, lam), []string{Masdar}},                                     // فُعُول جُلُوس
	{write(fa, kasra, ain, fatha, alif, lam), []string{Masdar}},                                    // فِعَال قِتَال
	{write(fa, damma, ain, fatha, alif, lam), []string{SifatMusyabbahah}},                          // فُعَال شُجَاع
	{write(fa, fatha, ain, fatha, alif, lam), []string{SifatMusyabbahah}},                          // فَعَال جَبَان
	{write(fa, fatha, ain, kasra, lam), []string{SifatMusyabbahah, Mubalaghah}},                    // فَعِل فَرِح
	{write(fa, fatha, ain, fatha, lam), []string{Masdar}},                                          // فَعَل طَلَب
	{write(fa, damma, ain, sukun, lam), []string{Masdar}},                                          // فُعْل شُكْر
	{write(fa, kasra, ain, sukun, lam), []string{Masdar}},                                          // فِعْل عِلْم
	{write(fa, fatha, ain, sukun, lam), []string{Masdar, SifatMusyabbahah}},                        // فَعْل ضَرْب، سَهْل
}

// Reading is a word read as a heard pattern: its root, the pattern and the kinds it may be.
type Reading struct {
	Root    []rune
	Pattern Pattern
}

// Recognize reads a word as each heard pattern it is written on. The word must carry its marks, as one written bare
// fits too many patterns; the marks it carries must be the pattern's, and a shadda must be where the pattern has one.
func Recognize(word string) []Reading {
	letters := split(word)
	// A word ending in a fatha is a past verb (دَفَعَ), as the dictionary writes nouns without their case ending.
	if len(letters) == 0 || slices.Equal(letters[len(letters)-1].marks, []rune{arabic.Fatha}) {
		return nil
	}
	written := withoutCaseEnding(letters)
	marked := slices.ContainsFunc(written, func(one letter) bool { return len(one.marks) > 0 })
	if len(written) < 3 || !marked {
		return nil
	}
	readings := []Reading{}
	for _, pattern := range Patterns {
		if root, ok := fit(written, withoutCaseEnding(split(pattern.Text))); ok {
			readings = append(readings, Reading{root, pattern})
		}
	}
	return readings
}

// fit reads the root of a word written on a pattern.
func fit(written, pattern []letter) ([]rune, bool) {
	if len(written) != len(pattern) {
		return nil, false
	}
	root := []rune{}
	for index, slot := range pattern {
		one := written[index]
		if one.has(arabic.Shadda) != slot.has(arabic.Shadda) {
			return nil, false
		}
		for _, mark := range one.marks {
			if !slot.has(mark) {
				return nil, false
			}
		}
		isLast := index == len(pattern)-1
		if slot.character == fa || slot.character == ain || (slot.character == lam && (isLast || pattern[index+1].character != lam)) {
			character := bare(one.character)
			if character == arabic.Alif || character == arabic.AlifMaqsura || character == taMarbuta {
				return nil, false
			}
			root = append(root, character)
			continue
		}
		if bare(one.character) != bare(slot.character) {
			return nil, false
		}
	}
	return root, len(root) == 3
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
			unknown[index] = "و/ي"
			keys = append(keys, strings.Join(unknown, " "))
		}
	}
	return keys
}

// Label names the kinds of a pattern for a reader: "wazan فَعِيل, boleh jadi sifat musyabbahah atau sighah
// mubalaghah". The pattern is certain; the kind is not, as nouns that are not derived share these patterns too (كَبْل
// is فَعْل but no masdar).
func (pattern Pattern) Label() string {
	return "wazan " + pattern.Text + ", boleh jadi " + strings.Join(pattern.Kinds, " atau ")
}
