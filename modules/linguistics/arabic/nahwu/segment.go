package nahwu

import (
	"slices"

	"app/models"
	"app/modules/linguistics/arabic"
	"app/modules/linguistics/engine"
)

// segment is one part of a sentence that takes an i'rab of its own: a word, or a preposition written onto the noun
// after it (بِـ of بِالْقَلَمِ).
type segment struct {
	Span engine.Span
	Text string
	// Jar is set when the segment is a preposition, Mabni when it is an isim that never changes.
	Jar   *particle
	Mabni *mabniNoun
	// Definite says the noun carries the article (الْ), and Tanwin that its ending carries tanwin.
	Definite bool
	Tanwin   bool
	Ending   ending
}

// ending is what the last letters of a word show of its case: the states it may be in and the sign that shows them.
type ending struct {
	States []State
	Sign   Sign
	Kind   SignKind
	// Because says why a letter is the sign (a dual, a sound plural); empty for a vowel.
	Because string
}

// segments splits a sentence into the parts that take an i'rab.
func segments(text string) []segment {
	characters := []rune(text)
	parts := []segment{}
	for _, span := range engine.Words(text) {
		word := string(characters[span.Start:span.End])
		if jar, length, definite := attachedJarOf(word); jar != nil {
			parts = append(parts, segment{Span: engine.Span{Start: span.Start, End: span.Start + length},
				Text: string(characters[span.Start : span.Start+length]), Jar: jar})
			nounSpan := engine.Span{Start: span.Start + length, End: span.End}
			noun := newSegment(nounSpan, string(characters[nounSpan.Start:nounSpan.End]))
			noun.Definite = noun.Definite || definite
			parts = append(parts, noun)
			continue
		}
		parts = append(parts, newSegment(span, word))
	}
	return parts
}

// newSegment reads one part: whether it is a listed word, carries the article, and what its ending shows.
func newSegment(span engine.Span, text string) segment {
	part := segment{Span: span, Text: text}
	if jar, listed := separateJarByKey[key(text)]; listed {
		part.Jar = &jar
		return part
	}
	if noun, listed := mabniNounByKey[key(text)]; listed {
		part.Mabni = &noun
		return part
	}
	letters := arabic.Split(text)
	part.Definite = len(letters) > 2 && letters[1].Character == arabic.Lam &&
		(letters[0].Character == arabic.Alif || letters[0].Character == arabic.AlifWasla)
	part.Ending, part.Tanwin = endingOf(letters)
	return part
}

// attachedJarOf reads a preposition of one letter written onto a noun with the article: بِالْ، كَالْ، and لِلْ, where
// the alif of the article is dropped. It gives the preposition, how many characters of the word it takes, and whether
// the noun after it is definite. Before a noun without the article the letter may be its own (بِئْرٌ), so it is not
// taken.
func attachedJarOf(word string) (*particle, int, bool) {
	characters := []rune(word)
	if len(characters) < 4 {
		return nil, 0, false
	}
	for _, attached := range attachedJar {
		if characters[0] != attached.Letter {
			continue
		}
		length := 1
		for length < len(characters) && arabic.IsDiacritic(characters[length]) {
			length++
		}
		if !slices.Contains(characters[1:length], attached.Vowel) || length+1 >= len(characters) {
			return nil, 0, false
		}
		next, after := characters[length], characters[length+1]
		articleFollows := (next == arabic.Alif || next == arabic.AlifWasla) && after == arabic.Lam
		droppedAlif := attached.Letter == arabic.Lam && next == arabic.Lam
		if !articleFollows && !droppedAlif {
			return nil, 0, false
		}
		jar := particle{Role: models.RoleHarfJar, Written: []string{string(characters[:length])},
			BuiltOn: attached.BuiltOn}
		return &jar, length, true
	}
	return nil, 0, false
}

