package dictionary

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"
)

// How many letters a search may be wrong by, by its length: a short word has too many near neighbours to guess from,
// and a long one is more likely mistyped.
const (
	fewestLettersToCorrect = 3
	shortSearchLetters     = 4
	mediumSearchLetters    = 8
	editsInShortSearch     = 1
	editsInMediumSearch    = 2
	editsInLongSearch      = 3
)

// allowedEdits is how many edits away a word may be from a search of that many letters to be offered for it, and none
// for a search too short to guess from.
func allowedEdits(letters int) int {
	switch {
	case letters < fewestLettersToCorrect:
		return 0
	case letters <= shortSearchLetters:
		return editsInShortSearch
	case letters <= mediumSearchLetters:
		return editsInMediumSearch
	}
	return editsInLongSearch
}

// nearWord is a word spelled almost like a search, and how many edits away.
type nearWord struct {
	distance int
	word     string
}

// DidYouMean returns words spelled almost like the text. Only Malay and English have Latin spelling to compare.
func (lexicon *Dictionary) DidYouMean(query string, language Language, limit int) []string {
	words := []string{}
	if language == Arabic {
		return words
	}

	needle := normalizeLatin(query)
	length := utf8.RuneCountInString(needle)
	allowed := allowedEdits(length)
	if allowed == 0 {
		return words
	}

	var nearest []nearWord
	seen := map[string]bool{}

	for index := range lexicon.entries {
		for _, part := range splitMeanings(lexicon.entries[index].Text(language)) {
			word := strings.TrimSpace(part)
			folded := normalizeLatin(word)

			difference := utf8.RuneCountInString(folded) - length
			if difference > allowed || difference < -allowed || folded == needle || seen[folded] {
				continue
			}
			seen[folded] = true

			if distance, ok := editDistance(needle, folded, allowed); ok {
				nearest = append(nearest, nearWord{distance, word})
			}
		}
	}

	slices.SortStableFunc(nearest, func(first, second nearWord) int {
		return cmp.Or(cmp.Compare(first.distance, second.distance), cmp.Compare(len(first.word), len(second.word)))
	})
	for _, found := range nearest[:min(max(limit, 0), len(nearest))] {
		words = append(words, found.word)
	}
	return words
}

// editDistance is the Levenshtein distance, giving up once it is certain to exceed most.
func editDistance(from, to string, most int) (int, bool) {
	target := []rune(to)
	previous := make([]int, len(target)+1)
	current := make([]int, len(target)+1)
	for column := range previous {
		previous[column] = column
	}

	row := 0
	for _, fromRune := range from {
		row++
		current[0] = row
		lowest := row

		for column, toRune := range target {
			cost := 1
			if fromRune == toRune {
				cost = 0
			}
			current[column+1] = min(previous[column]+cost, previous[column+1]+1, current[column]+1)
			lowest = min(lowest, current[column+1])
		}

		if lowest > most {
			return 0, false
		}
		previous, current = current, previous
	}

	distance := previous[len(target)]
	return distance, distance <= most
}
