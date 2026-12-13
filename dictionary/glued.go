package dictionary

import (
	"regexp"
	"strings"

	"app/models"
)

// Much of the first dictionary's English sits inside its Malay text, such as "Identitiidentification, Evidence Of
// Identity" with nothing under English. This finds where the English seems to start. It guesses from the words used
// elsewhere in the dictionary and is wrong now and then ("Selamat Sore"), so a person always decides.

// Split is a suggestion to move the end of the Malay text to English.
type Split struct {
	Malay   string `json:"malay"`
	English string `json:"english"`
}

var latinWord = regexp.MustCompile(`[A-Za-z']+`)

// vocabulary counts how often each word appears in the Malay and in the English of entries that have both.
type vocabulary struct {
	malay, english map[string]int
}

func vocabularyOf(entries []Entry) vocabulary {
	words := vocabulary{malay: map[string]int{}, english: map[string]int{}}
	for i := range entries {
		if entries[i].English == "" {
			continue
		}
		for _, term := range entries[i].record.Terms {
			if term.Kind != models.Meaning {
				continue
			}
			count := words.malay
			if term.Language == string(English) {
				count = words.english
			}
			for _, word := range latinWord.FindAllString(term.Text, -1) {
				count[strings.ToLower(word)]++
			}
		}
	}
	return words
}

func (v vocabulary) isMalay(word string) bool {
	return v.malay[word] >= 2 && v.malay[word]*3 >= v.english[word]
}

func (v vocabulary) isEnglish(word string) bool {
	return v.english[word] >= 3 && v.english[word] > v.malay[word]*3
}

// split finds where English starts in the Malay text of an entry that has no English.
func (v vocabulary) split(entry *Entry) (Split, bool) {
	if entry.English != "" {
		return Split{}, false
	}
	text := entry.Malay
	found := latinWord.FindAllStringIndex(text, -1)

	for i, place := range found {
		word := text[place[0]:place[1]]
		lower := strings.ToLower(word)

		cut := -1
		switch {
		case !v.isMalay(lower) && !v.isEnglish(lower):
			cut = v.joint(word, place[0])
		case v.isEnglish(lower) && v.malay[lower] == 0 && (i+1 >= len(found) || v.leansEnglish(text[found[i+1][0]:found[i+1][1]])):
			cut = place[0]
		}
		if cut > 0 && v.mostlyEnglish(text[cut:]) {
			before := strings.TrimRight(text[:cut], " ,;(/")
			if before != "" {
				return Split{Malay: before, English: strings.TrimSpace(text[cut:])}, true
			}
		}
	}
	return Split{}, false
}

// joint finds the place where a Malay and an English word were written as one, such as "Memperingaticommemoration".
func (v vocabulary) joint(word string, start int) int {
	for at := 4; at <= len(word)-4; at++ {
		first, second := strings.ToLower(word[:at]), word[at:]
		if second == strings.ToLower(second) && v.isMalay(first) && v.isEnglish(second) {
			return start + at
		}
	}
	return -1
}

func (v vocabulary) leansEnglish(word string) bool {
	lower := strings.ToLower(word)
	return v.english[lower] >= v.malay[lower]
}

// mostlyEnglish reports whether at least four of every five words are used in English as much as in Malay.
func (v vocabulary) mostlyEnglish(text string) bool {
	words := latinWord.FindAllString(text, -1)
	english := 0
	for _, word := range words {
		if v.leansEnglish(word) {
			english++
		}
	}
	return len(words) > 0 && english*5 >= len(words)*4
}
