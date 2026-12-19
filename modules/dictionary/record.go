package dictionary

import (
	"strings"

	"app/models"
)

// Record is an entry with everything that belongs to it, as stored.
type Record struct {
	Entry models.Entry
	// Terms are in the order of their position within each language.
	Terms    []models.Term
	Examples []models.Example
}

// Content writes the record the way a person reads and edits it.
func (record *Record) Content() models.Content {
	content := models.Content{
		WordType: record.Entry.WordType,
		Root:     record.Entry.Root,
		Hidden:   record.Entry.Hidden,
		Examples: []models.Example{},
	}
	var forms, plurals []string
	for _, term := range record.Terms {
		switch {
		case term.Kind == models.Headword:
			content.Arabic = term.Text
		case term.Kind == models.Related:
			forms = append(forms, term.Text)
		case term.Kind == models.Plural:
			plurals = append(plurals, term.Text)
		}
	}
	content.Form = strings.Join(forms, formSeparator)
	content.Plural = strings.Join(plurals, formSeparator)
	content.Malay = joinSenses(record.senses(Malay))
	content.English = joinSenses(record.senses(English))

	content.Examples = append(content.Examples, record.Examples...)
	return content
}

// senses groups the meanings of one language.
func (record *Record) senses(language Language) [][]string {
	var senses [][]string
	current := -1
	for _, term := range record.Terms {
		if term.Language != string(language) || term.Kind != models.Meaning {
			continue
		}
		if term.Sense != current {
			current = term.Sense
			senses = append(senses, nil)
		}
		senses[len(senses)-1] = append(senses[len(senses)-1], term.Text)
	}
	return senses
}
