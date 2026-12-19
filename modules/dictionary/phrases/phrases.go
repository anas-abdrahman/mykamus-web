// Package phrases tells the dictionary's words from its phrases and sentences, and finds the words a phrase is built
// on. سَلَام is a word; أَلْقَى تَحِيَّةً أو سَلَاماً (على) is a phrase built on أَلْقَى، تَحِيَّة and سَلَام, and shows how
// they are used. A phrase stays an entry of its own (its id, links and meanings are kept); it is linked to its words.
package phrases

import (
	"regexp"
	"slices"
	"strings"

	"app/models"
	"app/modules/linguistics/arabic"
)

var (
	// bracketed is a part in brackets: what a verb takes (اِبْتَعَدَ (عن)) or a note.
	bracketed = regexp.MustCompile(`\([^)]*\)|\[[^\]]*\]`)
	// presentAfter is the dash before a present or masdar, however spaced (كَتَبَ - يَكْتُبُ، زَلَّ- يَزِلُّ).
	presentAfter = regexp.MustCompile(`\s*-\s*`)
	// pluralNote is a note of the plural after a word, to its end.
	pluralNote = regexp.MustCompile(`\s(` + strings.Join(pluralMarkers, "|") + `)\s*:.*$`)
)

// pluralMarkers are the ways a note of the plural is introduced after a word: حِينَ ج: أَحْيَان.
var pluralMarkers = []string{
	string(arabic.Jim),
	string(arabic.Jim) + string(arabic.Tatweel),
	string(arabic.Jim) + regexp.QuoteMeta("."),
	string([]rune{arabic.Jim, arabic.Mim, arabic.Ain}),
}

// A headword's parts are separated by these: commas and semicolons, Arabic or Latin, and a slash.
const partSeparators = string(arabic.Comma) + string(arabic.Semicolon) + ",/"

// Punctuation around a word that is not part of it.
const wordPunctuation = "!?.:" + string(arabic.QuestionMark) + "«»\"'"

// Entry is a dictionary headword and its meanings, in any language, as one text.
type Entry struct {
	ID       int64
	Headword string
	Meaning  string
}

// segments are the parts of a headword separated by commas, each a list of its Arabic words, without what is in
// brackets, a plural note, the present and masdar after " - ", and a preposition joined by a tatweel (لِـ، بِـ), which
// belongs to the word before it. A comma separates spellings of one entry (قَلَعَ، قَلَّعَ).
func segments(headword string) [][]string {
	text := pluralNote.ReplaceAllString(bracketed.ReplaceAllString(headword, " "), "")
	text = presentAfter.Split(text, 2)[0]
	found := [][]string{}
	for _, part := range strings.FieldsFunc(text, func(character rune) bool {
		return strings.ContainsRune(partSeparators, character)
	}) {
		segment := []string{}
		for _, field := range strings.Fields(part) {
			field = strings.Trim(field, wordPunctuation)
			if field == "" || strings.HasSuffix(field, string(arabic.Tatweel)) || !hasArabicLetter(field) {
				continue
			}
			segment = append(segment, field)
		}
		if len(segment) > 0 {
			found = append(found, segment)
		}
	}
	return found
}

// words are all the Arabic words of a headword, in order.
func words(headword string) []string {
	all := []string{}
	for _, segment := range segments(headword) {
		all = append(all, segment...)
	}
	return all
}

func hasArabicLetter(word string) bool {
	return strings.ContainsFunc(word, arabic.IsLetterRange)
}

// Kind tells a word from a phrase. A headword is a phrase when one of its parts has two words or more that are not
// particles (أَلْقَى تَحِيَّةً أو سَلَاماً، طَالِبُ العِلْمِ). Spellings of one word (قَلَعَ، قَلَّعَ) and a verb with its
// preposition (اِبْتَعَدَ (عن)، اِتَّسَعَ لِـ، صَبَّ إلى) are words.
func (linker *Linker) Kind(headword string) models.EntryKind {
	for _, segment := range segments(headword) {
		content := 0
		for _, one := range segment {
			if candidate, known := linker.headwordKey(one); !known || !linker.common[candidate] {
				content++
			}
		}
		if content >= 2 {
			return models.EntryPhrase
		}
	}
	return models.EntryWord
}

