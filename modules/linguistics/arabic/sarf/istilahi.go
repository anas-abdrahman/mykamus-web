package sarf

import (
	"strings"

	"app/modules/linguistics/arabic"
)

// Tasrif istilahi is the line a student learns by heart: the words made from one verb, one after the other
// (نَصَرَ يَنْصُرُ نَصْرًا فَهُوَ نَاصِرٌ وَذَاكَ مَنْصُورٌ اُنْصُرْ لَا تَنْصُرْ مَنْصَرٌ).

// Part is one word of the line. Lead is what is said before it (فَهُوَ، وَذَاكَ), if anything.
type Part struct {
	Name string `json:"name"`
	Lead string `json:"lead,omitempty"`
	Text string `json:"text"`
}

// Istilahi writes the line of a table: only the words the table has, so a masdar that is not known (sama'i) is left
// out. A table that only has the passive has no line.
func (table Table) Istilahi() []Part {
	if len(table.Past) == 0 || len(table.Present) == 0 {
		return nil
	}
	parts := []Part{{Name: "madi", Text: table.Past[0].Text}, {Name: "mudari'", Text: table.Present[0].Text}}
	add := func(name, lead, text string) {
		if text != "" {
			parts = append(parts, Part{Name: name, Lead: lead, Text: text})
		}
	}
	add("masdar", "", accusative(table.Noun))
	// The masdar mimi follows the masdar with و (نَصْرًا وَمَنْصَرًا), or stands alone when the masdar is not known.
	if mimi := accusative(table.MimiMasdar); mimi != "" && table.Noun != "" && mimi != accusative(table.Noun) {
		add("masdar mimi", "", string([]rune{arabic.Waw, arabic.Fatha})+mimi)
	} else if mimi != "" && table.Noun == "" {
		add("masdar mimi", "", mimi)
	}
	add("ism fa'il", string([]rune{arabic.Fa, arabic.Fatha, arabic.Heh, arabic.Damma, arabic.Waw, arabic.Fatha}), nominative(table.Active))
	add("ism maf'ul", string([]rune{arabic.Waw, arabic.Fatha, arabic.Thal, arabic.Fatha, arabic.Alif, arabic.Kaf, arabic.Fatha}), nominative(table.Passive))
	add("amr", "", cellOf(table.Imperative, SecondMasculineSingular))
	add("nahi", "", cellOf(table.Prohibition, SecondMasculineSingular))
	add("ism makan / zaman", "", nominative(table.Place))
	return parts
}

// hasTanwin says whether a word already carries a tanwin.
func hasTanwin(word string) bool {
	return strings.ContainsAny(word, string([]rune{arabic.Fathatan, arabic.Dammatan, arabic.Kasratan}))
}

// nominative gives a noun the dammatan it is said with in the line (نَاصِرٌ). One with a tanwin already (دَاعٍ، مُعْطًى)
// or ending in an alif keeps itself.
func nominative(word string) string {
	if word == "" || hasTanwin(word) {
		return word
	}
	letters := []rune(word)
	if last := letters[len(letters)-1]; last == arabic.Alif || last == arabic.AlifMaqsura || arabic.IsVowel(last) {
		return word
	}
	return arabic.Normal(word + string(arabic.Dammatan))
}

// accusative gives a masdar the fathatan it is said with (نَصْرًا، تَعْلِيمًا، تَرْجَمَةً، اِدِّعَاءً).
func accusative(word string) string {
	if word == "" || hasTanwin(word) {
		return word
	}
	letters := []rune(word)
	last := letters[len(letters)-1]
	switch {
	case last == arabic.Alif || last == arabic.AlifMaqsura:
		return word
	case last == arabic.TaMarbuta || (last == arabic.Hamza && len(letters) > 1 && letters[len(letters)-2] == arabic.Alif):
		return arabic.Normal(word + string(arabic.Fathatan))
	}
	return arabic.Normal(word + string([]rune{arabic.Fathatan, arabic.Alif}))
}

// HeadwordMasdar reads the masdar an entry writes after its past and present (فَرِحَ - يَفْرَحُ - فَرَحًا), which is how the
// dictionary gives a masdar that no rule makes. It returns it as written, without its tanwin and alif, or "".
func HeadwordMasdar(headword string) string {
	parts := strings.Split(headword, arabic.FormSeparator)
	if len(parts) != 3 {
		return ""
	}
	word := strings.TrimSpace(parts[2])
	if word == "" || arabic.IsPhrase(word) || !strings.ContainsRune(word, arabic.Fathatan) {
		return ""
	}
	word = strings.ReplaceAll(word, string(arabic.Fathatan), "")
	return arabic.Normal(strings.TrimSuffix(word, string(arabic.Alif)))
}
