package dictionary

import "app/models"

// Detail is what a word's own page shows beyond the plain entry.
type Detail struct {
	Forms    []string         `json:"forms"`
	Malay    [][]string       `json:"malay_senses"`
	English  [][]string       `json:"english_senses"`
	WordType string           `json:"word_type"`
	Root     string           `json:"root"`
	Plural   string           `json:"plural"`
	Examples []models.Example `json:"examples"`
}

// Detail describes an entry of this dictionary.
func (lexicon *Dictionary) Detail(entry *Entry) Detail {
	content := entry.record.Content()

	detail := Detail{
		Forms:    Forms(content.Form),
		Malay:    entry.record.senses(Malay),
		English:  entry.record.senses(English),
		WordType: content.WordType,
		Root:     content.Root,
		Plural:   content.Plural,
		Examples: content.Examples,
	}
	// Empty lists, not null, for the page.
	if detail.Forms == nil {
		detail.Forms = []string{}
	}
	if detail.Malay == nil {
		detail.Malay = [][]string{}
	}
	if detail.English == nil {
		detail.English = [][]string{}
	}
	return detail
}