// key is a word by its letters: no marks, each hamza seat alike, ى as ي and ة as ه.
func key(word string) string {
	letters := []rune{}
	for _, character := range arabic.Normal(word) {
		switch {
		case arabic.IsMark(character) || character == arabic.Tatweel:
			continue
		case character == arabic.HamzaOnAlif || character == arabic.HamzaUnderAlif || character == arabic.AlifMadda:
			character = arabic.Alif
		case character == arabic.HamzaOnWaw || character == arabic.HamzaOnYa:
			character = arabic.Hamza
		case character == arabic.AlifMaqsura:
			character = arabic.Ya
		case character == arabic.TaMarbuta:
			character = arabic.Heh
		}
		letters = append(letters, character)
	}
	return string(letters)
}

// The article, and the letters joined before it or before a word.
var (
	article  = string([]rune{arabic.Alif, arabic.Lam})
	prefixes = []string{string(arabic.Waw), string(arabic.Fa), string(arabic.Ba), string(arabic.Kaf), string(arabic.Lam)}
)

// keysOf are the ways a word of a phrase may be written as its headword: as it is; without an accusative tanwin's
// alif (سَلَاماً is سَلَام); without the article (السَّلَام); and without a letter joined before it (وَالسَّلَام، بِسَلَام).
func keysOf(word string) []string {
	base := key(word)
	if strings.ContainsRune(word, arabic.Fathatan) {
		base = strings.TrimSuffix(base, string(arabic.Alif))
	}
	keys := []string{base}
	add := func(candidate string) {
		if len([]rune(candidate)) >= 2 && !slices.Contains(keys, candidate) {
			keys = append(keys, candidate)
		}
	}
	add(strings.TrimPrefix(base, article))
	for _, prefix := range prefixes {
		if rest, found := strings.CutPrefix(base, prefix); found {
			add(rest)
			add(strings.TrimPrefix(rest, article))
		}
	}
	// لِلـ: the lam joined before an article that lost its alif (لِلسَّلَام).
	if rest, found := strings.CutPrefix(base, string([]rune{arabic.Lam, arabic.Lam})); found {
		add(string(arabic.Lam) + rest)
	}
	return keys
}

// Link is a word of the dictionary a phrase is built on, and the grounds it stands on.
type Link struct {
	PhraseID int64
	WordID   int64
	Position int
	Written  string
	Basis    models.PhraseBasis
}

// pointingAt is the link to a word of the dictionary, on the grounds given.
func (link Link) pointingAt(wordID int64, basis models.PhraseBasis) Link {
	link.WordID, link.Basis = wordID, basis
	return link
}

// Linker finds the words of phrases. Build it once from every entry.
type Linker struct {
	words map[string][]word
	// common are the words that are in too many phrases to say anything of them, mostly particles (في، على، أو).
	common map[string]bool
	// meanings are the words of each entry's meaning, and commonMeaning those in too many to tell senses apart.
	meanings      map[int64]map[string]bool
	commonMeaning map[string]bool
}

type word struct {
	id      int64
	written string
	// verb is set for a headword written as a verb: with its present (حَدَّ - يَحُدُّ) or ending in a fatha (حَدَّ).
	verb bool
}

// looksLikeNoun says whether a word of a phrase is written as a noun: with the article, a tanwin, or a case ending of
// damma or kasra (حَدُّ الأَمَان), which a past verb never has.
func looksLikeNoun(written string) bool {
	if strings.HasPrefix(key(written), article) ||
		strings.ContainsAny(written, string([]rune{arabic.Fathatan, arabic.Dammatan, arabic.Kasratan})) {
		return true
	}
	letters := marksByLetter(written)
	if len(letters) == 0 {
		return false
	}
	ending := vowelOf(letters[len(letters)-1].marks)
	return ending == arabic.Damma || ending == arabic.Kasra
}

// isVerbHeadword says whether a headword is written as a verb.
func isVerbHeadword(headword string, written string) bool {
	if strings.Contains(headword, arabic.FormSeparator) {
		return true
	}
	letters := marksByLetter(written)
	return len(letters) > 0 && slices.Equal(letters[len(letters)-1].marks, []rune{arabic.Fatha}) ||
		len(letters) > 0 && slices.Equal(letters[len(letters)-1].marks, []rune{arabic.Shadda, arabic.Fatha})
}

