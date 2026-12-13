package dictionary

import (
	"cmp"
	"slices"
	"strings"

	"app/models"
)

// Detail is what a word's own page shows beyond the plain entry.
type Detail struct {
	Forms    []string         `json:"forms"`
	Malay    [][]string       `json:"malay_senses"`
	English  [][]string       `json:"english_senses"`
	WordType string           `json:"word_type"`
	Root     string           `json:"root"`
	Plural   string           `json:"plural"`
	Examples []models.Example `json:"examples"`
	// Similar are other words that share a meaning, closest first.
	Similar []*Entry `json:"similar"`
}

// Detail describes an entry of this dictionary.
func (d *Dictionary) Detail(entry *Entry) Detail {
	content := entry.record.Content()

	detail := Detail{
		Forms:    Forms(content.Form),
		Malay:    entry.record.senses(Malay),
		English:  entry.record.senses(English),
		WordType: content.WordType,
		Root:     content.Root,
		Plural:   content.Plural,
		Examples: content.Examples,
		Similar:  d.similar(entry, mostSimilar),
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

const (
	mostSimilar = 8
	// A meaning shared by more entries than this says too little about any of them.
	commonMeaning = 60
)

// similar finds words sharing a meaning with the entry, the more shared the closer.
func (d *Dictionary) similar(entry *Entry, limit int) []*Entry {
	d.linking.Do(d.link)

	shared := map[int]int{}
	for _, key := range meaningKeys(&entry.record) {
		if positions := d.links[key]; len(positions) <= commonMeaning {
			for _, position := range positions {
				if d.entries[position].ID != entry.ID {
					shared[position]++
				}
			}
		}
	}

	found := make([]int, 0, len(shared))
	for position := range shared {
		found = append(found, position)
	}
	slices.SortFunc(found, func(a, b int) int {
		return cmp.Or(cmp.Compare(shared[b], shared[a]), cmp.Compare(a, b))
	})

	similar := make([]*Entry, 0, min(limit, len(found)))
	for _, position := range found[:min(limit, len(found))] {
		similar = append(similar, &d.entries[position])
	}
	return similar
}

func (d *Dictionary) link() {
	d.links = map[string][]int{}
	for position := range d.entries {
		for _, key := range meaningKeys(&d.entries[position].record) {
			d.links[key] = append(d.links[key], position)
		}
	}
}

// meaningKeys are the Malay and English meanings of a record, folded for comparing.
func meaningKeys(record *Record) []string {
	var keys []string
	for _, term := range record.Terms {
		if term.Kind != models.Meaning {
			continue
		}
		key := term.Language + ":" + strings.TrimRight(NormalizeLatin(term.Text), "!.? ")
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
		}
	}
	return keys
}
