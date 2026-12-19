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
var fiveVerbPersons = []PersonKey{ThirdMasculineDual, ThirdMasculinePlural, SecondMasculineDual, SecondMasculinePlural, SecondFeminineSingular, ThirdFeminineDual, SecondFeminineDual}

// femininePluralPersons end in the nun of the feminine plural, which is part of the verb: they never change.
var femininePluralPersons = []PersonKey{ThirdFemininePlural, SecondFemininePlural}

// dropFiveVerbNun drops the nun of a five-verb person and its vowel; a waw of the plural is then followed by an alif
// (يَكْتُبُونَ is يَكْتُبُوا، يَسْعَوْنَ is يَسْعَوْا).
func dropFiveVerbNun(present string) string {
	wordLetters := arabic.Split(present)
	if len(wordLetters) == 0 || wordLetters[len(wordLetters)-1].Character != arabic.Nun {
		return present
	}
	wordLetters = wordLetters[:len(wordLetters)-1]
	last := wordLetters[len(wordLetters)-1]
	isPluralWaw := last.Character == arabic.Waw && (len(last.Marks) == 0 || last.HasMark(arabic.Sukun))
	if isPluralWaw {
		wordLetters = append(wordLetters, arabic.Letter{Character: arabic.Alif})
	}
	return arabic.Normal(arabic.Join(wordLetters))
}

// replaceLastVowel sets the vowel of the last letter, keeping a shadda it carries.
func replaceLastVowel(wordLetters []arabic.Letter, vowel rune) []arabic.Letter {
	last := &wordLetters[len(wordLetters)-1]
	marks := slices.DeleteFunc(slices.Clone(last.Marks), func(mark rune) bool {
		return arabic.IsVowel(mark) || mark == arabic.Sukun
	})
	last.Marks = append(marks, vowel)
	return wordLetters
}

// subjunctiveOf writes the subjunctive of one person from its indicative.
func (verb Verb) subjunctiveOf(personKey PersonKey, present string) string {
	switch {
	case slices.Contains(femininePluralPersons, personKey):
		return present
	case slices.Contains(fiveVerbPersons, personKey):
		return dropFiveVerbNun(present)
	}
	wordLetters := arabic.Split(present)
	last := wordLetters[len(wordLetters)-1]
	if verb.Kind == Naqis {
		// يَسْعَى and يَحْيَا keep their alif; يَدْعُو and يَرْمِي show the fatha on their last letter.
		if last.Character == arabic.AlifMaqsura || last.Character == arabic.Alif {
			return present
		}
		wordLetters[len(wordLetters)-1].Marks = []rune{arabic.Fatha}
		return arabic.Normal(arabic.Join(wordLetters))
	}
	return arabic.Normal(arabic.Join(replaceLastVowel(wordLetters, arabic.Fatha)))
}

// jussiveOf writes the jussive of one person from its indicative.
func (verb Verb) jussiveOf(personKey PersonKey, present string) string {
	switch {
	case slices.Contains(femininePluralPersons, personKey):
		return present
	case slices.Contains(fiveVerbPersons, personKey):
		return dropFiveVerbNun(present)
	}
	wordLetters := arabic.Split(present)
	last := wordLetters[len(wordLetters)-1]
	switch {
	case verb.Kind == Naqis:
		// The weak last letter drops: يَدْعُ، يَرْمِ، يَسْعَ.
		return arabic.Normal(arabic.Join(wordLetters[:len(wordLetters)-1]))
	case last.HasMark(arabic.Shadda):
		// A doubled verb is written joined with a fatha (لَمْ يَمُدَّ), like its imperative; لَمْ يَمْدُدْ is correct too.
		return arabic.Normal(arabic.Join(replaceLastVowel(wordLetters, arabic.Fatha)))
	}
	wordLetters = replaceLastVowel(wordLetters, arabic.Sukun)
	// Two letters with sukun cannot meet: the long vowel of an ajwaf verb drops (يَقُولُ is يَقُلْ، يُقِيمُ is يُقِمْ).
	if verb.Kind == Ajwaf && len(wordLetters) > 2 && wordLetters[len(wordLetters)-2].IsLongVowel() {
		wordLetters = slices.Delete(wordLetters, len(wordLetters)-2, len(wordLetters)-1)
	}
	return arabic.Normal(arabic.Join(wordLetters))
}

// prohibitionParticle is لَا with its fatha and the space after it.
var prohibitionParticle = string([]rune{arabic.Lam, arabic.Fatha, arabic.Alif, ' '})

// respell seats every hamza of a word again, after a mood changed the vowels around it: يَجِيءُ becomes يَجِئْ.
func respell(word string) string {
	characters := []rune(word)
	for index, character := range characters {
		characters[index] = arabic.BareHamza(character)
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