// functionWords link nowhere: particles, prepositions, pronouns and words that stand for any (فلان، كذا، شيء). They are
// named, not counted: a word used in many phrases may still be what they are about (ماء، علم، حرب، قانون).
var functionWords = wordsOf(
	[]rune{arabic.Fa, arabic.Ya}, []rune{arabic.Ain, arabic.Lam, arabic.AlifMaqsura},
	[]rune{arabic.HamzaUnderAlif, arabic.Lam, arabic.AlifMaqsura}, []rune{arabic.Ain, arabic.Nun},
	[]rune{arabic.Mim, arabic.Nun}, []rune{arabic.HamzaOnAlif, arabic.Waw}, []rune{arabic.Mim, arabic.Alif},
	[]rune{arabic.Lam, arabic.Alif}, []rune{arabic.Lam, arabic.Mim}, []rune{arabic.Lam, arabic.Nun},
	[]rune{arabic.HamzaOnAlif, arabic.Nun}, []rune{arabic.Qaf, arabic.Dal}, []rune{arabic.Tha, arabic.Mim},
	[]rune{arabic.Hah, arabic.Ta, arabic.AlifMaqsura}, []rune{arabic.Mim, arabic.Ain},
	[]rune{arabic.Ba, arabic.Ya, arabic.Nun}, []rune{arabic.Ain, arabic.Nun, arabic.Dal}, []rune{arabic.Kaf, arabic.Lam},
	[]rune{arabic.Ba, arabic.Ain, arabic.Dad}, []rune{arabic.HamzaOnAlif, arabic.Ya}, []rune{arabic.Lam, arabic.Heh},
	[]rune{arabic.Lam, arabic.Heh, arabic.Alif}, []rune{arabic.Lam, arabic.Heh, arabic.Mim},
	[]rune{arabic.Ain, arabic.Lam, arabic.Ya, arabic.Heh}, []rune{arabic.Ain, arabic.Lam, arabic.Ya, arabic.Heh, arabic.Alif},
	[]rune{arabic.Ba, arabic.Heh}, []rune{arabic.Ba, arabic.Heh, arabic.Alif}, []rune{arabic.Fa, arabic.Ya, arabic.Heh},
	[]rune{arabic.Fa, arabic.Ya, arabic.Heh, arabic.Alif}, []rune{arabic.Mim, arabic.Nun, arabic.Heh},
	[]rune{arabic.Mim, arabic.Nun, arabic.Heh, arabic.Alif}, []rune{arabic.Ain, arabic.Nun, arabic.Heh},
	[]rune{arabic.Heh, arabic.Waw}, []rune{arabic.Heh, arabic.Ya}, []rune{arabic.Heh, arabic.Mim},
	[]rune{arabic.Heh, arabic.Thal, arabic.Alif}, []rune{arabic.Heh, arabic.Thal, arabic.Heh},
	[]rune{arabic.Thal, arabic.Lam, arabic.Kaf}, []rune{arabic.Ta, arabic.Lam, arabic.Kaf},
	[]rune{arabic.Alif, arabic.Lam, arabic.Thal, arabic.Ya}, []rune{arabic.Alif, arabic.Lam, arabic.Ta, arabic.Ya},
	[]rune{arabic.Alif, arabic.Lam, arabic.Kha}, []rune{arabic.Kaf, arabic.Thal, arabic.Alif},
	[]rune{arabic.Fa, arabic.Lam, arabic.Alif, arabic.Nun}, []rune{arabic.Ghain, arabic.Ya, arabic.Ra},
	[]rune{arabic.Shin, arabic.Ya, arabic.Hamza}, []rune{arabic.Ya, arabic.Alif},
	[]rune{arabic.HamzaUnderAlif, arabic.Thal, arabic.Alif}, []rune{arabic.HamzaOnAlif, arabic.Mim, arabic.Alif},
	[]rune{arabic.Alif, arabic.Lam, arabic.Lam, arabic.Heh},
)

// wordsOf writes words given letter by letter.
func wordsOf(words ...[]rune) []string {
	written := make([]string, len(words))
	for index, word := range words {
		written[index] = string(word)
	}
	return written
}

