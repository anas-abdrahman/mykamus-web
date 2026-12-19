package nahwu

import (
	"strings"

	"app/models"
	"app/modules/linguistics/arabic"
)

// This file holds the closed lists of nahwu: words a learner meets in every sentence, whose i'rab never changes. They
// are tables a teacher reads, so the words are typed out in Arabic, each written as it may appear in a sentence.

// particle is a harf: the forms it is written in, and the mark it is built on.
type particle struct {
	Role    Role
	Written []string
	BuiltOn Sign
}

// separateJar are the prepositions written as words of their own. مِنْ and عَنْ take a vowel before the article
// (مِنَ الْبَيْتِ، عَنِ الدَّرْسِ), still built on sukun.
var separateJar = []particle{
	{models.RoleHarfJar, []string{"مِنْ", "مِنَ", "مِنِ"}, models.SignSukun},
	{models.RoleHarfJar, []string{"إِلَى"}, models.SignSukun},
	{models.RoleHarfJar, []string{"عَنْ", "عَنِ"}, models.SignSukun},
	{models.RoleHarfJar, []string{"عَلَى"}, models.SignSukun},
	{models.RoleHarfJar, []string{"فِي"}, models.SignSukun},
}

// attachedJar are the prepositions of one letter written onto the noun after them (بِالْقَلَمِ، لِلطَّالِبِ،
// كَالْبَحْرِ), with the vowel each carries and the mark it is built on.
var attachedJar = []struct {
	Letter  rune
	Vowel   rune
	BuiltOn Sign
}{
	{arabic.Ba, arabic.Kasra, models.SignKasra},
	{arabic.Lam, arabic.Kasra, models.SignKasra},
	{arabic.Kaf, arabic.Fatha, models.SignFatha},
}

// mabniNoun is an isim whose ending never changes: a demonstrative, a separate pronoun, or an adverb built on damma.
type mabniNoun struct {
	Kind    string
	Written []string
	BuiltOn Sign
}

var mabniNouns = []mabniNoun{
	{demonstrativeNoun, []string{"هَذَا", "هٰذَا"}, models.SignSukun},
	{demonstrativeNoun, []string{"هَذِهِ", "هٰذِهِ"}, models.SignKasra},
	{demonstrativeNoun, []string{"ذَلِكَ", "ذٰلِكَ"}, models.SignFatha},
	{demonstrativeNoun, []string{"تِلْكَ"}, models.SignFatha},
	{demonstrativeNoun, []string{"هَؤُلَاءِ", "هٰؤُلَاءِ"}, models.SignKasra},
	{demonstrativeNoun, []string{"أُولَئِكَ", "أُولٰئِكَ"}, models.SignFatha},
	{separatePronoun, []string{"هُوَ"}, models.SignFatha},
	{separatePronoun, []string{"هِيَ"}, models.SignFatha},
	{separatePronoun, []string{"هُمْ"}, models.SignSukun},
	{separatePronoun, []string{"هُنَّ"}, models.SignFatha},
	{separatePronoun, []string{"أَنَا"}, models.SignSukun},
	{separatePronoun, []string{"نَحْنُ"}, models.SignDamma},
	{separatePronoun, []string{"أَنْتَ"}, models.SignFatha},
	{separatePronoun, []string{"أَنْتِ"}, models.SignKasra},
	{separatePronoun, []string{"أَنْتُمْ"}, models.SignSukun},
	{indeclinableAdverb, []string{"حَيْثُ"}, models.SignDamma},
}

// key is a word as the lists compare it: its letters and marks in the order arabic.Normal gives, without the tatweel
// or the dagger alif some texts write (هٰذَا is هَذَا).
func key(word string) string {
	return strings.Map(func(character rune) rune {
		if character == arabic.DaggerAlif || character == arabic.Tatweel {
			return -1
		}
		return character
	}, arabic.Normal(word))
}

// keyed indexes the written forms of a list by their key.
func keyed[Item any](items []Item, written func(Item) []string) map[string]Item {
	index := map[string]Item{}
	for _, item := range items {
		for _, form := range written(item) {
			index[key(form)] = item
		}
	}
	return index
}

var (
	separateJarByKey = keyed(separateJar, func(item particle) []string { return item.Written })
	mabniNounByKey   = keyed(mabniNouns, func(item mabniNoun) []string { return item.Written })
)
