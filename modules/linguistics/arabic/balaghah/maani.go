package balaghah

import (
	"fmt"
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/wordforms"
)

// presentPrefixes are the letters a fi'il mudhari' begins with (أَنَيْتُ).
var presentPrefixes = []rune{arabic.HamzaOnAlif, arabic.Nun, arabic.Ya, arabic.Ta}

// jussivePlural is how a mudhari' majzum of a plural ends, its nun dropped: لَا تَكْتُبُوا.
var jussivePlural = string([]rune{arabic.Waw, arabic.Alif})

// readInsya finds the styles of insya' talabi in each sentence: istifham by هَلْ, or by a question mark with the tool
// that asks (or the first word); nida', tamanni and tarajji by their tools; nahy by لَا before a mudhari' majzum; and
// amr by an imperative at the head of a clause, or by the lam of amr before a mudhari' majzum.
func (balaghah *Engine) readInsya(read *reading) {
	for _, sentence := range read.sentenceSpans() {
		first, last := sentence[0], sentence[1]
		asked := false
		for position := first; position <= last; position++ {
			if read.tokens[position].is(alwaysAsking) {
				read.mark(StyleIstifham, styleNotes[StyleIstifham], position)
				asked = true
			}
		}
		if !asked && read.tokens[last].question {
			tool := first
			for position := first; position <= min(last, first+2); position++ {
				if read.tokens[position].is(interrogative) {
					tool = position
					break
				}
			}
			read.mark(StyleIstifham, styleNotes[StyleIstifham], tool)
		}
		for position := first; position <= last; position++ {
			word := read.tokens[position]
			switch {
			case word.is(vocatives):
				read.mark(StyleNida, styleNotes[StyleNida], position)
			case word.is(wishing):
				read.mark(StyleTamanni, styleNotes[StyleTamanni], position)
			case word.is(hoping):
				read.mark(StyleTarajji, styleNotes[StyleTarajji], position)
			case word.is(negation) && position < last && !read.tokens[last].question && headsClause(read, position) &&
				isJussive(read.tokens[position+1]):
				read.mark(StyleNahy, styleNotes[StyleNahy], position, position+1)
			case balaghah.isImperative(read, position):
				read.mark(StyleAmr, styleNotes[StyleAmr], position)
			}
		}
	}
}

// isJussive says whether a word is written as a fi'il mudhari' majzum: it begins as a mudhari' does and ends with
// sukun, or with the waw and alif of a plural whose nun has dropped.
func isJussive(word token) bool {
	letters := []rune(word.plain)
	if len(letters) < shortestStem || !slices.Contains(presentPrefixes, letters[0]) {
		return false
	}
	last := word.lastLetter()
	return last.HasMark(arabic.Sukun) && !arabic.IsWeak(last.Character) ||
		len(letters) > 4 && string(letters[len(letters)-2:]) == jussivePlural
}

// headsClause says whether a word begins a clause: it is the first of the text or of a clause, after a conjunction
// written apart (أَوْ لَا تُصَدِّقْ), or written with و or ف (وَلَا تَقْرَبُوا).
func headsClause(read *reading, position int) bool {
	word := read.tokens[position]
	if position == 0 || read.tokens[position-1].clauseEnd || read.tokens[position-1].sentence != word.sentence ||
		read.tokens[position-1].is(joining) {
		return true
	}
	letters := []rune(word.plain)
	return letters[0] == arabic.Waw || letters[0] == arabic.Fa
}

// isImperative says whether a word is amr: an imperative of the dictionary's verbs, and no past or present, at the
// head of a clause; or the lam of amr joined to a mudhari' majzum (لِيُنْفِقْ، فَلْيَكْتُبْ).
func (balaghah *Engine) isImperative(read *reading, position int) bool {
	word := read.tokens[position]
	if isTool(word) || word.is(wishing) || word.is(hoping) {
		return false
	}
	letters := []rune(withoutConjunction(word.plain))
	if len(letters) > shortestStem && letters[0] == arabic.Lam {
		rest := word
		rest.plain, rest.letters = string(letters[1:]), word.letters[len(word.letters)-len(letters)+1:]
		if isJussive(rest) && word.hasMarks() {
			return true
		}
	}
	if position > 0 && !read.tokens[position-1].clauseEnd && read.tokens[position-1].sentence == word.sentence {
		return false
	}
	if isNoun(word) || !endsAsImperative(read, position) {
		return false
	}
	kinds := balaghah.verbKinds(word.text)
	return kinds[wordforms.Imperative] && !kinds[wordforms.Past] && !kinds[wordforms.Present]
}

// endsAsImperative says whether a word written with its marks ends as an imperative does: with sukun; with kasra
// before the article or a hamzat wasl (اُكْتُبِ الدَّرْسَ); with the waw and alif of a plural (اُكْتُبُوا); or with
// the ya of a woman (اُكْتُبِي). A word without its marks may be a noun or a past verb: it is not read as amr.
func endsAsImperative(read *reading, position int) bool {
	word := read.tokens[position]
	if !word.hasMarks() {
		return false
	}
	letters, last := []rune(word.plain), word.lastLetter()
	beforeWasla := position+1 < len(read.tokens) &&
		strings.HasPrefix(read.tokens[position+1].plain, string(arabic.Alif))
	switch {
	case last.HasMark(arabic.Sukun):
		return true
	case last.VowelMark() == arabic.Kasra && beforeWasla:
		return true
	case len(letters) > shortestStem && string(letters[len(letters)-2:]) == jussivePlural:
		return true
	}
	return last.Character == arabic.Ya && !last.HasMark(arabic.Shadda) && len(word.letters) > 1 &&
		word.letters[len(word.letters)-2].VowelMark() == arabic.Kasra
}