// NewLinker indexes the words of the dictionary, then counts in how many phrases each is, to leave the particles out.
func NewLinker(entries []Entry) *Linker {
	linker := &Linker{words: map[string][]word{}, common: map[string]bool{},
		meanings: map[int64]map[string]bool{}, commonMeaning: map[string]bool{}}
	meaningUses, withMeaning := map[string]int{}, 0
	for _, entry := range entries {
		if stems := meaningWords(entry.Meaning); len(stems) > 0 {
			linker.meanings[entry.ID] = stems
			withMeaning++
			for stem := range stems {
				meaningUses[stem]++
			}
		}
	}
	for stem, count := range meaningUses {
		if float64(count) > max(mostCommonMeaning*float64(withMeaning), fewestCommonMeaning) {
			linker.commonMeaning[stem] = true
		}
	}
	// A word is indexed by each spelling it gives (قَلَعَ، قَلَّعَ), once.
	for _, entry := range entries {
		parts := segments(entry.Headword)
		if slices.ContainsFunc(parts, func(segment []string) bool { return len(segment) != 1 }) {
			continue
		}
		indexed := map[string]bool{}
		for _, segment := range parts {
			if written := segment[0]; !indexed[key(written)] {
				indexed[key(written)] = true
				linker.words[key(written)] = append(linker.words[key(written)],
					word{id: entry.ID, written: written, verb: isVerbHeadword(entry.Headword, written)})
			}
		}
	}
	for _, particle := range functionWords {
		linker.common[key(particle)] = true
	}
	return linker
}

// headwordKey is the first way a word of a phrase is written that some headword writes.
func (linker *Linker) headwordKey(written string) (string, bool) {
	for _, candidate := range keysOf(written) {
		if _, known := linker.words[candidate]; known {
			return candidate, true
		}
	}
	return "", false
}

// Links finds the words a phrase is built on, in the order they are written. A word written with marks is only linked
// to headwords whose marks agree; a word that is a particle, or that no headword writes, is left out. Of entries spelt
// alike, those whose meaning shares most with the phrase's are linked; when none shares, all are, BySpelling.
func (linker *Linker) Links(phrase Entry) []Link {
	links := []Link{}
	phraseMeaning := meaningWords(phrase.Meaning)
	for position, written := range words(phrase.Headword) {
		candidate, known := linker.headwordKey(written)
		if !known || linker.common[candidate] || len([]rune(candidate)) < 2 {
			continue
		}
		agreeing := []word{}
		for _, one := range linker.words[candidate] {
			if marksAgree(written, one.written) {
				agreeing = append(agreeing, one)
			}
		}
		// A word with the article or a tanwin is a noun: of headwords spelt alike, the verbs are not it (حَدُّ الأَمَان
		// is the noun حَدّ, not the verb حَدَّ).
		if looksLikeNoun(written) {
			nouns := slices.DeleteFunc(slices.Clone(agreeing), func(one word) bool { return one.verb })
			if len(nouns) > 0 {
				agreeing = nouns
			}
		}
		links = append(links, linker.bySense(agreeing, phraseMeaning, Link{PhraseID: phrase.ID, Position: position, Written: written})...)
	}
	return links
}

// bySense links a word of a phrase to the entries spelt so whose meaning shares most with the phrase's. The link
// given says where the word stands in the phrase; each link made adds the word it points at and its grounds.
func (linker *Linker) bySense(spelt []word, phraseMeaning map[string]bool, stands Link) []Link {
	scores, best := make([]int, len(spelt)), 0
	for index, one := range spelt {
		scores[index] = linker.sharedMeaning(phraseMeaning, linker.meanings[one.id])
		best = max(best, scores[index])
	}
	links := []Link{}
	for index, one := range spelt {
		switch {
		case best > 0 && scores[index] == best:
			links = append(links, stands.pointingAt(one.id, models.BasisMeaning))
		case best == 0 && len(spelt) == 1:
			links = append(links, stands.pointingAt(one.id, models.BasisOnly))
		case best == 0:
			links = append(links, stands.pointingAt(one.id, models.BasisSpelling))
		}
	}
	return links
}

