package balaghah

import (
	"fmt"
	"strings"

	"app/modules/linguistics/arabic"
)

// likeningArticle is كَـ joined to the article, the tool of tasybih written onto what something is likened to.
var likeningArticle = string([]rune{arabic.Kaf, arabic.Alif, arabic.Lam})

// readTasybih finds tasybih by its tool: a tool written as a word (كَأَنَّ، مِثْلُ، يُشْبِهُ), with the word after
// it as what something is likened to; or كَـ joined to the article (كَالْبَحْرِ), the word itself being what it is
// likened to.
// The musyabbah and the likeness rest on meaning: a teacher marks them.
func readTasybih(read *reading) {
	for position, word := range read.tokens {
		switch {
		case word.is(similes) && position+1 < len(read.tokens) && !word.clauseEnd:
			likened := read.tokens[position+1]
			read.parts[position], read.parts[position+1] = PartAdat, PartMusyabbahBih
			read.mark(StyleTasybih, fmt.Sprintf(explainTasybih, word.text, likened.text), position, position+1)
		case strings.HasPrefix(word.stem, likeningArticle) && len([]rune(word.content)) >= shortestStem &&
			word.content != word.stem && kafIsOpen(word):
			read.parts[position] = PartMusyabbahBih
			read.mark(StyleTasybih, fmt.Sprintf(explainTasybih, string(arabic.Kaf), word.text), position)
		}
	}
}

// kafIsOpen says whether the kaf of a word written with marks carries fatha, as the kaf of tasybih does; a word
// written without marks is read as having it.
func kafIsOpen(word token) bool {
	for _, letter := range word.letters {
		if letter.Character == arabic.Kaf {
			return len(letter.Marks) == 0 || letter.VowelMark() == arabic.Fatha
		}
	}
	return false
}
