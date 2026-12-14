package sarf

import (
	"slices"

	"app/modules/linguistics/arabic"
)

// The passive (majhul): the past فُعِلَ and the present يُفْعَلُ, and their kin in the derived forms. Only a verb that
// takes an object has one; the rules cannot tell which do, so the page says so. Form 7 is never passive.

// formsWithoutPassive are the forms that take no object, so have no passive.
var formsWithoutPassive = []int{7, 9, FormQuadriliteralReflexive, FormQuadriliteralDoubled, FormNineLengthened}

// passivePastStem is the passive past without the last root letter: كُتِ in كُتِبَ. Every letter with a vowel before
// the middle root letter takes a damma (an alif after it becomes a waw: قُوتِلَ); the middle letter takes a kasra.
func (verb Verb) passivePastStem() string {
	first, middle := verb.firstLetter(), verb.middleLetter()
	switch verb.Form {
	case 1:
		return compose(first, arabic.Damma, middle, arabic.Kasra)
	case 2:
		return compose(first, arabic.Damma, middle, arabic.Shadda, arabic.Kasra)
	case 3:
		return compose(first, arabic.Damma, arabic.Waw, middle, arabic.Kasra)
	case 4:
		return compose(arabic.Hamza, arabic.Damma, first, arabic.Sukun, middle, arabic.Kasra)
	case 5:
		return compose(arabic.Ta, arabic.Damma, first, arabic.Damma, middle, arabic.Shadda, arabic.Kasra)
	case 6:
		return compose(arabic.Ta, arabic.Damma, first, arabic.Damma, arabic.Waw, middle, arabic.Kasra)
	case 8:
		return compose(arabic.Alif, arabic.Damma, first, arabic.Sukun, arabic.Ta, arabic.Damma, middle, arabic.Kasra)
	case 10:
		return compose(arabic.Alif, arabic.Damma, arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Damma, first, arabic.Sukun,
			middle, arabic.Kasra)
	case FormQuadriliteral:
		return compose(first, arabic.Damma, middle, arabic.Sukun, verb.thirdLetter(), arabic.Kasra)
	}
	return ""
}

// passivePrefix is the letter that marks the person in the passive present, always with a damma: يُ، تُ، أُ، نُ.
func passivePrefix(personKey string) string {
	return compose(presentEndings[personKey].prefixLetter, arabic.Damma)
}

// conjugatePassive writes the passive past and present, or nothing for a form that has no passive.
func (verb Verb) conjugatePassive() (past, present []Cell) {
	if slices.Contains(formsWithoutPassive, verb.Form) {
		return nil, nil
	}
	switch verb.Kind {
	case Ajwaf:
		return verb.ajwafPassive()
	case Naqis:
		return verb.naqisPassive()
	}
	apart := verb
	apart.Kind = Sound
	past, present = apart.soundPassive()
	if verb.Kind == Mudaaf {
		for _, cells := range [][]Cell{past, present} {
			for index := range cells {
				cells[index].Text = joinDoubledLetters(cells[index].Text, verb.lastLetter())
			}
		}
	}
	return past, present
}

// soundPassive: كُتِبَ يُكْتَبُ، أُخْرِجَ يُخْرَجُ، وُعِدَ يُوعَدُ.
func (verb Verb) soundPassive() (past, present []Cell) {
	last := verb.lastLetter()
	pastStem := verb.passivePastStem()
	presentStem := verb.presentStem(arabic.Fatha)
	for _, person := range Persons {
		past = append(past, Cell{person, attachEnding(pastStem, last, pastEndings[person.Key])})
		presentEnding := presentEndings[person.Key]
		present = append(present, Cell{person,
			attachEnding(compose(passivePrefix(person.Key), presentStem), last, presentEnding.personEnding)})
	}
	return past, present
}

// ajwafPassiveStems are the passive stems of an ajwaf verb up to its first root letter and that letter's vowel, before
// an ending with sukun; before other endings a ya (past) or an alif (present) follows: قِيلَ، قِلْتُ؛ يُقَالُ، يُقَلْنَ.
func (verb Verb) ajwafPassiveStems() (pastShort, presentShort string) {
	first := verb.firstLetter()
	switch verb.Form {
	case 1:
		return compose(first, arabic.Kasra), compose(first, arabic.Fatha)
	case 4:
		return compose(arabic.Hamza, arabic.Damma, first, arabic.Kasra), compose(first, arabic.Fatha)
	case 8:
		return compose(arabic.Alif, arabic.Damma, first, arabic.Sukun, arabic.Ta, arabic.Kasra),
			compose(first, arabic.Sukun, arabic.Ta, arabic.Fatha)
	case 10:
		return compose(arabic.Alif, arabic.Damma, arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Damma, first, arabic.Kasra),
			compose(arabic.Sin, arabic.Sukun, arabic.Ta, arabic.Fatha, first, arabic.Fatha)
	}
	return "", ""
}

// ajwafPassive: قِيلَ يُقَالُ، أُقِيمَ يُقَامُ، اُخْتِيرَ يُخْتَارُ، اُسْتُقِيمَ يُسْتَقَامُ.
func (verb Verb) ajwafPassive() (past, present []Cell) {
	last := verb.lastLetter()
	pastShort, presentShort := verb.ajwafPassiveStems()
	for _, person := range Persons {
		pastEnding := pastEndings[person.Key]
		pastStem := compose(pastShort, arabic.Ya)
		if pastEnding.vowel == arabic.Sukun {
			pastStem = pastShort
		}
		past = append(past, Cell{person, attachEnding(pastStem, last, pastEnding)})

		presentEnding := presentEndings[person.Key]
		presentStem := compose(passivePrefix(person.Key), presentShort, arabic.Alif)
		if presentEnding.vowel == arabic.Sukun {
			presentStem = compose(passivePrefix(person.Key), presentShort)
		}
		present = append(present, Cell{person, attachEnding(presentStem, last, presentEnding.personEnding)})
	}
	return past, present
}

// naqisPassive: the past ends like رَضِيَ and the present like يَسْعَى: دُعِيَ يُدْعَى، أُعْطِيَ يُعْطَى، وُقِيَ يُوقَى.
func (verb Verb) naqisPassive() (past, present []Cell) {
	pastStem := withoutLastVowel(verb.passivePastStem())
	presentStem := withoutLastVowel(verb.presentStem(arabic.Fatha))
	if verb.DropsHamza {
		presentStem = string(verb.firstLetter()) // يُرَى
	}
	past = cellsWithEndings(func(int) string { return pastStem }, naqisPastEndings[unknownWeakLetter])
	present = cellsWithEndings(func(personIndex int) string {
		return compose(passivePrefix(Persons[personIndex].Key), presentStem)
	}, naqisPresentEndings[arabic.Fatha])
	return past, present
}
