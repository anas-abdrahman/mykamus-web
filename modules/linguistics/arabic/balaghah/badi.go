package balaghah

import (
	"fmt"
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// shortestKey is the fewest letters a word keeps once a pronoun at its end is taken away.
const shortestKey = 2

// keysOf are the forms a word is compared in for tibaq: without the article, without the alif of a tanwin, and
// without a pronoun at its end (شَرُّهَا is شَرّ).
func keysOf(word token) []string {
	keys := []string{word.content}
	if trimmed, found := strings.CutSuffix(word.content, string(arabic.Alif)); found && trimmed != "" {
		keys = append(keys, trimmed)
	}
	for pronoun := range attachedPronouns {
		if trimmed, found := strings.CutSuffix(word.content, pronoun); found && len([]rune(trimmed)) >= shortestKey {
			keys = append(keys, trimmed)
		}
	}
	return keys
}

// isTool says whether a word is one of the particles the tables of styles list, which badi' does not compare.
func isTool(word token) bool {
	for _, set := range []map[string][]arabic.Letter{interrogative, vocatives, wishing, hoping, inna, qad, laqad, oaths,
		warnings, withoutMark, innama, illa, negations, similes, negatingWords, particles} {
		if word.is(set) {
			return true
		}
	}
	return false
}

// readTibaq finds tibaq: two words of the table of opposites (tibaq ijab), and a word said once and once negated
// (tibaq salb: يَعْلَمُونَ، لَا يَعْلَمُونَ).
func readTibaq(read *reading) {
	for one := range read.tokens {
		for other := one + 1; other < len(read.tokens); other++ {
			first, second := read.tokens[one], read.tokens[other]
			if isTool(first) || isTool(second) {
				continue
			}
			if areOpposite(first, second) {
				read.mark(StyleTibaq, fmt.Sprintf(explainTibaqIjab, first.text, second.text), one, other)
				continue
			}
			if first.content == second.content && len([]rune(first.content)) >= shortestStem &&
				negated(read, one) != negated(read, other) {
				read.mark(StyleTibaq, fmt.Sprintf(explainTibaqSalb, first.text+"، "+second.text), one, other)
			}
		}
	}
}

// areOpposite says whether two words are a pair of the table of opposites.
func areOpposite(first, second token) bool {
	for _, key := range keysOf(first) {
		if opposite, found := oppositeOf[key]; found && slices.Contains(keysOf(second), opposite) {
			return true
		}
	}
	return false
}

// negated says whether the word before one negates it.
func negated(read *reading, position int) bool {
	return position > 0 && read.tokens[position-1].is(negatingWords) &&
		read.tokens[position-1].sentence == read.tokens[position].sentence
}

// The letters a word's affixes are written with, which jinas does not count as a difference at the head or end of a
// word: يَكْتُبُ and تَكْتُبُ, كَتَبَتْ and كَتَبْنَ are one word.
var affixLetters = []rune{arabic.Alif, arabic.Ta, arabic.Nun, arabic.Ya, arabic.Waw, arabic.Heh, arabic.TaMarbuta}

// shortestJinas is the fewest letters the words of a jinas have, so that short words a letter apart are not read.
const shortestJinas = 3

// readJinas finds jinas that is not complete: two words of one sentence with the same number of letters, a letter
// apart (at the head or end, for words of three letters: الْخَيْلُ، الْخَيْرُ but not آخِر، أَمْر), where the letter
// is not an affix at the head or end (الْخَيْلُ، الْخَيْرُ؛ يَنْهَوْنَ، يَنْأَوْنَ). A complete
// jinas (one word in two meanings) rests on meaning: a teacher marks it.
func readJinas(read *reading) {
	for one := range read.tokens {
		sentence := read.tokens[one].sentence
		for other := one + 1; other < len(read.tokens) && read.tokens[other].sentence == sentence; other++ {
			first, second := read.tokens[one], read.tokens[other]
			if isTool(first) || isTool(second) || areOpposite(first, second) {
				continue
			}
			if letterApart([]rune(first.content), []rune(second.content)) {
				read.mark(StyleJinas, fmt.Sprintf(explainJinas, first.text, second.text), one, other)
			}
		}
	}
}

// letterApart says whether two words of the same length and long enough differ in one letter that is not an affix
// letter at the head or the end.
func letterApart(first, second []rune) bool {
	if len(first) != len(second) || len(first) < shortestJinas {
		return false
	}
	differences, at := 0, 0
	for position := range first {
		if first[position] != second[position] {
			differences++
			at = position
		}
	}
	if differences != 1 {
		return false
	}
	atEdge := at == 0 || at == len(first)-1
	if len(first) == shortestJinas && !atEdge {
		return false
	}
	return !atEdge || !slices.Contains(affixLetters, first[at]) || !slices.Contains(affixLetters, second[at])
}

// rhymeLetters is how many last letters the clauses of a saja' share; pronounRhymeLetters how many when they end with
// a pronoun, which many clauses do without rhyming (كَتَبَهَا، قَرَأَهَا).
const (
	rhymeLetters        = 2
	pronounRhymeLetters = 3
	shortestClause      = 2
)

// attachedPronouns are the pronouns written at the end of a word.
var attachedPronouns = wordsOf("ه ها هم هن كم كن نا ك")

// readSaja finds saja': two or more clauses in a row, each of two words or more, whose last words end with the same
// letters and are not the same word.
func readSaja(read *reading) {
	var ends []int
	start := 0
	for position, word := range read.tokens {
		if word.clauseEnd || position == len(read.tokens)-1 {
			if position-start+1 >= shortestClause {
				ends = append(ends, position)
			} else {
				ends = append(ends, -1)
			}
			start = position + 1
		}
	}
	for first := 0; first < len(ends); {
		last := first
		for last+1 < len(ends) && ends[first] >= 0 && ends[last+1] >= 0 &&
			rhyme(read.tokens[ends[last]], read.tokens[ends[last+1]]) {
			last++
		}
		if last > first {
			words := []string{}
			for _, end := range ends[first : last+1] {
				words = append(words, read.tokens[end].text)
			}
			read.mark(StyleSaja, fmt.Sprintf(explainSaja, strings.Join(words, "، ")), ends[first:last+1]...)
		}
		first = last + 1
	}
}

// rhyme says whether two words end a saja': the same last letters, one more when they end with a pronoun, and not
// the same word.
func rhyme(first, second token) bool {
	one, other := []rune(first.bare), []rune(second.bare)
	if first.content == second.content {
		return false
	}
	count := rhymeLetters
	for pronoun := range attachedPronouns {
		if strings.HasSuffix(first.bare, pronoun) && strings.HasSuffix(second.bare, pronoun) {
			count = max(count, len([]rune(pronoun))+1, pronounRhymeLetters)
		}
	}
	if len(one) < count || len(other) < count {
		return false
	}
	return string(one[len(one)-count:]) == string(other[len(other)-count:])
}
