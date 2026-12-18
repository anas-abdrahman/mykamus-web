// Package dictionary holds the words visitors see and searches them.
package dictionary

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"app/models"
)

// Language is the language of a search.
type Language = models.Language

// The languages of the dictionary, by their short names in this package.
const (
	Arabic  = models.LanguageArabic
	Malay   = models.LanguageMalay
	English = models.LanguageEnglish
)

// translatedLanguages are the languages the Arabic is explained in.
var translatedLanguages = []Language{Malay, English}

// ParseLanguage accepts "ar", "ms" or "en".
func ParseLanguage(code string) (Language, bool) {
	switch language := Language(code); language {
	case Arabic, Malay, English:
		return language, true
	}
	return "", false
}

// Entry is one word as visitors and apps get it.
type Entry struct {
	ID      int64  `json:"id"`
	Arabic  string `json:"arabic"`
	Form    string `json:"form"`
	Malay   string `json:"malay"`
	English string `json:"english"`
	Slug    string `json:"slug"`
	// Phrase says the entry is a phrase built on words of the dictionary, not a word.
	Phrase bool `json:"phrase,omitempty"`
	// Senses are, on the main entry of a word written as several entries, all its senses in order; SenseNumber is the
	// entry's own number among them.
	Senses      []Sense `json:"senses,omitempty"`
	SenseNumber int     `json:"sense,omitempty"`

	record                                   Record
	searchArabic, searchMalay, searchEnglish string
	// searchHeadword and searchForms are the headword, and the spelling with the other forms, as an Arabic search
	// compares them (arabicText).
	searchHeadword, searchForms string
}

// Text is the entry's words in one language.
func (e *Entry) Text(language Language) string {
	switch language {
	case Arabic:
		return e.Arabic
	case Malay:
		return e.Malay
	}
	return e.English
}

// Title is the Arabic word with its related form.
func (e *Entry) Title() string {
	if e.Form == "" {
		return e.Arabic
	}
	return e.Arabic + " : " + e.Form
}

func (e *Entry) searchText(language Language) string {
	switch language {
	case Arabic:
		return e.searchArabic
	case Malay:
		return e.searchMalay
	}
	return e.searchEnglish
}

// Dictionary is an unchanging set of entries, ordered by id and held in memory for fast ranked search.
type Dictionary struct {
	entries []Entry

	// Which entries share a meaning; built when first asked for.
	linking sync.Once
	links   map[string][]int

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
}

// New builds a dictionary from records ordered by id.
func New(records []Record) *Dictionary {
	entries := make([]Entry, len(records))
	for i, record := range records {
		content := record.Content()
		entries[i] = Entry{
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
			searchMalay:    NormalizeLatin(content.Malay),
			searchEnglish:  NormalizeLatin(content.English),
		}
	}
	words := &Dictionary{entries: entries}
	words.buildMeaningIndexes()
	words.arabicUse = countArabicUse(entries)
	return words
}

// Len is the number of entries.
func (d *Dictionary) Len() int { return len(d.entries) }

// Find returns the entry with the id, or nil.
func (d *Dictionary) Find(id int64) *Entry {
	index, found := slices.BinarySearchFunc(d.entries, id, func(e Entry, id int64) int { return cmp.Compare(e.ID, id) })
	if !found {
		return nil
	}
	return &d.entries[index]
}

// At returns the entry at a position; any number is wrapped into range.
func (d *Dictionary) At(position uint64) *Entry {
	if len(d.entries) == 0 {
		return nil
	}
	return &d.entries[position%uint64(len(d.entries))]
}

// Slugs returns the page addresses of a run of entries, for the sitemap. A sense other than a word's first is left
// out: its page points search engines at the first.
func (d *Dictionary) Slugs(start, count int) []string {
	start = min(start, len(d.entries))
	end := min(start+count, len(d.entries))

	slugs := make([]string, 0, end-start)
	for index := range d.entries[start:end] {
		entry := &d.entries[start+index]
		if d.MainOf(entry) != entry {
			continue
		}
		slugs = append(slugs, entry.Slug)
	}
	return slugs
}

// Search returns one page of results, best matches first, and the total number of matches.
func (d *Dictionary) Search(query string, language Language, offset, limit int) ([]*Entry, int) {
	ranked := d.rank(query, language)
	start := min(max(offset, 0), len(ranked))
	end := start + min(max(limit, 0), len(ranked)-start)

	return ranked[start:end], len(ranked)
}

// Suggest returns distinct headwords for the autocomplete list.
// A Malay or English suggestion starts with what was typed, as the reader is still typing it.
func (d *Dictionary) Suggest(query string, language Language, limit int) []string {
	ranked := d.rank(query, language)
	typed := NormalizeLatin(query)

	seen := map[string]bool{}
	words := []string{}
	for _, entry := range ranked {
		word := entry.Text(language)
		if language != Arabic {
			word = firstMeaning(word)
			if !strings.HasPrefix(NormalizeLatin(word), typed) {
				continue
			}
		}
		if key := strings.ToLower(word); word != "" && !seen[key] {
			seen[key] = true
			words = append(words, word)
		}
		if len(words) == limit {
			break
		}
	}
	return words
}

