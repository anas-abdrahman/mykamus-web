package sarf

import (
	"slices"

	"app/modules/linguistics/arabic"
)

// The moods of the present: the subjunctive (mansub, after لَنْ or أَنْ), the jussive (majzum, after لَمْ) and the
// prohibition (nahi, لَا with the jussive of the second person). They are made from the indicative the rules already
// wrote, person by person.

// fiveVerbPersons are the persons whose indicative ends in a nun of its own (al-af'al al-khamsa): the nun drops in
// the subjunctive and the jussive. يَكْتُبَانِ، يَكْتُبُونَ، تَكْتُبِينَ become يَكْتُبَا، يَكْتُبُوا، تَكْتُبِي.
var fiveVerbPersons = []string{"3md", "3mp", "2md", "2mp", "2fs", "3fd", "2fd"}

// femininePluralPersons end in the nun of the feminine plural, which is part of the verb: they never change.
var femininePluralPersons = []string{"3fp", "2fp"}

// dropFiveVerbNun drops the nun of a five-verb person and its vowel; a waw of the plural is then followed by an alif
// (يَكْتُبُونَ is يَكْتُبُوا، يَسْعَوْنَ is يَسْعَوْا).
func dropFiveVerbNun(present string) string {
	wordLetters := splitLetters(present)
	if len(wordLetters) == 0 || wordLetters[len(wordLetters)-1].character != arabic.Nun {
		return present
	}
	wordLetters = wordLetters[:len(wordLetters)-1]
	last := wordLetters[len(wordLetters)-1]
	isPluralWaw := last.character == arabic.Waw && (len(last.marks) == 0 || last.hasMark(arabic.Sukun))
	if isPluralWaw {
		wordLetters = append(wordLetters, letter{character: arabic.Alif})
	}
	return arabic.Normal(joinLetters(wordLetters))
}

// replaceLastVowel sets the vowel of the last letter, keeping a shadda it carries.
func replaceLastVowel(wordLetters []letter, vowel rune) []letter {
	last := &wordLetters[len(wordLetters)-1]
	marks := slices.DeleteFunc(slices.Clone(last.marks), func(mark rune) bool {
		return arabic.IsVowel(mark) || mark == arabic.Sukun
	})
	last.marks = append(marks, vowel)
	return wordLetters
}

// subjunctiveOf writes the subjunctive of one person from its indicative.
func (verb Verb) subjunctiveOf(personKey, present string) string {
	switch {
	case slices.Contains(femininePluralPersons, personKey):
		return present
	case slices.Contains(fiveVerbPersons, personKey):
		return dropFiveVerbNun(present)
	}
	wordLetters := splitLetters(present)
	last := wordLetters[len(wordLetters)-1]
	if verb.Kind == Naqis {
		// يَسْعَى and يَحْيَا keep their alif; يَدْعُو and يَرْمِي show the fatha on their last letter.
		if last.character == arabic.AlifMaqsura || last.character == arabic.Alif {
			return present
		}
		wordLetters[len(wordLetters)-1].marks = []rune{arabic.Fatha}
		return arabic.Normal(joinLetters(wordLetters))
	}
	return arabic.Normal(joinLetters(replaceLastVowel(wordLetters, arabic.Fatha)))
}

// jussiveOf writes the jussive of one person from its indicative.
func (verb Verb) jussiveOf(personKey, present string) string {
	switch {
	case slices.Contains(femininePluralPersons, personKey):
		return present
	case slices.Contains(fiveVerbPersons, personKey):
		return dropFiveVerbNun(present)
	}
	wordLetters := splitLetters(present)
	last := wordLetters[len(wordLetters)-1]
	switch {
	case verb.Kind == Naqis:
		// The weak last letter drops: يَدْعُ، يَرْمِ، يَسْعَ.
		return arabic.Normal(joinLetters(wordLetters[:len(wordLetters)-1]))
	case last.hasMark(arabic.Shadda):
		// A doubled verb is written joined with a fatha (لَمْ يَمُدَّ), like its imperative; لَمْ يَمْدُدْ is correct too.
		return arabic.Normal(joinLetters(replaceLastVowel(wordLetters, arabic.Fatha)))
	}
	wordLetters = replaceLastVowel(wordLetters, arabic.Sukun)
	// Two letters with sukun cannot meet: the long vowel of an ajwaf verb drops (يَقُولُ is يَقُلْ، يُقِيمُ is يُقِمْ).
	if verb.Kind == Ajwaf && len(wordLetters) > 2 && wordLetters[len(wordLetters)-2].isLongVowel() {
		wordLetters = slices.Delete(wordLetters, len(wordLetters)-2, len(wordLetters)-1)
	}
	return arabic.Normal(joinLetters(wordLetters))
}

// prohibitionParticle is لَا with its fatha and the space after it.
var prohibitionParticle = string([]rune{arabic.Lam, arabic.Fatha, arabic.Alif, ' '})

// respell seats every hamza of a word again, after a mood changed the vowels around it: يَجِيءُ becomes يَجِئْ.
func respell(word string) string {
	characters := []rune(word)
	for index, character := range characters {
		if arabic.IsHamza(character) {
			characters[index] = arabic.Hamza
		}
	}
	return spellWord(string(characters))
}

// addMoods writes the subjunctive, the jussive and the prohibition of a conjugated verb.
func (verb Verb) addMoods(table *Table) {
	for _, cell := range table.Present {
		subjunctive := respell(verb.subjunctiveOf(cell.Person.Key, cell.Text))
		table.Subjunctive = append(table.Subjunctive, Cell{cell.Person, subjunctive})
		jussive := respell(verb.jussiveOf(cell.Person.Key, cell.Text))
		table.Jussive = append(table.Jussive, Cell{cell.Person, jussive})
		if slices.Contains(secondPersonKeys, cell.Person.Key) {
			table.Prohibition = append(table.Prohibition, Cell{cell.Person, prohibitionParticle + jussive})
		}
	}
}

// secondPersonKeys are the persons spoken to, who take the imperative and the prohibition.
var secondPersonKeys = []string{"2ms", "2md", "2mp", "2fs", "2fd", "2fp"}
