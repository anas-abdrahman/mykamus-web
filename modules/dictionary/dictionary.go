// Package dictionary holds the words visitors see and searches them.
package dictionary

import (
	"cmp"
	"slices"
	"sync"
)

// Dictionary is an unchanging set of entries, ordered by id and held in memory for fast ranked search.
type Dictionary struct {
	entries []Entry

	// What looks wrong, and the words used to tell Malay from English; worked out when first asked for.
	checking sync.Once
	problems map[Problem][]*Entry
	words    vocabulary

	// The phrases built on each word, and the words of each phrase.
	phrasesOf, wordsOf map[int64][]*Entry
	// sensesOf are the senses of each word written as several entries, by its main entry; mainOf the main entry of
	// each sense, and copyOf the entry kept in place of each hidden copy.
	sensesOf       map[int64][]*Entry
	mainOf, copyOf map[int64]int64

	// meanings are the roots of the Malay and English meanings, and the entries that use each.
	meanings map[Language]*meaningIndex
	// arabicUse is, for each Arabic word without marks, how many entries write it in each of its spellings: how much
	// the dictionary uses it.
	arabicUse map[string][]usedSpelling
	// synonymGraphs are the meanings the dictionary gives together, built when first asked for.
	synonymsOnce  sync.Once
	synonymGraphs map[Language]*synonymGraph

	// arabicRankings and synonymAnswers are the answers to the latest searches.
	arabicRankings searchCache[string, []*Entry]
	synonymAnswers searchCache[synonymQuery, []Synonym]
}

// New builds a dictionary from records ordered by id.
func New(records []Record) *Dictionary {
	entries := make([]Entry, len(records))
	for index, record := range records {
		content := record.Content()
		entries[index] = Entry{
			ID:             record.Entry.ID,
			Arabic:         content.Arabic,
			Form:           content.Form,
			Malay:          content.Malay,
			English:        content.English,
			Slug:           slug(record.Entry.ID, content.Malay, content.English),
			record:         record,
			searchArabic:   NormalizeArabic(record.Entry.Spelling) + " " + NormalizeArabic(content.Arabic),
			searchHeadword: arabicText(content.Arabic),
			searchForms:    arabicText(record.Entry.Spelling + " " + content.Form),
			searchMalay:    normalizeLatin(content.Malay),
			searchEnglish:  normalizeLatin(content.English),
		}
	}
	lexicon := &Dictionary{entries: entries}
	lexicon.buildMeaningIndexes()
	lexicon.arabicUse = countArabicUse(entries)
	return lexicon
}

// Len is the number of entries.
func (lexicon *Dictionary) Len() int { return len(lexicon.entries) }

// Find returns the entry with the id, or nil.
func (lexicon *Dictionary) Find(id int64) *Entry {
	index, found := slices.BinarySearchFunc(lexicon.entries, id, func(entry Entry, id int64) int {
		return cmp.Compare(entry.ID, id)
	})
	if !found {
		return nil
	}
	return &lexicon.entries[index]
}

// At returns the entry at a position; any number is wrapped into range.
func (lexicon *Dictionary) At(position uint64) *Entry {
	if len(lexicon.entries) == 0 {
		return nil
	}
	return &lexicon.entries[position%uint64(len(lexicon.entries))]
}

// Slugs returns the page addresses of a run of entries, for the sitemap. A sense other than a word's first is left
// out: its page points search engines at the first.
func (lexicon *Dictionary) Slugs(start, count int) []string {
	start = min(start, len(lexicon.entries))
	end := min(start+count, len(lexicon.entries))

	slugs := make([]string, 0, end-start)
	for index := range lexicon.entries[start:end] {
		entry := &lexicon.entries[start+index]
		if lexicon.MainOf(entry) != entry {
			continue
		}
		slugs = append(slugs, entry.Slug)
	}
	return slugs
}