// endingOf reads the case a noun's last letters show, and whether they carry tanwin.
func endingOf(letters []arabic.Letter) (ending, bool) {
	count := len(letters)
	if count == 0 {
		return ending{}, false
	}
	last := letters[count-1]
	before := func(back int) arabic.Letter {
		if count-1-back < 0 {
			return arabic.Letter{}
		}
		return letters[count-1-back]
	}
	switch {
	// The sound masculine plural and the dual show their case by a letter, with a nun after it.
	case endsWithNun(letters, arabic.Fatha, arabic.Waw, arabic.Damma):
		return shownBy(models.SignWaw, becausePlural, models.CaseMarfu), false
	case endsWithNun(letters, arabic.Fatha, arabic.Ya, arabic.Kasra):
		return shownBy(models.SignYa, becausePlural, models.CaseMansub, models.CaseMajrur), false
	case endsWithNun(letters, arabic.Kasra, arabic.Alif, arabic.Fatha):
		return shownBy(models.SignAlif, becauseDual, models.CaseMarfu), false
	case endsWithNun(letters, arabic.Kasra, arabic.Ya, arabic.Fatha):
		return shownBy(models.SignYa, becauseDual, models.CaseMansub, models.CaseMajrur), false
	// Tanwin of fatha is written on the letter before an alif: كِتَابًا.
	case last.Character == arabic.Alif && len(last.Marks) == 0 && before(1).HasMark(arabic.Fathatan):
		return shownBy(models.SignFatha, "", models.CaseMansub), true
	// An alif at the end takes no vowel: الْفَتَى، مُوسَى، الْعَصَا.
	case last.Character == arabic.AlifMaqsura || last.Character == arabic.Alif && len(last.Marks) == 0:
		return ending{Kind: models.SignImpossible}, false
	// A ya after kasra takes no damma or kasra: الْقَاضِي.
	case last.Character == arabic.Ya && len(last.Marks) == 0 && before(1).HasMark(arabic.Kasra):
		return ending{States: []State{models.CaseMarfu, models.CaseMajrur}, Kind: models.SignHeavy}, false
	}
	tanwin := last.HasMark(arabic.Dammatan) || last.HasMark(arabic.Fathatan) || last.HasMark(arabic.Kasratan)
	// The sound feminine plural takes kasra for nasb as well as jarr: رَأَيْتُ الطَّالِبَاتِ.
	femininePlural := last.Character == arabic.Ta && before(1).Character == arabic.Alif
	switch {
	case last.HasMark(arabic.Damma) || last.HasMark(arabic.Dammatan):
		return shownBy(models.SignDamma, "", models.CaseMarfu), tanwin
	case last.HasMark(arabic.Kasra) || last.HasMark(arabic.Kasratan):
		if femininePlural {
			return shownBy(models.SignKasra, "", models.CaseMansub, models.CaseMajrur), tanwin
		}
		return shownBy(models.SignKasra, "", models.CaseMajrur), tanwin
	case last.HasMark(arabic.Fathatan):
		return shownBy(models.SignFatha, "", models.CaseMansub), true
	case last.HasMark(arabic.Fatha):
		// A noun that takes no tanwin (mamnu' min al-sarf) is majrur by fatha: بِأَحْمَدَ، فِي مَسَاجِدَ.
		return shownBy(models.SignFatha, "", models.CaseMansub, models.CaseMajrur), false
	case last.HasMark(arabic.Sukun):
		return shownBy(models.SignSukun, "", models.CaseMajzum), false
	}
	return ending{}, false
}

// endsWithNun says whether a word ends in a nun with nunVowel, after letter, after a letter with vowelBefore: the
// endings of the sound masculine plural and the dual (ـُونَ، ـِينَ، ـَانِ، ـَيْنِ).
func endsWithNun(letters []arabic.Letter, nunVowel, letter, vowelBefore rune) bool {
	count := len(letters)
	return count > 3 && letters[count-1].Character == arabic.Nun && letters[count-1].HasMark(nunVowel) &&
		letters[count-2].Character == letter && letters[count-3].HasMark(vowelBefore)
}

// shownBy is an ending whose written sign shows the states; because says why when the sign is a letter.
func shownBy(sign Sign, because string, states ...State) ending {
	return ending{States: states, Sign: sign, Kind: models.SignWritten, Because: because}
}

// shows says whether the ending may show the state.
func (written ending) shows(state State) bool { return slices.Contains(written.States, state) }
