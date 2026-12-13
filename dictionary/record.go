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
	Examples []models.EntryExample
}

// Content writes the record the way a person reads and edits it.
func (r *Record) Content() models.Content {
	content := models.Content{
		WordType: r.Entry.WordType,
		Root:     r.Entry.Root,
		Plural:   r.Entry.Plural,
		Hidden:   r.Entry.Hidden,
		Examples: []models.Example{},
	}
	var forms []string
	for _, term := range r.Terms {
		switch {
		case term.Kind == models.Headword:
			content.Arabic = term.Text
		case term.Kind == models.Related:
			forms = append(forms, term.Text)
		}
	}
	content.Form = strings.Join(forms, formSeparator)
	content.Malay = JoinSenses(r.senses(Malay))
	content.English = JoinSenses(r.senses(English))

	for _, example := range r.Examples {
		content.Examples = append(content.Examples, models.Example{
			Arabic: example.Arabic, Malay: example.Malay, English: example.English,
		})
	}
	return content
}

// senses groups the meanings of one language.
func (r *Record) senses(language Language) [][]string {
	var senses [][]string
	current := -1
	for _, term := range r.Terms {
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