// marksAgree says whether two spellings of a word could be one word. They are lined up from the end, so an article or a
// letter joined before one does not matter, and compared letter by letter, the last letter (its case) aside: each mark
// both write must agree. A spelling without marks agrees with any.
func marksAgree(first, second string) bool {
	firstLetters := withoutSunShadda(withoutTanwinAlif(marksByLetter(first)))
	secondLetters := withoutSunShadda(withoutTanwinAlif(marksByLetter(second)))
	if len(firstLetters) == 0 || len(secondLetters) == 0 {
		return true
	}
	// The last letter's vowel is its case, but a shadda there is part of the word: أَلَم is not أَلَمّ.
	lastFirst, lastSecond := firstLetters[len(firstLetters)-1].marks, secondLetters[len(secondLetters)-1].marks
	if len(lastFirst) > 0 && len(lastSecond) > 0 && slices.Contains(lastFirst, arabic.Shadda) != slices.Contains(lastSecond, arabic.Shadda) {
		return false
	}
	for offset := 0; offset < min(len(firstLetters), len(secondLetters)); offset++ {
		// A hamza written on the alif, above or below, is a vowel too: أَسْنَان is not إِسْنَان.
		characterFirst := firstLetters[len(firstLetters)-1-offset].character
		characterSecond := secondLetters[len(secondLetters)-1-offset].character
		if isAlifHamza(characterFirst) && isAlifHamza(characterSecond) && characterFirst != characterSecond {
			return false
		}
	}
	for offset := 1; offset < min(len(firstLetters), len(secondLetters)); offset++ {
		marksFirst := firstLetters[len(firstLetters)-1-offset].marks
		marksSecond := secondLetters[len(secondLetters)-1-offset].marks
		vowelFirst, vowelSecond := vowelOf(marksFirst), vowelOf(marksSecond)
		if vowelFirst != 0 && vowelSecond != 0 && vowelFirst != vowelSecond {
			return false
		}
		bothMarked := len(marksFirst) > 0 && len(marksSecond) > 0
		if bothMarked && slices.Contains(marksFirst, arabic.Shadda) != slices.Contains(marksSecond, arabic.Shadda) {
			return false
		}
	}
	return true
}

func isAlifHamza(character rune) bool {
	return character == arabic.HamzaOnAlif || character == arabic.HamzaUnderAlif || character == arabic.AlifMadda
}

// withoutTanwinAlif drops the alif written after an accusative tanwin (سَلَاماً), which is no letter of the word.
func withoutTanwinAlif(marks []letterMarks) []letterMarks {
	last := len(marks) - 1
	if last >= 1 && marks[last].character == arabic.Alif && len(marks[last].marks) == 0 &&
		slices.Contains(marks[last-1].marks, arabic.Fathatan) {
		return marks[:last]
	}
	return marks
}

// letterMarks is a letter and its marks.
type letterMarks struct {
	character rune
	marks     []rune
}

// withoutSunShadda takes off the shadda the article leaves on a sun letter (الصَّرْف، لِلشَّمْس): it is not the word's.
func withoutSunShadda(letters []letterMarks) []letterMarks {
	for index := 1; index+1 < len(letters) && index <= 3; index++ {
		before, lam, after := letters[index-1].character, letters[index], letters[index+1]
		if lam.character != arabic.Lam || len(lam.marks) > 0 || !slices.Contains(after.marks, arabic.Shadda) ||
			(before != arabic.Alif && before != arabic.Lam) {
			continue
		}
		letters = slices.Clone(letters)
		letters[index+1].marks = slices.DeleteFunc(slices.Clone(after.marks), func(mark rune) bool {
			return mark == arabic.Shadda
		})
		return letters
	}
	return letters
}

func marksByLetter(word string) []letterMarks {
	letters := []letterMarks{}
	for _, character := range arabic.Normal(word) {
		if arabic.IsMark(character) {
			if len(letters) > 0 {
				letters[len(letters)-1].marks = append(letters[len(letters)-1].marks, character)
			}
			continue
		}
		letters = append(letters, letterMarks{character: character})
	}
	return letters
}

func vowelOf(marks []rune) rune {
	for _, mark := range marks {
		if arabic.IsVowel(mark) || mark == arabic.Sukun {
			return mark
		}
	}
	return 0
}