// DidYouMean returns words spelled almost like the text. Only Malay and English have Latin spelling to compare.
func (d *Dictionary) DidYouMean(query string, language Language, limit int) []string {
	words := []string{}
	if language == Arabic {
		return words
	}

	needle := NormalizeLatin(query)
	length := utf8.RuneCountInString(needle)
	var allowed int
	switch {
	case length <= 2:
		return words
	case length <= 4:
		allowed = 1
	case length <= 8:
		allowed = 2
	default:
		allowed = 3
	}

	type near struct {
		distance int
		word     string
	}
	var best []near
	seen := map[string]bool{}

	for i := range d.entries {
		for _, part := range splitMeanings(d.entries[i].Text(language)) {
			word := strings.TrimSpace(part)
			folded := NormalizeLatin(word)

			difference := utf8.RuneCountInString(folded) - length
			if difference > allowed || difference < -allowed || folded == needle || seen[folded] {
				continue
			}
			seen[folded] = true

			if distance, ok := editDistance(needle, folded, allowed); ok {
				best = append(best, near{distance, word})
			}
		}
	}

	slices.SortStableFunc(best, func(a, b near) int {
		return cmp.Or(cmp.Compare(a.distance, b.distance), cmp.Compare(len(a.word), len(b.word)))
	})
	for _, found := range best[:min(limit, len(best))] {
		words = append(words, found.word)
	}
	return words
}

func (d *Dictionary) rank(query string, language Language) []*Entry {
	if language == Arabic {
		return d.rankArabic(query)
	}
	needle := NormalizeLatin(query)
	if needle == "" {
		return []*Entry{}
	}

	var found []*Entry
	seen := map[*Entry]bool{}
	for i := range d.entries {
		entry := &d.entries[i]
		if _, ok := matchTier(entry.searchText(language), needle, language); ok {
			found = append(found, entry)
			seen[entry] = true
		}
	}
	// Words built on the same root: tulis finds "Menulis".
	for _, entry := range d.byRoots(needle, language) {
		if !seen[entry] {
			found = append(found, entry)
			seen[entry] = true
		}
	}
	return d.byRelevance(found, query, language)
}

// rankArabic ranks the entries an Arabic search meets. An entry met only by its other forms and synonyms (شَوْكَة, which
// lists بَأْس) is listed only when no headword was met, and one met only inside a word (سلام in إسلامية) only when
// nothing else was.
func (d *Dictionary) rankArabic(query string) []*Entry {
	needle := newArabicNeedle(query)
	if needle.text == "" {
		return []*Entry{}
	}
	type hit struct {
		tier, length int
		entry        *Entry
	}
	var hits []hit
	better, byHeadword := false, false
	searched := markedLetters(strings.TrimSpace(query))
	withVowels := hasVowels(searched) && !strings.Contains(strings.TrimSpace(query), " ")
	for index := range d.entries {
		entry := &d.entries[index]
		if tier, ok := arabicMatch(entry, needle); ok {
			if withVowels && tier < insideWord && !needle.marksAgree(searched, entry) {
				continue
			}
			hits = append(hits, hit{tier, len(entry.searchHeadword), entry})
			better = better || tier < insideWord
			byHeadword = byHeadword || tier < formsTier
		}
	}
	switch {
	case byHeadword:
		hits = slices.DeleteFunc(hits, func(found hit) bool { return found.tier >= formsTier })
	case better:
		hits = slices.DeleteFunc(hits, func(found hit) bool { return found.tier == insideWord })
	}
	entries := make([]*Entry, len(hits))
	for index, found := range hits {
		entries[index] = found.entry
	}
	return d.byRelevance(entries, query, Arabic)
}

// matchTier ranks a match: 0 exact, 1 a whole meaning equals it, 2 starts with it, 3 a word starts with it, 4 contains it.
func matchTier(haystack, needle string, language Language) (int, bool) {
	if !strings.Contains(haystack, needle) {
		return 0, false
	}

	switch {
	case haystack == needle:
		return 0, true
	case slices.ContainsFunc(splitMeanings(haystack), func(part string) bool { return strings.TrimSpace(part) == needle }):
		return 1, true
	case strings.HasPrefix(haystack, needle):
		return 2, true
	case slices.ContainsFunc(strings.FieldsFunc(haystack, isWordBreak), func(word string) bool {
		return strings.HasPrefix(word, needle)
	}):
		return 3, true
	}
	return 4, true
}

func isWordBreak(r rune) bool { return strings.ContainsRune(" ,;()/-", r) }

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

func splitMeanings(text string) []string {
	return strings.Split(strings.ReplaceAll(text, ";", ","), ",")
}

func firstMeaning(text string) string {
	return strings.TrimSpace(splitMeanings(text)[0])
}

// slug is the readable part of a word's address, such as "41204-buku".
func slug(id int64, malay, english string) string {
	source := malay
	if strings.TrimSpace(source) == "" {
		source = english
	}

	words := strings.Join(strings.FieldsFunc(strings.ToLower(firstMeaning(source)), func(r rune) bool {
		return (r < 'a' || r > 'z') && (r < '0' || r > '9')
	}), "-")
	words = words[:min(len(words), 60)]

	number := strconv.FormatInt(id, 10)
	if words == "" {
		return number
	}
	return number + "-" + words
}
