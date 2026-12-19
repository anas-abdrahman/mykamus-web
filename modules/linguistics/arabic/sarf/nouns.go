package sarf

import "app/modules/linguistics/arabic"

// Nouns made from a verb by rule (qiyasi): its pattern (wazan), the noun of place and time, the noun of once and of
// manner, and the noun of preference. Nouns that are learnt by hearing (sama'i), such as the noun of instrument, are
// not made: a rule would write words nobody says.

// patternRoot are the letters sarf weighs words with: ف ع ل, and a second ل for four-letter roots.
var patternRoot = [3]rune{arabic.Fa, arabic.Ain, arabic.Lam}

// Pattern is the verb weighed with ف ع ل: "فَعَلَ - يَفْعُلُ" for كَتَبَ, "اِسْتَفْعَلَ - يَسْتَفْعِلُ" for اِسْتَخْرَجَ. A weak
// verb is weighed by what it was (قَالَ is فَعَلَ - يَفْعُلُ).
func (verb Verb) Pattern() string {
	weighed := Verb{Form: verb.Form, Kind: Sound, Root: patternRoot, PastVowel: verb.PastVowel, PresentVowel: verb.PresentVowel}
	if verb.isQuadriliteral() {
		weighed.FourthLetter = arabic.Lam
	}
	if verb.Form == FormNine || verb.Form == FormQuadriliteralDoubled || verb.Form == FormNineLengthened {
		weighed.Kind = Mudaaf
	}
	if verb.Form == FormOne {
		weighed.PastVowel, weighed.PresentVowel = verb.babVowels()
	}
	table, err := conjugateTable(weighed)
	if err != nil {
		return ""
	}
	return table.Past[0].Text + arabic.FormSeparator + table.Present[0].Text
}

// babVowels are the vowels of the middle root letter in the past and the present of a bare triliteral verb, which
// name its bab. An ajwaf verb's past vowel is read from its present: يَقُولُ and يَبِيعُ go with فَعَلَ, يَخَافُ with فَعِلَ.
func (verb Verb) babVowels() (past, present rune) {
	if verb.Kind != Ajwaf {
		return verb.PastVowel, verb.PresentVowel
	}
	if verb.PresentVowel == arabic.Fatha {
		return arabic.Kasra, arabic.Fatha
	}
	return arabic.Fatha, verb.PresentVowel
}

// placeNoun is the noun of place and time (ism al-makan wa al-zaman): مَفْعِل when the present takes a kasra or the verb
// is mithal (مَجْلِس، مَوْعِد), مَفْعَل otherwise (مَكْتَب، مَقَام، مَرْمًى، مَمَدّ). For the derived forms it is the passive
// participle (مُسْتَشْفًى، مُجْتَمَع).
func (verb Verb) placeNoun(table Table) string {
	if verb.Form != FormOne {
		if verb.Form == FormNine || verb.Form == FormQuadriliteralReflexive || verb.Form == FormQuadriliteralDoubled ||
			verb.Form == FormNineLengthened {
			return ""
		}
		return table.Passive
	}
	vowel := arabic.Fatha
	if (verb.PresentVowel == arabic.Kasra || verb.Kind == Mithal) && verb.Kind != Naqis && verb.Kind != Mudaaf {
		vowel = arabic.Kasra
	}
	return verb.onMafal(vowel)
}

// mimiMasdar is the masdar that starts with a mim (al-masdar al-mimi). Of a bare verb it is مَفْعَل (مَذْهَب، مَرْجِع،
// مَقَال، مَرْمًى), or مَفْعِل for a mithal verb (مَوْعِد); unlike the noun of place it does not follow the present. Of a
// derived verb it is written as the passive participle (مُنْطَلَق، مُسْتَخْرَج).
func (verb Verb) mimiMasdar(table Table) string {
	if verb.Form != FormOne {
		return table.Passive
	}
	vowel := arabic.Fatha
	if verb.Kind == Mithal {
		vowel = arabic.Kasra
	}
	return verb.onMafal(vowel)
}

// onMafal writes a bare verb on مَفْعَل or مَفْعِل, by the vowel of its middle root letter.
func (verb Verb) onMafal(vowel rune) string {
	first, middle, last := verb.firstLetter(), verb.middleLetter(), verb.lastLetter()
	switch verb.Kind {
	case Ajwaf:
		long := map[rune]rune{arabic.Fatha: arabic.Alif, arabic.Kasra: arabic.Ya}[vowel]
		return spellWord(arabic.Compose(arabic.Mim, arabic.Fatha, first, vowel, long, last))
	case Naqis:
		return spellWord(arabic.Compose(arabic.Mim, arabic.Fatha, first, arabic.Sukun, middle, arabic.Fathatan, arabic.AlifMaqsura))
	case Mudaaf:
		return spellWord(arabic.Compose(arabic.Mim, arabic.Fatha, first, arabic.Fatha, last, arabic.Shadda))
	}
	return spellWord(arabic.Compose(arabic.Mim, arabic.Fatha, first, arabic.Sukun, middle, vowel, last))
}

