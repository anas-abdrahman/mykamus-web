package dictionary

import (
	"regexp"
	"strings"

	"app/models"
)

// Split is a suggestion to move the end of the Malay text to English. Much of the first dictionary's English sits
// inside its Malay text, such as "Identitiidentification, Evidence Of Identity" with nothing under English. The split
// finds where the English seems to start. It guesses from the words used elsewhere in the dictionary and is wrong now
// and then ("Selamat Sore"), so a person always decides.
type Split struct {
	Malay   string `json:"malay"`
	English string `json:"english"`
}

// latinWord is a word written in Latin letters.
var latinWord = regexp.MustCompile(`[A-Za-z']+`)

// What the use of a word says of its language: a word is Malay when it is used in Malay at least fewestMalayUses times
// and not by far more in English (languageLead times as much); English the other way round, at least fewestEnglishUses
// times.
const (
	fewestMalayUses   = 2
	fewestEnglishUses = 3
	languageLead      = 3
)

// shortestJointPart is the fewest letters of each of the Malay and the English word written as one.
const shortestJointPart = 4

// A text is mostly English when englishWordsOf of every ofEveryWords words lean English.
const (
	englishWordsOf = 4
	ofEveryWords   = 5
)

// cutTrailing is what is left off the end of the Malay text when the English is cut away from it.
const cutTrailing = " ,;(/"

// vocabulary counts how often each word appears in the Malay and in the English of entries that have both.
type vocabulary struct {
	malay, english map[string]int
}

// vocabularyOf counts the words of the meanings of the entries that have both languages.
func vocabularyOf(entries []Entry) vocabulary {
	usage := vocabulary{malay: map[string]int{}, english: map[string]int{}}
	for index := range entries {
		if entries[index].English == "" {
			continue
		}
		for _, term := range entries[index].record.Terms {
			if term.Kind != models.Meaning {
				continue
			}
			counts := usage.malay
			if term.Language == string(English) {
				counts = usage.english
			}
			for _, word := range latinWord.FindAllString(term.Text, -1) {
				counts[strings.ToLower(word)]++
			}
		}
	}
	return usage
}

func (usage vocabulary) isMalay(word string) bool {
	return usage.malay[word] >= fewestMalayUses && usage.malay[word]*languageLead >= usage.english[word]
}

func (usage vocabulary) isEnglish(word string) bool {
	return usage.english[word] >= fewestEnglishUses && usage.english[word] > usage.malay[word]*languageLead
}

// split finds where English starts in the Malay text of an entry that has no English.
func (usage vocabulary) split(entry *Entry) (Split, bool) {
	if entry.English != "" {
		return Split{}, false
	}
	text := entry.Malay
	spans := latinWord.FindAllStringIndex(text, -1)

	for index, span := range spans {
		word := text[span[0]:span[1]]
		lower := strings.ToLower(word)

		cut := -1
		switch {
		case !usage.isMalay(lower) && !usage.isEnglish(lower):
			cut = usage.joint(word, span[0])
		case usage.isEnglish(lower) && usage.malay[lower] == 0 &&
			(index+1 >= len(spans) || usage.leansEnglish(text[spans[index+1][0]:spans[index+1][1]])):
			cut = span[0]
		}
		if cut > 0 && usage.mostlyEnglish(text[cut:]) {
			before := strings.TrimRight(text[:cut], cutTrailing)
			if before != "" {
				return Split{Malay: before, English: strings.TrimSpace(text[cut:])}, true
			}
		}
	}
	return Split{}, false
}

// joint finds the place where a Malay and an English word were written as one, such as "Memperingaticommemoration".
func (usage vocabulary) joint(word string, start int) int {
	for cutAt := shortestJointPart; cutAt <= len(word)-shortestJointPart; cutAt++ {
		malay, english := strings.ToLower(word[:cutAt]), word[cutAt:]
		if english == strings.ToLower(english) && usage.isMalay(malay) && usage.isEnglish(english) {
			return start + cutAt
		}
	}
	return -1
}

// leansEnglish says whether a word is used in English at least as much as in Malay.
func (usage vocabulary) leansEnglish(word string) bool {
	lower := strings.ToLower(word)
	return usage.english[lower] >= usage.malay[lower]
}

// mostlyEnglish reports whether at least englishWordsOf of every ofEveryWords words are used in English as much as in
// Malay.
func (usage vocabulary) mostlyEnglish(text string) bool {
	words := latinWord.FindAllString(text, -1)
	english := 0
	for _, word := range words {
		if usage.leansEnglish(word) {
			english++
		}
	}
	return len(words) > 0 && english*ofEveryWords >= len(words)*englishWordsOf
}
