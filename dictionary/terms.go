package dictionary

import (
	"slices"
	"strings"
	"unicode"

	"app/models"
)

// How lists are written for people: Arabic forms with the Arabic comma, meanings with "," and senses with ";".
const (
	formSeparator    = "، "
	meaningSeparator = ", "
	senseSeparator   = "; "
)

// Forms splits related Arabic forms written as one text.
func Forms(text string) []string {
	return unique(splitOutside(text, "،,"))
}

// Senses splits meanings written as one text into senses, each a list of words that mean the same. A separator inside
// brackets belongs to the meaning it is in. Extra spaces, empty places and repeats are dropped.
func Senses(text string) [][]string {
	var senses [][]string
	seen := map[string]bool{}

	for _, sense := range splitOutside(text, ";") {
		var meanings []string
		for _, meaning := range splitOutside(sense, ",") {
			if key := strings.ToLower(meaning); !seen[key] {
				seen[key] = true
				meanings = append(meanings, meaning)
			}
		}
		if len(meanings) > 0 {
			senses = append(senses, meanings)
		}
	}
	return senses
}

// JoinSenses writes senses back as one text.
func JoinSenses(senses [][]string) string {
	parts := make([]string, len(senses))
	for i, meanings := range senses {
		parts[i] = strings.Join(meanings, meaningSeparator)
	}
	return strings.Join(parts, senseSeparator)
}

// splitOutside cuts the text at any of the separators that are not inside brackets, and tidies the pieces.
func splitOutside(text, separators string) []string {
	var parts []string
	var part strings.Builder
	depth := 0

	keep := func() {
		if tidy := strings.Join(strings.FieldsFunc(part.String(), unicode.IsSpace), " "); tidy != "" {
			parts = append(parts, tidy)
		}
		part.Reset()
	}

	for _, letter := range text {
		switch {
		case letter == '(' || letter == '[':
			depth++
		case (letter == ')' || letter == ']') && depth > 0:
			depth--
		case depth == 0 && strings.ContainsRune(separators, letter):
			keep()
			continue
		}
		part.WriteRune(letter)
	}
	keep()
	return parts
}

func unique(words []string) []string {
	var kept []string
	for _, word := range words {
		if !slices.Contains(kept, word) {
			kept = append(kept, word)
		}
	}
	return kept
}

// Terms turns the text of an entry into its rows.
func Terms(entryID int64, content models.Content) []models.Term {
	var terms []models.Term
	add := func(language Language, kind models.TermKind, sense, position int, text string) {
		terms = append(terms, models.Term{
			EntryID: entryID, Language: string(language), Kind: kind, Sense: sense, Position: position, Text: text,
		})
	}

	if arabic := strings.TrimSpace(content.Arabic); arabic != "" {
		add(Arabic, models.Headword, 0, 0, arabic)
	}
	for position, form := range Forms(content.Form) {
		add(Arabic, models.Related, 0, position+1, form)
	}
	for position, plural := range Forms(content.Plural) {
		add(Arabic, models.Plural, 0, position, plural)
	}
	for _, list := range []struct {
		language Language
		text     string
	}{{Malay, content.Malay}, {English, content.English}} {
		position := 0
		for sense, meanings := range Senses(list.text) {
			for _, meaning := range meanings {
				add(list.language, models.Meaning, sense, position, meaning)
				position++
			}
		}
	}
	return terms
}

// Tidy writes an entry's text the way it will read once stored: lists with even separators, without repeats or empty
// places.
func Tidy(content models.Content) models.Content {
	content.Arabic = strings.TrimSpace(content.Arabic)
	content.Form = strings.Join(Forms(content.Form), formSeparator)
	content.Malay = JoinSenses(Senses(content.Malay))
	content.English = JoinSenses(Senses(content.English))
	content.WordType = strings.TrimSpace(content.WordType)
	content.Root = strings.TrimSpace(content.Root)
	content.Plural = strings.Join(Forms(content.Plural), formSeparator)

	examples := []models.Example{}
	for _, example := range content.Examples {
		tidy := models.Example{
			Arabic:  strings.TrimSpace(example.Arabic),
			Malay:   strings.TrimSpace(example.Malay),
			English: strings.TrimSpace(example.English),
		}
		if tidy != (models.Example{}) {
			examples = append(examples, tidy)
		}
	}
	content.Examples = examples
	return content
}
