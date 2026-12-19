package sarf

import "app/modules/linguistics/arabic"

// spellWord writes a word the rules made as it is written: each hamza on its seat, two hamzas in a row as one, and a
// waw with sukun after a kasra as ya. Words without a hamza or waw come out as they went in.
func spellWord(word string) string {
	if word == "" {
		return ""
	}
	wordLetters := mergeTwoHamzas(arabic.Split(word))
	for index := range wordLetters {
		if wordLetters[index].Character == arabic.Hamza {
			wordLetters[index].Character = hamzaSeat(wordLetters, index)
		}
	}
	wordLetters = writeMadda(wordLetters)
	wordLetters = writeWeakLetterWithSukun(wordLetters)
	wordLetters = writeAlifAfterYa(wordLetters)
	return arabic.Normal(arabic.Join(wordLetters))
}

// writeAlifAfterYa: an alif maqsura at the end after a ya is written as a tall alif, so the two ya shapes do not meet
// (يَحْيَا، أَحْيَا، مُحْيًا، like دُنْيَا).
func writeAlifAfterYa(wordLetters []arabic.Letter) []arabic.Letter {
	last := len(wordLetters) - 1
	if last >= 1 && wordLetters[last].Character == arabic.AlifMaqsura && wordLetters[last-1].Character == arabic.Ya {
		wordLetters[last].Character = arabic.Alif
	}
	return wordLetters
}

// mergeTwoHamzas: a hamza with a vowel then one with sukun become one long vowel: أَأْ is آ, أُؤْ is أُو, إِئْ is إِي.
func mergeTwoHamzas(wordLetters []arabic.Letter) []arabic.Letter {
	merged := []arabic.Letter{}
	for index := 0; index < len(wordLetters); index++ {
		current := wordLetters[index]
		nextIsHamzaWithSukun := index+1 < len(wordLetters) && wordLetters[index+1].Character == arabic.Hamza &&
			wordLetters[index+1].HasMark(arabic.Sukun)
		if current.Character == arabic.Hamza && nextIsHamzaWithSukun {
			switch current.VowelMark() {
			case arabic.Fatha:
				merged = append(merged, arabic.Letter{Character: arabic.AlifMadda})
				index++
				continue
			case arabic.Damma:
				merged = append(merged, current, arabic.Letter{Character: arabic.Waw})
				index++
				continue
			case arabic.Kasra:
				merged = append(merged, current, arabic.Letter{Character: arabic.Ya})
				index++
				continue
			}
		}
		merged = append(merged, current)
	}
	return merged
}

// hamzaSeat chooses where the hamza at index sits, by the rules of writing it (qawa'id al-imla').
func hamzaSeat(wordLetters []arabic.Letter, index int) rune {
	ownVowel := wordLetters[index].OwnMark()
	if index == 0 {
		if ownVowel == arabic.Kasra {
			return arabic.HamzaUnderAlif
		}
		return arabic.HamzaOnAlif
	}
	previousLetter := wordLetters[index-1]
	previousVowel := previousLetter.VowelMark() // 0 after a sukun or a long vowel
	// A hamza with the tanwin of kasra was in the middle of the word before its last weak letter dropped (مُرْتَئِي is
	// مُرْتَئٍ), so it sits on a ya; after a long alif it stays on the line (رَاءٍ، جَاءٍ).
	if wordLetters[index].HasMark(arabic.Kasratan) && !previousLetter.IsLongVowel() {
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
	case previousLetter.Character == arabic.Ya && (previousLetter.IsLongVowel() || previousLetter.HasMark(arabic.Sukun)):
		return arabic.HamzaOnYa
	case previousLetter.IsLongVowel():
		// After a long vowel: on the line unless its own vowel is kasra or damma (سَائِل، تَسَاؤُل، تَسَاءَلَ).
		switch ownVowel {
		case arabic.Kasra:
			return arabic.HamzaOnYa
		case arabic.Damma:
			if previousLetter.Character == arabic.Alif {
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
func writeMadda(wordLetters []arabic.Letter) []arabic.Letter {
	written := []arabic.Letter{}
	for index := 0; index < len(wordLetters); index++ {
		current := wordLetters[index]
		isHamzaWithFathaOnly := current.Character == arabic.HamzaOnAlif && current.VowelMark() == arabic.Fatha &&
			len(current.Marks) == 1
		nextIsBareAlif := index+1 < len(wordLetters) && wordLetters[index+1].Character == arabic.Alif &&
			len(wordLetters[index+1].Marks) == 0
		if isHamzaWithFathaOnly && nextIsBareAlif {
			written = append(written, arabic.Letter{Character: arabic.AlifMadda})
			index++
			continue
		}
		written = append(written, current)
	}
	return written
}

// writeWeakLetterWithSukun: a waw or ya with sukun becomes the long vowel of the vowel before it. After a kasra it is a
// ya (اِوْجَلْ is اِيجَلْ، إِوْجَاد is إِيجَاد); after a damma it is a waw (يُوْجِدُ is يُوجِدُ، يُيْقِظُ is يُوقِظُ).
func writeWeakLetterWithSukun(wordLetters []arabic.Letter) []arabic.Letter {
	for index := 1; index < len(wordLetters); index++ {
		current := wordLetters[index]
		isWeakWithSukun := (current.Character == arabic.Waw || current.Character == arabic.Ya) &&
			len(current.Marks) == 1 && current.HasMark(arabic.Sukun)
		if !isWeakWithSukun {
			continue
		}
		switch wordLetters[index-1].VowelMark() {
		case arabic.Kasra:
			wordLetters[index] = arabic.Letter{Character: arabic.Ya}
		case arabic.Damma:
			wordLetters[index] = arabic.Letter{Character: arabic.Waw}
		}
	}
	return wordLetters
}