// instanceNoun is the noun of once (ism al-marrah): فَعْلَة for the bare triliteral (ضَرْبَة، جَلْسَة، دَعْوَة، مَدَّة), and
// the verbal noun with a ta marbuta for the derived forms (إِكْرَامَة، اِنْطِلَاقَة) when it does not end in one already.
func (verb Verb) instanceNoun(table Table) string {
	if verb.Form != FormOne {
		noun := []rune(table.Noun)
		if len(noun) == 0 || noun[len(noun)-1] == arabic.TaMarbuta || verb.Kind != Sound {
			return ""
		}
		return arabic.Normal(arabic.Compose(table.Noun, arabic.Fatha, arabic.TaMarbuta))
	}
	first, middle, last := verb.firstLetter(), verb.middleLetter(), verb.lastLetter()
	switch {
	case verb.Kind == Mudaaf:
		return spellWord(arabic.Compose(first, arabic.Fatha, last, arabic.Shadda, arabic.Fatha, arabic.TaMarbuta))
	case middle == arabic.UnknownWeak || last == arabic.UnknownWeak || verb.DropsHamza:
		return ""
	}
	return spellWord(arabic.Compose(first, arabic.Fatha, middle, arabic.Sukun, last, arabic.Fatha, arabic.TaMarbuta))
}

// mannerNoun is the noun of manner (ism al-hay'ah) of a bare triliteral verb: فِعْلَة (جِلْسَة، مِدَّة). It is made for
// sound, hamzated and doubled verbs only: the weak ones change in ways that are heard, not ruled.
func (verb Verb) mannerNoun() string {
	if verb.Form != FormOne {
		return ""
	}
	first, middle, last := verb.firstLetter(), verb.middleLetter(), verb.lastLetter()
	switch verb.Kind {
	case Sound:
		return spellWord(arabic.Compose(first, arabic.Kasra, middle, arabic.Sukun, last, arabic.Fatha, arabic.TaMarbuta))
	case Mudaaf:
		return spellWord(arabic.Compose(first, arabic.Kasra, last, arabic.Shadda, arabic.Fatha, arabic.TaMarbuta))
	}
	return ""
}

// elative is the noun of preference (ism al-tafdil) of a bare triliteral verb and its feminine: أَكْبَر كُبْرَى، أَطْوَل
// طُولَى، أَطْيَب طُوبَى، أَعْلَى، أَشَدّ. It is only said of a verb whose meaning can be more or less, which the rules cannot
// tell; the page says so.
func (verb Verb) elative() (masculine, feminine string) {
	if verb.Form != FormOne || verb.DropsHamza {
		return "", ""
	}
	first, middle, last := verb.firstLetter(), verb.middleLetter(), verb.lastLetter()
	switch verb.Kind {
	case Sound, Mithal:
		return spellWord(arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Sukun, middle, arabic.Fatha, last)),
			spellWord(arabic.Compose(first, arabic.Damma, middle, arabic.Sukun, last, arabic.Fatha, arabic.AlifMaqsura))
	case Ajwaf:
		if middle == arabic.UnknownWeak {
			return "", ""
		}
		return spellWord(arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Sukun, middle, arabic.Fatha, last)),
			spellWord(arabic.Compose(first, arabic.Damma, middle, arabic.Sukun, last, arabic.Fatha, arabic.AlifMaqsura))
	case Naqis:
		return spellWord(arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Sukun, middle, arabic.Fatha, arabic.AlifMaqsura)), ""
	case Mudaaf:
		return spellWord(joinDoubledLetters(arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Sukun, middle, arabic.Fatha,
			last), last)), ""
	}
	return "", ""
}

// addNouns writes the pattern and the nouns made by rule into the table.
func (verb Verb) addNouns(table *Table) {
	table.Pattern = verb.Pattern()
	table.Place = verb.placeNoun(*table)
	table.MimiMasdar = verb.mimiMasdar(*table)
	table.Instance = verb.instanceNoun(*table)
	table.Manner = verb.mannerNoun()
	table.Elative, table.ElativeFeminine = verb.elative()
}
