package sarf

import (
	"errors"
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// More reasons for refusing.
var (
	// ErrNotVerb says the headword does not read as a verb the rules know.
	ErrNotVerb = Refusal{"Bukan kata kerja yang dikenali."}
	// ErrNoPresent says a bare triliteral verb came without its present, so its bab is not known.
	ErrNoPresent = Refusal{"Bab tidak diketahui: entri perlu menulis fi'il mudari' (contoh: كَتَبَ - يَكْتُبُ)."}
	// ErrPresentVowel is for a bare verb whose present is written without the vowel that names its bab (يَدْحضُ).
	ErrPresentVowel = Refusal{"Bab tidak diketahui: baris 'ain fi'il dalam mudari' tidak ditulis (contoh: يَكْتُبُ, bukan يَكْتبُ)."}
	// ErrNeedsPresent says the headword is written like a noun as well as a verb, so only its present can tell.
	// ErrIrregular is for verbs written in a way the rules do not follow, which a teacher must decide.
	ErrIrregular    = Refusal{"Kata kerja ini ejaannya tidak teratur (contoh: اِسْتَحَى, satu ya gugur): belum disokong."}
	ErrNeedsPresent = Refusal{"Entri ini juga boleh dibaca sebagai kata nama (contoh: أَعْلَى): entri perlu menulis fi'il mudari'."}
	// ErrAmbiguous says the headword reads as two verbs that are conjugated differently.
	ErrAmbiguous = Refusal{"Entri ini boleh dibaca sebagai dua wazan: entri perlu menulis fi'il mudari'."}
)

// letter is one letter of a written word, with the marks on it.
type letter struct {
	character rune
	marks     []rune
}

// splitLetters reads a word as its letters, each with its marks.
func splitLetters(word string) []letter {
	wordLetters := []letter{}
	for _, character := range arabic.Normal(word) {
		if arabic.IsMark(character) {
			if len(wordLetters) > 0 {
				last := &wordLetters[len(wordLetters)-1]
				last.marks = append(last.marks, character)
			}
			continue
		}
		wordLetters = append(wordLetters, letter{character: character})
	}
	return wordLetters
}

func (written letter) hasMark(mark rune) bool { return slices.Contains(written.marks, mark) }

// vowelMark is the short vowel on the letter, or 0.
func (written letter) vowelMark() rune {
	for _, mark := range written.marks {
		if arabic.IsVowel(mark) {
			return mark
		}
	}
	return 0
}

// matchesWritten says whether a word the rules made is the one written, as comparisonKey reads both, except that a
// vowel or sukun the dictionary left out is not held against it (أتْقَنَ for أَتْقَنَ، يقُوْلُ for يَقُولُ). Every mark
// written must be there, and a shadda must be written where the rules write one, so عَلِمَ never passes for عَلَّمَ.
// A bare verb still needs the vowels that name its bab: Parse reads them from what is written.
func matchesWritten(made, written string) bool {
	madeLetters, writtenLetters := splitLetters(comparisonKey(made)), splitLetters(comparisonKey(written))
	if len(madeLetters) != len(writtenLetters) {
		return false
	}
	for index, madeLetter := range madeLetters {
		writtenLetter := writtenLetters[index]
		if madeLetter.character != writtenLetter.character ||
			madeLetter.hasMark(arabic.Shadda) != writtenLetter.hasMark(arabic.Shadda) {
			return false
		}
		// A bare waw after a damma, or a bare ya after a kasra, is a long vowel; one the rules give a vowel is a
		// consonant: دُونَ is not دُوِنَ. Without the vowel before it, a bare one may be either (يناور).
		if index > 0 && index < len(madeLetters)-1 && writtenLetter.vowelMark() == 0 && madeLetter.vowelMark() != 0 {
			vowelBefore := writtenLetters[index-1].vowelMark()
			if (writtenLetter.character == arabic.Waw && vowelBefore == arabic.Damma) ||
				(writtenLetter.character == arabic.Ya && vowelBefore == arabic.Kasra) {
				return false
			}
		}
		for _, mark := range writtenLetter.marks {
			if !madeLetter.hasMark(mark) {
				return false
			}
		}
	}
	return true
}

// lettersOf is a word without its marks, a hamza that drops written as a bare alif.
func lettersOf(word string) string {
	letters := []rune{}
	for _, character := range arabic.Normal(strings.TrimSpace(word)) {
		if !arabic.IsMark(character) {
			letters = append(letters, character)
		}
	}
	if len(letters) > 0 && isWaslAlif(letters[0]) {
		letters[0] = arabic.Alif
	}
	return string(letters)
}

// fathaBeforeAlif puts a fatha typed after an alif back on the letter before it, where it is read: لاَمَسَ is لَامَسَ.
// Lam and alif are drawn as one shape (لا), so the fatha is often typed after both. An alif never carries a vowel.
func fathaBeforeAlif(text string) string {
	characters := []rune(text)
	for index := 2; index < len(characters); index++ {
		if characters[index] != arabic.Fatha || characters[index-1] != arabic.Alif {
			continue
		}
		before := characters[index-2]
		characters = slices.Delete(characters, index, index+1)
		if !arabic.IsMark(before) {
			characters = slices.Insert(characters, index-1, arabic.Fatha)
		}
	}
	return string(characters)
}

// comparisonKey is how a written verb is compared with one the rules wrote: the same marks in the same order; the
// hamza of a word that starts with one that drops left out (اِسْتَمَعَ, إسْتَمَعَ and استمع start alike); the last
// vowel left out too, which dictionaries often omit.
func comparisonKey(word string) string {
	characters := []rune(arabic.Normal(strings.TrimSpace(word)))
	// Only the last vowel goes: a shadda says the last letter is doubled (اِسْتَحَمَّ), so it stays.
	for len(characters) > 0 && arabic.IsMark(characters[len(characters)-1]) &&
		characters[len(characters)-1] != arabic.Shadda {
		characters = characters[:len(characters)-1]
	}
	if len(characters) > 0 && isWaslAlif(characters[0]) {
		rest := characters[1:]
		for len(rest) > 0 && arabic.IsMark(rest[0]) {
			rest = rest[1:]
		}
		characters = append([]rune{arabic.Alif}, rest...)
	}
	// A long vowel may be written with a sukun on its letter (يَقُوْلُ، يَبْكِيْ) or without (يَقُولُ، يَبْكِي).
	for index := 2; index < len(characters); index++ {
		vowelBefore, letterBefore := characters[index-2], characters[index-1]
		isLongVowel := (letterBefore == arabic.Waw && vowelBefore == arabic.Damma) ||
			(letterBefore == arabic.Ya && vowelBefore == arabic.Kasra) ||
			(letterBefore == arabic.Alif && vowelBefore == arabic.Fatha)
		if characters[index] == arabic.Sukun && isLongVowel {
			characters = append(characters[:index:index], characters[index+1:]...)
			index--
		}
	}
	// A fatha before a long alif may be left out, as it says nothing more: اِجْتازَ is اِجْتَازَ, اِسْتَبى is اِسْتَبَى.
	for index := 1; index < len(characters); index++ {
		isLongAlif := characters[index] == arabic.Alif || characters[index] == arabic.AlifMaqsura
		if isLongAlif && characters[index-1] == arabic.Fatha {
			characters = append(characters[:index-1:index-1], characters[index:]...)
			index--
		}
	}
	// Where a hamza sits is spelling, not grammar: يَبْتَدِأُ is written for يَبْتَدِئُ. The vowels still have to match.
	for index, character := range characters {
		if arabic.IsHamza(character) {
			characters[index] = arabic.Hamza
		}
	}
	return string(characters)
}

// bareHamza writes a hamza of a root as ء, whatever seat it was written on.
func bareHamza(character rune) rune {
	if arabic.IsHamza(character) {
		return arabic.Hamza
	}
	return character
}

// isWaslAlif reports whether a word starts with the alif of a hamza that drops (hamzat al-wasl), however written.
func isWaslAlif(character rune) bool {
	return character == arabic.Alif || character == arabic.HamzaUnderAlif
}

// readBareTriliteral reads a past of three letters, with its present, as one of the kinds of verb of form 1.
func readBareTriliteral(past, present []letter) Verb {
	first, middle, last := bareHamza(past[0].character), bareHamza(past[1].character), bareHamza(past[2].character)
	verb := Verb{Form: 1, Kind: Sound, Root: [3]rune{first, middle, last}, PastVowel: past[1].vowelMark()}
	presentLength := len(present)
	presentStartsWithYa := presentLength > 0 && present[0].character == arabic.Ya
	switch {
	case middle == arabic.Alif:
		// قَالَ يَقُولُ، بَاعَ يَبِيعُ، خَافَ يَخَافُ
		verb.Kind, verb.Root[1] = Ajwaf, unknownWeakLetter
		if presentStartsWithYa && presentLength == 4 {
			verb.PresentVowel = present[1].vowelMark()
			switch present[2].character {
			case arabic.Waw:
				verb.Root[1] = arabic.Waw
			case arabic.Ya:
				verb.Root[1] = arabic.Ya
			}
		}
	case last == arabic.Alif || last == arabic.AlifMaqsura || (last == arabic.Ya && verb.PastVowel == arabic.Kasra):
		// دَعَا يَدْعُو، رَمَى يَرْمِي، رَضِيَ يَرْضَى
		verb.Kind = Naqis
		verb.Root[2] = map[rune]rune{
			arabic.Alif: arabic.Waw, arabic.AlifMaqsura: arabic.Ya, arabic.Ya: unknownWeakLetter,
		}[last]
		presentVowelByLastLetter := map[rune]rune{
			arabic.Waw: arabic.Damma, arabic.Ya: arabic.Kasra, arabic.AlifMaqsura: arabic.Fatha,
		}
		switch {
		case presentStartsWithYa && presentLength == 4:
			verb.PresentVowel = presentVowelByLastLetter[present[3].character]
		case presentStartsWithYa && presentLength == 3 && first == arabic.Waw:
			// وَقَى يَقِي، وَلِيَ يَلِي: lafif mafruq, which loses its waw in the present as mithal verbs do.
			verb.DropsWaw = true
			verb.PresentVowel = presentVowelByLastLetter[present[2].character]
		case presentStartsWithYa && presentLength == 3 && middle == arabic.Hamza:
			// رَأَى يَرَى: the present loses the hamza.
			verb.DropsHamza = true
			verb.PresentVowel = presentVowelByLastLetter[present[2].character]
		}
	case first == arabic.Waw && middle != last:
		// وَعَدَ يَعِدُ، وَجِلَ يَوْجَلُ
		verb.Kind = Mithal
		switch {
		case presentStartsWithYa && presentLength == 3:
			verb.DropsWaw, verb.PresentVowel = true, present[1].vowelMark()
		case presentStartsWithYa && presentLength == 4 && present[1].character == arabic.Waw:
			verb.PresentVowel = present[2].vowelMark()
		}
	case middle == last:
		// مَدَّ يَمُدُّ: the present is read apart as ي م د د, with the vowel moved onto the first root letter.
		verb.Kind = Mudaaf
		if presentStartsWithYa && presentLength == 4 {
			verb.PresentVowel = present[1].vowelMark()
			verb.PastVowel = pastVowelOfDoubled(verb.PresentVowel)
		}
	default:
		if presentStartsWithYa && presentLength == 4 {
			verb.PresentVowel = present[2].vowelMark()
		}
	}
	return verb
}

// possibleVerbs are the verbs whose past is written with these letters.
func possibleVerbs(past []letter, present []letter) []Verb {
	// A ta marbuta ends nouns (كَرَّة، طَابَة), never a verb.
	if slices.ContainsFunc(past, func(written letter) bool { return written.character == arabic.TaMarbuta }) {
		return nil
	}
	letterCount := len(past)
	letterAt := func(index int) rune { return past[index].character }
	rootFrom := func(first, middle, last int) [3]rune {
		return [3]rune{bareHamza(letterAt(first)), bareHamza(letterAt(middle)), bareHamza(letterAt(last))}
	}
	found := []Verb{}
	addSoundVerb := func(form int, root [3]rune) {
		found = append(found, classifyDerived(Verb{Form: form, Kind: Sound, Root: root}))
	}
	switch {
	case letterCount == 3 && past[1].hasMark(arabic.Shadda):
		addSoundVerb(2, rootFrom(0, 1, 2))
	case letterCount == 3:
		found = append(found, readBareTriliteral(past, present))
	case letterCount == 4:
		if letterAt(1) == arabic.Alif {
			addSoundVerb(3, rootFrom(0, 2, 3))
		}
		if letterAt(0) == arabic.HamzaOnAlif && letterAt(1) == arabic.Alif {
			// آمَنَ: a madda that is two hamzas, form 4 of أ م ن
			addSoundVerb(4, [3]rune{arabic.Hamza, bareHamza(letterAt(2)), bareHamza(letterAt(3))})
		} else if letterAt(0) == arabic.HamzaOnAlif {
			addSoundVerb(4, rootFrom(1, 2, 3))
		}
		if letterAt(0) == arabic.Ta && past[2].hasMark(arabic.Shadda) {
			addSoundVerb(5, rootFrom(1, 2, 3))
		}
		// اِتَّصَلَ، اِطَّلَعَ، اِدَّعَى، اِذَّكَرَ: form 8 whose first root letter was taken into its ta.
		if isWaslAlif(letterAt(0)) && past[1].hasMark(arabic.Shadda) {
			switch letterAt(1) {
			case arabic.Tah, arabic.Dal, arabic.Tha, arabic.Thal, arabic.Zah:
				addSoundVerb(8, [3]rune{letterAt(1), bareHamza(letterAt(2)), bareHamza(letterAt(3))})
			case arabic.Ta:
				// The first letter may have been a waw, a ya, a ta or a hamza; each is conjugated alike, so waw stands
				// for them and the root says it is not known.
				verb := classifyDerived(Verb{Form: 8, Kind: Sound,
					Root: [3]rune{arabic.Waw, bareHamza(letterAt(2)), bareHamza(letterAt(3))}})
				verb.FirstLetterUnknown = true
				found = append(found, verb)
			}
		}
		// دَحْرَجَ: four root letters, the second with sukun. A first hamza is form 4 (أَكْرَمَ), not this.
		if past[1].hasMark(arabic.Sukun) && !arabic.IsHamza(letterAt(0)) && letterAt(1) != arabic.Alif {
			found = append(found, Verb{Form: FormQuadriliteral, Kind: Sound,
				Root: rootFrom(0, 1, 2), FourthLetter: bareHamza(letterAt(3))})
		}
	case letterCount == 5 && letterAt(0) == arabic.Ta && letterAt(2) == arabic.Alif:
		addSoundVerb(6, rootFrom(1, 3, 4))
	case letterCount == 5 && letterAt(0) == arabic.Ta && past[2].hasMark(arabic.Sukun):
		// تَدَحْرَجَ
		found = append(found, Verb{Form: FormQuadriliteralReflexive, Kind: Sound,
			Root: rootFrom(1, 2, 3), FourthLetter: bareHamza(letterAt(4))})
	case letterCount == 5 && isWaslAlif(letterAt(0)):
		// اِنْتَصَرَ reads as form 8 of ن ص ر and as form 7 of ت ص ر; both are written alike, so form 8, by far the more
		// common, comes first.
		if letterAt(2) == arabic.Ta {
			addSoundVerb(8, rootFrom(1, 3, 4))
		}
		// اِصْطَبَرَ، اِضْطَرَبَ، اِزْدَادَ: form 8 whose ta became ط or د after the first letter.
		if ta, joined := formEightTa(bareHamza(letterAt(1))); !joined && ta != arabic.Ta && letterAt(2) == ta {
			addSoundVerb(8, rootFrom(1, 3, 4))
		}
		if letterAt(1) == arabic.Nun {
			addSoundVerb(7, rootFrom(2, 3, 4))
		}
		// اِحْمَرَّ: form 9, its last root letter doubled. اِنْ… is form 7 (اِنْضَمَّ) and اِصْطَ… form 8 (اِصْطَفَّ), as
		// form 9 has no root in use that starts so.
		formEight, _ := formEightTa(bareHamza(letterAt(1)))
		if letterAt(1) != arabic.Nun && letterAt(2) != arabic.Ta && letterAt(2) != formEight &&
			past[1].hasMark(arabic.Sukun) && letterAt(3) == letterAt(4) {
			found = append(found, Verb{Form: 9, Kind: Mudaaf, Root: rootFrom(1, 2, 3)})
		}
	case letterCount == 6 && isWaslAlif(letterAt(0)) && letterAt(1) == arabic.Sin && letterAt(2) == arabic.Ta:
		addSoundVerb(10, rootFrom(3, 4, 5))
	case letterCount == 6 && isWaslAlif(letterAt(0)) && past[1].hasMark(arabic.Sukun) && letterAt(3) == arabic.Alif &&
		letterAt(4) == letterAt(5):
		// اِدْهَامَّ، اِمْلَاسَّ: form IX with a long alif (اِفْعَالَّ).
		found = append(found, Verb{Form: FormNineLengthened, Kind: Mudaaf, Root: rootFrom(1, 2, 4)})
	case letterCount == 6 && isWaslAlif(letterAt(0)) && past[1].hasMark(arabic.Sukun) && !past[3].hasMark(arabic.Sukun) &&
		letterAt(4) == letterAt(5):
		// اِقْشَعَرَّ، اِطْمَأَنَّ: four root letters, the last doubled (اِفْعَلَلَّ). اِسْتَ… is form 10 (اِسْتَمَرَّ).
		found = append(found, Verb{Form: FormQuadriliteralDoubled, Kind: Mudaaf,
			Root: rootFrom(1, 2, 3), FourthLetter: bareHamza(letterAt(4))})
	}
	return found
}

// sameConjugation reports whether two tables write every form alike.
func sameConjugation(first, second Table) bool {
	allForms := func(table Table) []string {
		forms := []string{table.Active, table.Passive, table.Noun}
		for _, cell := range slices.Concat(table.Past, table.Present, table.Imperative) {
			forms = append(forms, cell.Text)
		}
		return forms
	}
	return slices.Equal(allForms(first), allForms(second))
}

// Parse reads a dictionary headword such as "كَتَبَ - يَكْتُبُ" or "اِسْتَخْرَجَ". It accepts a verb only when the
// rules write its past (and its present, when given) exactly as the headword does, so a headword with missing or
// different vowels is refused rather than guessed.
func Parse(headword string) (Verb, error) {
	parts := strings.Split(headword, " - ")
	// A bare verb may be followed by its masdar, which no rule makes (فَرِحَ - يَفْرَحُ - فَرَحًا): it is kept as written.
	masdar := ""
	if len(parts) == 3 {
		if masdar = HeadwordMasdar(headword); masdar == "" {
			return Verb{}, ErrNotVerb
		}
		parts = parts[:2]
	}
	if len(parts) > 2 {
		return Verb{}, ErrNotVerb
	}
	pastText := fathaBeforeAlif(strings.TrimSpace(parts[0]))
	presentText := ""
	if len(parts) == 2 {
		presentText = fathaBeforeAlif(strings.TrimSpace(parts[1]))
	}
	if pastText == "" || strings.ContainsAny(pastText, " ()،,") || strings.ContainsAny(presentText, " ()،,") {
		return Verb{}, ErrNotVerb
	}
	// A word with tanwin is a noun (أَيّاً، حَقًّا), and حَتَّى is a particle though written like form 2 (سَمَّى).
	if strings.ContainsAny(pastText, string([]rune{arabic.Fathatan, arabic.Dammatan, arabic.Kasratan})) ||
		comparisonKey(pastText) == comparisonKey(string([]rune{arabic.Hah, arabic.Fatha, arabic.Ta, arabic.Shadda,
			arabic.Fatha, arabic.AlifMaqsura})) {
		return Verb{}, ErrNotVerb
	}

	// اِسْتَحَى is form 10 of ح ي ي with one ya dropped; read by the rules it would be form 8 of س ح ي, which is wrong.
	if lettersOf(pastText) == lettersOf(string([]rune{arabic.Alif, arabic.Sin, arabic.Ta, arabic.Hah, arabic.AlifMaqsura})) {
		return Verb{}, ErrIrregular
	}

	// آ is read as its two letters: a hamza with a fatha, then an alif.
	// A last letter with a shadda is read as the two letters it stands for (مَدَّ is م د د).
	// A last alif after a ya is the alif maqsura written tall (أَحْيَا، يَحْيَا), and is read as one.
	readLetters := func(text string) []letter {
		letters := splitFinalShadda(splitLetters(strings.ReplaceAll(text, string(arabic.AlifMadda), "أَا")))
		if last := len(letters) - 1; last >= 1 && letters[last].character == arabic.Alif &&
			letters[last-1].character == arabic.Ya {
			letters[last].character = arabic.AlifMaqsura
		}
		return letters
	}
	past := readLetters(pastText)
	found := possibleVerbs(past, readLetters(presentText))
	if len(found) == 0 {
		return Verb{}, ErrNotVerb
	}
	// Without its present, a derived past must end in a fatha to be read as a verb: أَكْبَر، عَالَم، طَابَع and
	// اِسْتَبْرَق are written like one, but are nouns. Measured on the dictionary, about half of such headwords were.
	lastLetter := past[len(past)-1]
	endsLikeAVerb := lastLetter.hasMark(arabic.Fatha) || lastLetter.character == arabic.Alif ||
		lastLetter.character == arabic.AlifMaqsura
	if presentText == "" && found[0].Form != 1 && !endsLikeAVerb {
		return Verb{}, ErrNotVerb
	}

	var refusal error = ErrVowel
	var chosen *Verb
	var chosenTable Table
	for _, verb := range found {
		if verb.Form == 1 && presentText == "" {
			refusal = ErrNoPresent
			continue
		}
		// A present without the vowel of its bab: the past, if written well, lets an admin choose it.
		if verb.Form == 1 && verb.PresentVowel == 0 {
			if _, err := ReadPast(pastText); err == nil {
				refusal = ErrPresentVowel
			}
			continue
		}
		if looksLikeElative(verb, presentText) {
			refusal = ErrNeedsPresent
			continue
		}
		table, err := Conjugate(verb)
		if err != nil {
			refusal = err
			continue
		}
		if !matchesWritten(table.Past[0].Text, pastText) {
			continue
		}
		if presentText != "" && !matchesWritten(table.Present[0].Text, presentText) {
			continue
		}
		if chosen == nil {
			chosen, chosenTable = &verb, table
		} else if !sameConjugation(chosenTable, table) {
			return Verb{}, ErrAmbiguous
		}
	}
	if chosen != nil && masdar != "" && chosen.Form == 1 {
		chosen.Masdar = masdar
	}
	if chosen == nil {
		return Verb{}, refusal
	}
	return *chosen, nil
}

// WritingKey is how two written pasts or presents are compared: equal keys are the same word, whatever optional marks
// were written (see comparisonKey).
func WritingKey(word string) string { return comparisonKey(word) }

// BabUnknown says whether a headword is a bare triliteral verb whose bab is not known, because its present is not
// written (أَبَرَ) or is written without the vowel that names the bab (دَحَضَ - يَدْحضُ). It gives the past, from which an
// admin chooses the present.
func BabUnknown(headword string) (pastText string, ok bool) {
	_, err := Parse(headword)
	switch {
	case errors.Is(err, ErrNoPresent):
		pastText = strings.TrimSpace(headword)
	case errors.Is(err, ErrPresentVowel):
		pastText = strings.TrimSpace(strings.Split(headword, " - ")[0])
	default:
		return "", false
	}
	if _, err := ReadPast(pastText); err != nil {
		return "", false
	}
	return pastText, true
}

// ReadPast reads the past of a bare triliteral verb written alone (كَتَبَ، قَالَ، دَعَا، مَدَّ), as a dictionary does
// when it leaves out the present. The verb has no bab yet: WithPresentVowel completes it.
func ReadPast(pastText string) (Verb, error) {
	pastText = fathaBeforeAlif(strings.TrimSpace(pastText))
	if pastText == "" || strings.ContainsAny(pastText, " ()،,-") {
		return Verb{}, ErrNotVerb
	}
	past := splitFinalShadda(splitLetters(strings.ReplaceAll(pastText, string(arabic.AlifMadda), "أَا")))
	if len(past) != 3 || past[1].hasMark(arabic.Shadda) {
		return Verb{}, ErrNotVerb
	}
	lastLetter := past[2]
	endsLikeAVerb := lastLetter.hasMark(arabic.Fatha) || lastLetter.character == arabic.Alif ||
		lastLetter.character == arabic.AlifMaqsura
	if !endsLikeAVerb || slices.ContainsFunc(past, func(written letter) bool { return written.character == arabic.TaMarbuta }) {
		return Verb{}, ErrNotVerb
	}
	return readBareTriliteral(past, nil), nil
}

// WithPresentVowel gives a verb read by ReadPast the vowel of its present and conjugates it. It refuses the vowel when
// the rules cannot write the verb so, or when the past they write is not pastText.
func WithPresentVowel(verb Verb, presentVowel rune, pastText string) (Verb, Table, error) {
	verb.PresentVowel = presentVowel
	switch verb.Kind {
	case Ajwaf:
		verb.Root[1] = map[rune]rune{arabic.Damma: arabic.Waw, arabic.Kasra: arabic.Ya}[presentVowel]
	case Mudaaf:
		verb.PastVowel = pastVowelOfDoubled(presentVowel)
	case Mithal:
		// The waw drops in a present with kasra (وَعَدَ يَعِدُ) and in فَعَلَ يَفْعَلُ (وَضَعَ يَضَعُ); it stays in
		// فَعِلَ يَفْعَلُ (وَجِلَ يَوْجَلُ) and with a damma (وَجُهَ يَوْجُهُ).
		verb.DropsWaw = presentVowel == arabic.Kasra || (presentVowel == arabic.Fatha && verb.PastVowel == arabic.Fatha)
	}
	table, err := Conjugate(verb)
	if err != nil {
		return Verb{}, Table{}, err
	}
	if comparisonKey(table.Past[0].Text) != comparisonKey(pastText) {
		return Verb{}, Table{}, ErrVowel
	}
	return verb, table, nil
}