// nounEndings are the marks a verb never ends with: tanwin, and the damma of a noun marfu' (an imperative ends with
// sukun, or with the vowel of a weak letter or before a hamzat wasl).
var nounEndings = []rune{arabic.Fathatan, arabic.Dammatan, arabic.Kasratan, arabic.Damma}

// isNoun says whether a word is written as a noun: with the article, with ta marbuta, or with an ending a verb never
// has.
func isNoun(word token) bool {
	last := word.lastLetter()
	return word.content != word.stem || last.Character == arabic.TaMarbuta ||
		slices.ContainsFunc(nounEndings, last.HasMark) ||
		slices.ContainsFunc(word.letters, func(letter arabic.Letter) bool {
			return slices.ContainsFunc([]rune{arabic.Fathatan, arabic.Dammatan, arabic.Kasratan}, letter.HasMark)
		})
}

// readTaukid counts the tools of taukid in each sentence: إِنَّ or أَنَّ (written with shadda, or without marks and
// not before a verb, as إِنْ and أَنْ go before one), the lam of ibtida' on a later word of a sentence with إِنَّ,
// قَدْ before a past verb, لَقَدْ (a lam and قَدْ), an oath, أَلَا or أَمَا at the head of a sentence, and the nun of
// taukid.
func (balaghah *Engine) readTaukid(read *reading) {
	for _, sentence := range read.sentenceSpans() {
		first, last := sentence[0], sentence[1]
		withInna := false
		for position := first; position <= last; position++ {
			word := read.tokens[position]
			emphases := 0
			switch {
			case word.is(laqad):
				emphases = 2
			case word.is(inna) && balaghah.isInna(read, position):
				emphases, withInna = 1, true
			case withInna && isLamOfIbtida(word):
				emphases = 1
			case word.is(qad) && position < last && balaghah.verbKinds(read.tokens[position+1].text)[wordforms.Past]:
				emphases = 1
			case word.is(oaths), position == first && word.is(warnings), hasNunOfTaukid(word):
				emphases = 1
			}
			if emphases == 0 {
				continue
			}
			read.emphases[word.sentence] += emphases
			read.mark(StyleTaukid, fmt.Sprintf(explainTaukid, word.text), position)
		}
	}
}

// isInna says whether a word of the table of إِنَّ is إِنَّ: written with shadda, or with a pronoun on it, or written
// without marks and not before a verb.
func (balaghah *Engine) isInna(read *reading, position int) bool {
	word := read.tokens[position]
	switch {
	case slices.ContainsFunc(word.letters, func(letter arabic.Letter) bool {
		return letter.Character == arabic.Nun && letter.HasMark(arabic.Shadda)
	}):
		return true
	case !word.is(withoutMark):
		return true
	case word.hasMarks() || position+1 >= len(read.tokens):
		return false
	}
	return len(balaghah.verbKinds(read.tokens[position+1].text)) == 0
}

// isLamOfIbtida says whether a word begins with the lam of ibtida': a lam with fatha joined to a word that is not one
// of the particles that begin with it (لَا، لَمْ، لَنْ، لَعَلَّ، لَيْتَ، لَقَدْ).
func isLamOfIbtida(word token) bool {
	if len(word.letters) <= shortestStem || word.letters[0].Character != arabic.Lam ||
		word.letters[0].VowelMark() != arabic.Fatha {
		return false
	}
	return !word.is(negations) && !word.is(hoping) && !word.is(wishing) && !word.is(laqad)
}

// hasNunOfTaukid says whether a word is a mudhari' with the nun of taukid: it begins as a mudhari' does, after a lam
// or a conjunction joined before it, and ends with a nun with shadda (لَأَكْتُبَنَّ).
func hasNunOfTaukid(word token) bool {
	last := word.lastLetter()
	if last.Character != arabic.Nun || !last.HasMark(arabic.Shadda) {
		return false
	}
	letters := []rune(withoutConjunction(word.plain))
	if len(letters) > 0 && letters[0] == arabic.Lam {
		letters = letters[1:]
	}
	return len(letters) > shortestStem && slices.Contains(presentPrefixes, letters[0])
}

// readQasr finds qasr by إِنَّمَا, and by a negation before إِلَّا in the same sentence.
func readQasr(read *reading) {
	for position, word := range read.tokens {
		switch {
		case word.is(innama):
			read.mark(StyleQasr, explainQasrInnama, position)
		case word.is(illa):
			for before := position - 1; before >= 0 && read.tokens[before].sentence == word.sentence; before-- {
				if read.tokens[before].is(negations) {
					read.mark(StyleQasr, fmt.Sprintf(explainQasrNafi, read.tokens[before].text), before, position)
					break
				}
			}
		}
	}
}
