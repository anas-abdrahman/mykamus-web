package sarf

import "app/modules/linguistics/arabic"

// spellWord writes a word the rules made as it is written: each hamza on its seat, two hamzas in a row as one, and a
// waw with sukun after a kasra as ya. Words without a hamza or waw come out as they went in.
func spellWord(word string) string {
	if word == "" {
		return ""
	}
	wordLetters := mergeTwoHamzas(splitLetters(word))
	for index := range wordLetters {
		if wordLetters[index].character == arabic.Hamza {
			wordLetters[index].character = hamzaSeat(wordLetters, index)
		}
	}
	wordLetters = writeMadda(wordLetters)
	wordLetters = writeWeakLetterWithSukun(wordLetters)
	wordLetters = writeAlifAfterYa(wordLetters)
	return arabic.Normal(joinLetters(wordLetters))
}

// writeAlifAfterYa: an alif maqsura at the end after a ya is written as a tall alif, so the two ya shapes do not meet
// (يَحْيَا، أَحْيَا، مُحْيًا، like دُنْيَا).
func writeAlifAfterYa(wordLetters []letter) []letter {
	last := len(wordLetters) - 1
	if last >= 1 && wordLetters[last].character == arabic.AlifMaqsura && wordLetters[last-1].character == arabic.Ya {
		wordLetters[last].character = arabic.Alif
	}
	return wordLetters
}

// joinLetters writes letters back as a word.
func joinLetters(wordLetters []letter) string {
	characters := []rune{}
	for _, written := range wordLetters {
		characters = append(characters, written.character)
		characters = append(characters, written.marks...)
	}
	return string(characters)
}

// ownMark is the vowel or sukun a letter carries, or 0.
func (written letter) ownMark() rune {
	if vowel := written.vowelMark(); vowel != 0 {
		return vowel
	}
	if written.hasMark(arabic.Sukun) {
		return arabic.Sukun
	}
	return 0
}

// isLongVowel says the letter lengthens the vowel before it: an alif, or a waw or ya with no mark of its own.
func (written letter) isLongVowel() bool {
	return len(written.marks) == 0 &&
		(written.character == arabic.Alif || written.character == arabic.Waw || written.character == arabic.Ya)
}

// mergeTwoHamzas: a hamza with a vowel then one with sukun become one long vowel: أَأْ is آ, أُؤْ is أُو, إِئْ is إِي.
func mergeTwoHamzas(wordLetters []letter) []letter {
	merged := []letter{}
	for index := 0; index < len(wordLetters); index++ {
		current := wordLetters[index]
		nextIsHamzaWithSukun := index+1 < len(wordLetters) && wordLetters[index+1].character == arabic.Hamza &&
			wordLetters[index+1].hasMark(arabic.Sukun)
		if current.character == arabic.Hamza && nextIsHamzaWithSukun {
			switch current.vowelMark() {
			case arabic.Fatha:
				merged = append(merged, letter{character: arabic.AlifMadda})
				index++
				continue
			case arabic.Damma:
				merged = append(merged, current, letter{character: arabic.Waw})
				index++
				continue
			case arabic.Kasra:
				merged = append(merged, current, letter{character: arabic.Ya})
				index++
				continue
			}
		}
		merged = append(merged, current)
	}
	return merged
}

// hamzaSeat chooses where the hamza at index sits, by the rules of writing it (qawa'id al-imla').
func hamzaSeat(wordLetters []letter, index int) rune {
	ownVowel := wordLetters[index].ownMark()
	if index == 0 {
		if ownVowel == arabic.Kasra {
			return arabic.HamzaUnderAlif
		}
		return arabic.HamzaOnAlif
	}
	previousLetter := wordLetters[index-1]
	previousVowel := previousLetter.vowelMark() // 0 after a sukun or a long vowel
	// A hamza with the tanwin of kasra was in the middle of the word before its last weak letter dropped (مُرْتَئِي is
	// مُرْتَئٍ), so it sits on a ya; after a long alif it stays on the line (رَاءٍ، جَاءٍ).
	if wordLetters[index].hasMark(arabic.Kasratan) && !previousLetter.isLongVowel() {
		return arabic.HamzaOnYa
	}
	if index == len(wordLetters)-1 {
		// At the end of a word the vowel before decides.
		switch previousVowel {
		case arabic.Fatha:
			return arabic.HamzaOnAlif
		case arabic.Damma:
			return arabic.HamzaOnWaw
		case arabic.Kasra:
			return arabic.HamzaOnYa
		}
		return arabic.Hamza
	}
	switch {
	case previousLetter.character == arabic.Ya && (previousLetter.isLongVowel() || previousLetter.hasMark(arabic.Sukun)):
		return arabic.HamzaOnYa
	case previousLetter.isLongVowel():
		// After a long vowel: on the line unless its own vowel is kasra or damma (سَائِل، تَسَاؤُل، تَسَاءَلَ).
		switch ownVowel {
		case arabic.Kasra:
			return arabic.HamzaOnYa
		case arabic.Damma:
			if previousLetter.character == arabic.Alif {
				return arabic.HamzaOnWaw
			}
		}
		return arabic.Hamza
	}
	// In the middle the stronger of its own vowel and the one before decides: kasra, then damma, then fatha.
	for _, vowel := range []rune{arabic.Kasra, arabic.Damma, arabic.Fatha} {
		if ownVowel == vowel || previousVowel == vowel {
			switch vowel {
			case arabic.Kasra:
				return arabic.HamzaOnYa
			case arabic.Damma:
				return arabic.HamzaOnWaw
			}
			return arabic.HamzaOnAlif
		}
	}
	return arabic.HamzaOnAlif
}

// writeMadda: a hamza on an alif with a fatha, then an alif, is written آ: قَرَأَا is قَرَآ.
func writeMadda(wordLetters []letter) []letter {
	written := []letter{}
	for index := 0; index < len(wordLetters); index++ {
		current := wordLetters[index]
		isHamzaWithFathaOnly := current.character == arabic.HamzaOnAlif && current.vowelMark() == arabic.Fatha &&
			len(current.marks) == 1
		nextIsBareAlif := index+1 < len(wordLetters) && wordLetters[index+1].character == arabic.Alif &&
			len(wordLetters[index+1].marks) == 0
		if isHamzaWithFathaOnly && nextIsBareAlif {
			written = append(written, letter{character: arabic.AlifMadda})
			index++
			continue
		}
		written = append(written, current)
	}
	return written
}

// writeWeakLetterWithSukun: a waw or ya with sukun becomes the long vowel of the vowel before it. After a kasra it is a
// ya (اِوْجَلْ is اِيجَلْ، إِوْجَاد is إِيجَاد); after a damma it is a waw (يُوْجِدُ is يُوجِدُ، يُيْقِظُ is يُوقِظُ).
func writeWeakLetterWithSukun(wordLetters []letter) []letter {
	for index := 1; index < len(wordLetters); index++ {
		current := wordLetters[index]
		isWeakWithSukun := (current.character == arabic.Waw || current.character == arabic.Ya) &&
			len(current.marks) == 1 && current.hasMark(arabic.Sukun)
		if !isWeakWithSukun {
			continue
		}
		switch wordLetters[index-1].vowelMark() {
		case arabic.Kasra:
			wordLetters[index] = letter{character: arabic.Ya}
		case arabic.Damma:
			wordLetters[index] = letter{character: arabic.Waw}
		}
	}
	return wordLetters
}
