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
	// ErrIrregular is for verbs written in a way the rules do not follow, which a teacher must decide.
	ErrIrregular = Refusal{"Kata kerja ini ejaannya tidak teratur (contoh: اِسْتَحَى, satu ya gugur): belum disokong."}
	// ErrNeedsPresent says the headword is written like a noun as well as a verb, so only its present can tell.
	ErrNeedsPresent = Refusal{"Entri ini juga boleh dibaca sebagai kata nama (contoh: أَعْلَى): entri perlu menulis fi'il mudari'."}
	// ErrAmbiguous says the headword reads as two verbs that are conjugated differently.
	ErrAmbiguous = Refusal{"Entri ini boleh dibaca sebagai dua wazan: entri perlu menulis fi'il mudari'."}
)

// readBareTriliteral reads a past of three letters, with its present, as one of the kinds of verb of form 1.
func readBareTriliteral(past, present []arabic.Letter) Verb {
	first, middle, last := arabic.BareHamza(past[0].Character), arabic.BareHamza(past[1].Character), arabic.BareHamza(past[2].Character)
	verb := Verb{Form: FormOne, Kind: Sound, Root: [3]rune{first, middle, last}, PastVowel: past[1].VowelMark()}
	presentLength := len(present)
	presentStartsWithYa := presentLength > 0 && present[0].Character == arabic.Ya
	switch {
	case middle == arabic.Alif:
		// قَالَ يَقُولُ، بَاعَ يَبِيعُ، خَافَ يَخَافُ
		verb.Kind, verb.Root[1] = Ajwaf, arabic.UnknownWeak
		if presentStartsWithYa && presentLength == 4 {
			verb.PresentVowel = present[1].VowelMark()
			switch present[2].Character {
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
			arabic.Alif: arabic.Waw, arabic.AlifMaqsura: arabic.Ya, arabic.Ya: arabic.UnknownWeak,
		}[last]
		presentVowelByLastLetter := map[rune]rune{
			arabic.Waw: arabic.Damma, arabic.Ya: arabic.Kasra, arabic.AlifMaqsura: arabic.Fatha,
		}
		switch {
		case presentStartsWithYa && presentLength == 4:
			verb.PresentVowel = presentVowelByLastLetter[present[3].Character]
		case presentStartsWithYa && presentLength == 3 && first == arabic.Waw:
			// وَقَى يَقِي، وَلِيَ يَلِي: lafif mafruq, which loses its waw in the present as mithal verbs do.
			verb.DropsWaw = true
			verb.PresentVowel = presentVowelByLastLetter[present[2].Character]
		case presentStartsWithYa && presentLength == 3 && middle == arabic.Hamza:
			// رَأَى يَرَى: the present loses the hamza.
			verb.DropsHamza = true
			verb.PresentVowel = presentVowelByLastLetter[present[2].Character]
		}
	case first == arabic.Waw && middle != last:
		// وَعَدَ يَعِدُ، وَجِلَ يَوْجَلُ
		verb.Kind = Mithal
		switch {
		case presentStartsWithYa && presentLength == 3:
			verb.DropsWaw, verb.PresentVowel = true, present[1].VowelMark()
		case presentStartsWithYa && presentLength == 4 && present[1].Character == arabic.Waw:
			verb.PresentVowel = present[2].VowelMark()
		}
	case middle == last:
		// مَدَّ يَمُدُّ: the present is read apart as ي م د د, with the vowel moved onto the first root letter.
		verb.Kind = Mudaaf
		if presentStartsWithYa && presentLength == 4 {
			verb.PresentVowel = present[1].VowelMark()
			verb.PastVowel = pastVowelOfDoubled(verb.PresentVowel)
		}
	default:
		if presentStartsWithYa && presentLength == 4 {
			verb.PresentVowel = present[2].VowelMark()
		}
	}
	return verb
}

// possibleVerbs are the verbs whose past is written with these letters.
func possibleVerbs(past []arabic.Letter, present []arabic.Letter) []Verb {
	// A ta marbuta ends nouns (كَرَّة، طَابَة), never a verb.
	if slices.ContainsFunc(past, func(written arabic.Letter) bool { return written.Character == arabic.TaMarbuta }) {
		return nil
	}
	letterCount := len(past)
	letterAt := func(index int) rune { return past[index].Character }
	rootFrom := func(first, middle, last int) [3]rune {
		return [3]rune{arabic.BareHamza(letterAt(first)), arabic.BareHamza(letterAt(middle)), arabic.BareHamza(letterAt(last))}
	}
	found := []Verb{}
	addSoundVerb := func(form int, root [3]rune) {
		found = append(found, classifyDerived(Verb{Form: form, Kind: Sound, Root: root}))
	}
	switch {
	case letterCount == 3 && past[1].HasMark(arabic.Shadda):
		addSoundVerb(FormTwo, rootFrom(0, 1, 2))
	case letterCount == 3:
		found = append(found, readBareTriliteral(past, present))
	case letterCount == 4:
		if letterAt(1) == arabic.Alif {
			addSoundVerb(FormThree, rootFrom(0, 2, 3))
		}
		if letterAt(0) == arabic.HamzaOnAlif && letterAt(1) == arabic.Alif {
			// آمَنَ: a madda that is two hamzas, form 4 of أ م ن
			addSoundVerb(FormFour, [3]rune{arabic.Hamza, arabic.BareHamza(letterAt(2)), arabic.BareHamza(letterAt(3))})
		} else if letterAt(0) == arabic.HamzaOnAlif {
			addSoundVerb(FormFour, rootFrom(1, 2, 3))
		}
		if letterAt(0) == arabic.Ta && past[2].HasMark(arabic.Shadda) {
			addSoundVerb(FormFive, rootFrom(1, 2, 3))
		}
		// اِتَّصَلَ، اِطَّلَعَ، اِدَّعَى، اِذَّكَرَ: form 8 whose first root letter was taken into its ta.
		if isWaslAlif(letterAt(0)) && past[1].HasMark(arabic.Shadda) {
			switch letterAt(1) {
			case arabic.Tah, arabic.Dal, arabic.Tha, arabic.Thal, arabic.Zah:
				addSoundVerb(FormEight, [3]rune{letterAt(1), arabic.BareHamza(letterAt(2)), arabic.BareHamza(letterAt(3))})
			case arabic.Ta:
				// The first letter may have been a waw, a ya, a ta or a hamza; each is conjugated alike, so waw stands
				// for them and the root says it is not known.
				verb := classifyDerived(Verb{Form: FormEight, Kind: Sound,
					Root: [3]rune{arabic.Waw, arabic.BareHamza(letterAt(2)), arabic.BareHamza(letterAt(3))}})
				verb.FirstLetterUnknown = true
				found = append(found, verb)
			}
		}
		// دَحْرَجَ: four root letters, the second with sukun. A first hamza is form 4 (أَكْرَمَ), not this.
		if past[1].HasMark(arabic.Sukun) && !arabic.IsHamza(letterAt(0)) && letterAt(1) != arabic.Alif {
			found = append(found, Verb{Form: FormQuadriliteral, Kind: Sound,
				Root: rootFrom(0, 1, 2), FourthLetter: arabic.BareHamza(letterAt(3))})
		}
	case letterCount == 5 && letterAt(0) == arabic.Ta && letterAt(2) == arabic.Alif:
		addSoundVerb(FormSix, rootFrom(1, 3, 4))
	case letterCount == 5 && letterAt(0) == arabic.Ta && past[2].HasMark(arabic.Sukun):
		// تَدَحْرَجَ
		found = append(found, Verb{Form: FormQuadriliteralReflexive, Kind: Sound,
			Root: rootFrom(1, 2, 3), FourthLetter: arabic.BareHamza(letterAt(4))})
	case letterCount == 5 && isWaslAlif(letterAt(0)):
		// اِنْتَصَرَ reads as form 8 of ن ص ر and as form 7 of ت ص ر; both are written alike, so form 8, by far the more
		// common, comes first.
		if letterAt(2) == arabic.Ta {
			addSoundVerb(FormEight, rootFrom(1, 3, 4))
		}
		// اِصْطَبَرَ، اِضْطَرَبَ، اِزْدَادَ: form 8 whose ta became ط or د after the first letter.
		if ta, joined := formEightTa(arabic.BareHamza(letterAt(1))); !joined && ta != arabic.Ta && letterAt(2) == ta {
			addSoundVerb(FormEight, rootFrom(1, 3, 4))
		}
		if letterAt(1) == arabic.Nun {
			addSoundVerb(FormSeven, rootFrom(2, 3, 4))
		}
		// اِحْمَرَّ: form 9, its last root letter doubled. اِنْ… is form 7 (اِنْضَمَّ) and اِصْطَ… form 8 (اِصْطَفَّ), as
		// form 9 has no root in use that starts so.
		formEight, _ := formEightTa(arabic.BareHamza(letterAt(1)))
		if letterAt(1) != arabic.Nun && letterAt(2) != arabic.Ta && letterAt(2) != formEight &&
			past[1].HasMark(arabic.Sukun) && letterAt(3) == letterAt(4) {
			found = append(found, Verb{Form: FormNine, Kind: Mudaaf, Root: rootFrom(1, 2, 3)})
		}
	case letterCount == 6 && isWaslAlif(letterAt(0)) && letterAt(1) == arabic.Sin && letterAt(2) == arabic.Ta:
		addSoundVerb(FormTen, rootFrom(3, 4, 5))
	case letterCount == 6 && isWaslAlif(letterAt(0)) && past[1].HasMark(arabic.Sukun) && letterAt(3) == arabic.Alif &&
		letterAt(4) == letterAt(5):
		// اِدْهَامَّ، اِمْلَاسَّ: form IX with a long alif (اِفْعَالَّ).
		found = append(found, Verb{Form: FormNineLengthened, Kind: Mudaaf, Root: rootFrom(1, 2, 4)})
	case letterCount == 6 && isWaslAlif(letterAt(0)) && past[1].HasMark(arabic.Sukun) && !past[3].HasMark(arabic.Sukun) &&
		letterAt(4) == letterAt(5):
		// اِقْشَعَرَّ، اِطْمَأَنَّ: four root letters, the last doubled (اِفْعَلَلَّ). اِسْتَ… is form 10 (اِسْتَمَرَّ).
		found = append(found, Verb{Form: FormQuadriliteralDoubled, Kind: Mudaaf,
			Root: rootFrom(1, 2, 3), FourthLetter: arabic.BareHamza(letterAt(4))})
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
	parts := strings.Split(headword, arabic.FormSeparator)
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
	if pastText == "" || arabic.IsPhrase(pastText) || arabic.IsPhrase(presentText) {
		return Verb{}, ErrNotVerb
	}
	// A word with tanwin is a noun (أَيّاً، حَقًّا), and حَتَّى is a particle though written like form 2 (سَمَّى).
	if hasTanwin(pastText) ||
		comparisonKey(pastText) == comparisonKey(string([]rune{arabic.Hah, arabic.Fatha, arabic.Ta, arabic.Shadda,
			arabic.Fatha, arabic.AlifMaqsura})) {
		return Verb{}, ErrNotVerb
	}

	// اِسْتَحَى is form 10 of ح ي ي with one ya dropped; read by the rules it would be form 8 of س ح ي, which is wrong.
	if lettersOf(pastText) == lettersOf(string([]rune{arabic.Alif, arabic.Sin, arabic.Ta, arabic.Hah, arabic.AlifMaqsura})) {
		return Verb{}, ErrIrregular
	}

	past := readLetters(pastText)
	found := possibleVerbs(past, readLetters(presentText))
	if len(found) == 0 {
		return Verb{}, ErrNotVerb
	}
	// Without its present, a derived past must end in a fatha to be read as a verb: أَكْبَر، عَالَم، طَابَع and
	// اِسْتَبْرَق are written like one, but are nouns. Measured on the dictionary, about half of such headwords were.
	if presentText == "" && found[0].Form != FormOne && !endsLikeAVerb(past[len(past)-1]) {
		return Verb{}, ErrNotVerb
	}

	var refusal error = ErrVowel
	var chosen *Verb
	var chosenTable Table
	for _, verb := range found {
		if verb.Form == FormOne && presentText == "" {
			refusal = ErrNoPresent
			continue
		}
		// A present without the vowel of its bab: the past, if written well, lets an admin choose it.
		if verb.Form == FormOne && verb.PresentVowel == 0 {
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
	if chosen != nil && masdar != "" && chosen.Form == FormOne {
		chosen.Masdar = masdar
	}
	if chosen == nil {
		return Verb{}, refusal
	}
	return *chosen, nil
}

// BabUnknown says whether a headword is a bare triliteral verb whose bab is not known, because its present is not
// written (أَبَرَ) or is written without the vowel that names the bab (دَحَضَ - يَدْحضُ). It gives the past, from which an
// admin chooses the present.
func BabUnknown(headword string) (pastText string, ok bool) {
	_, err := Parse(headword)
	switch {
	case errors.Is(err, ErrNoPresent):
		pastText = strings.TrimSpace(headword)
	case errors.Is(err, ErrPresentVowel):
		pastText = strings.TrimSpace(strings.Split(headword, arabic.FormSeparator)[0])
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
	if pastText == "" || arabic.IsPhraseOrFormList(pastText) {
		return Verb{}, ErrNotVerb
	}
	past := readLetters(pastText)
	if len(past) != 3 || past[1].HasMark(arabic.Shadda) {
		return Verb{}, ErrNotVerb
	}
	if !endsLikeAVerb(past[2]) || slices.ContainsFunc(past, func(written arabic.Letter) bool { return written.Character == arabic.TaMarbuta }) {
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
