package dictionary

import (
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
)

// A phrase (أَلْقَى تَحِيَّةً أو سَلَاماً) is an entry built on words of the dictionary (أَلْقَى، تَحِيَّة، سَلَام). The links
// are made by package phrases and kept in lexicon.phrase_words; here they are held in memory, so a word can show its
// phrases as examples and a search can list a phrase under its word rather than beside it.

// phraseLink is one word a phrase is built on.
type phraseLink struct {
	PhraseEntryID int64
	WordEntryID   int64
}

// readPhrases reads which entries are phrases and the words each is built on. A link a person rejected is left out, and
// so is one the rules made from the spelling alone, where several entries are spelt alike and the meanings did not say
// which the phrase is built on.
func readPhrases(ctx context.Context) (phraseIDs []int64, links []phraseLink, err error) {
	phraseIDs, err = VisibleEntries().WhereEq("entry_kind", models.EntryPhrase).Pluck[int64](ctx, "id")
	if err != nil {
		return nil, nil, fmt.Errorf("read the phrases: %w", err)
	}
	links, err = db.Table(tables.PhraseWords).Select("phrase_entry_id", "word_entry_id").
		WhereGroup(func(shown *db.Query) *db.Query {
			return shown.WhereEq("review_status", models.ReviewVerified).
				OrWhereGroup(func(unchecked *db.Query) *db.Query {
					return unchecked.WhereEq("review_status", models.ReviewUnverified).
						WhereGroup(func(grounded *db.Query) *db.Query {
							return grounded.WhereEq("origin", models.OriginPerson).OrWhereNe("basis", models.BasisSpelling)
						})
				})
		}).
		OrderBy("phrase_entry_id").OrderBy("position").Get[phraseLink](ctx)
	if err != nil {
		return nil, nil, fmt.Errorf("read the words of the phrases: %w", err)
	}
	return phraseIDs, links, nil
}

// withPhrases marks the phrases and links each word to its phrases.
func (d *Dictionary) withPhrases(phraseIDs []int64, links []phraseLink) {
	d.phrasesOf = map[int64][]*Entry{}
	d.wordsOf = map[int64][]*Entry{}
	for _, id := range phraseIDs {
		if entry := d.Find(id); entry != nil {
			entry.Phrase = true
		}
	}
	for _, link := range links {
		phrase, word := d.Find(link.PhraseEntryID), d.Find(link.WordEntryID)
		if phrase == nil || word == nil || !phrase.Phrase {
			continue
		}
		d.phrasesOf[word.ID] = append(d.phrasesOf[word.ID], phrase)
		d.wordsOf[phrase.ID] = append(d.wordsOf[phrase.ID], word)
	}
	// The shortest phrases first: they show a word's use most plainly.
	for id := range d.phrasesOf {
		slices.SortStableFunc(d.phrasesOf[id], func(a, b *Entry) int { return len(a.Arabic) - len(b.Arabic) })
	}
}

// PhrasesOf are the phrases built on a word, shortest first.
func (d *Dictionary) PhrasesOf(id int64) []*Entry { return d.phrasesOf[id] }

// WordsOf are the words a phrase is built on, in the order they are written.
func (d *Dictionary) WordsOf(id int64) []*Entry { return d.wordsOf[id] }

// Grouped is a page of search results in which a phrase whose word was found too is not listed: it is shown under
// that word instead. A phrase none of whose words was found is listed as before. A word written as several entries is
// listed once, as its main entry with its senses numbered.
func (d *Dictionary) Grouped(query string, language Language, offset, limit int) ([]*Entry, int) {
	ranked := d.rank(query, language)
	// Then the words that mean a synonym of it (ketenteraman for keamanan), after all the words that mean it.
	seen := make(map[*Entry]bool, len(ranked))
	for _, entry := range ranked {
		seen[entry] = true
	}
	nearBySynonym, _ := d.bySynonyms(d.Synonyms(query, language), seen)
	ranked = append(ranked, nearBySynonym...)
	found := make(map[int64]bool, len(ranked))
	for _, entry := range ranked {
		found[entry.ID] = true
	}
	listed := make([]*Entry, 0, len(ranked))
	for _, entry := range ranked {
		if entry.Phrase && slices.ContainsFunc(d.wordsOf[entry.ID], func(word *Entry) bool { return found[word.ID] }) {
			continue
		}
		listed = append(listed, entry)
	}
	listed = d.byWord(listed)
	start := min(max(offset, 0), len(listed))
	end := start + min(max(limit, 0), len(listed)-start)
	return listed[start:end], len(listed)
}

// Examples are some phrases of a word for a result card, and how many it has.
type Examples struct {
	Total int      `json:"total"`
	Items []*Entry `json:"items"`
}

// ExamplesOf gives each word of a page of results its first phrases, at most shown each. An Arabic search gives them
// only to the words it names: searching علم shows the phrases of عِلْم, not those of صَرْف, which was found because
// عِلْمُ الصَّرْف is written under it.
func (d *Dictionary) ExamplesOf(entries []*Entry, query string, language Language, shown int) map[int64]Examples {
	examples := map[int64]Examples{}
	for _, entry := range entries {
		if language == Arabic && !entry.writtenAs(query) {
			continue
		}
		if phrases := d.examplePhrases(entry, query, language); len(phrases) > 0 {
			examples[entry.ID] = Examples{Total: len(phrases), Items: phrases[:min(shown, len(phrases))]}
		}
	}
	return examples
}

// headwordParts splits a headword into the ways it is written: its spellings (قَلَعَ، قَلَّعَ) and its past and present
// (كَتَبَ - يَكْتُبُ). What is in brackets is left out.
var headwordParts = regexp.MustCompile(`[،,]|\s-\s|\([^)]*\)|\[[^\]]*\]`)

// writtenAs says whether a search names this entry's own headword, in one of its spellings, with or without the
// article, rather than another form written under it.
func (e *Entry) writtenAs(query string) bool {
	wanted := stripArticle(NormalizeArabic(query))
	if wanted == "" {
		return false
	}
	for _, part := range headwordParts.Split(e.Arabic, -1) {
		written := NormalizeArabic(part)
		if written == "" {
			continue
		}
		if stripArticle(written) == wanted || stripArticle(strings.Fields(written)[0]) == wanted {
			return true
		}
	}
	return false
}

// examplePhrases are the phrases a result card shows: those of the sense the search met before the word's others, and
// of a Malay or English search, those whose meaning says what was searched first ("Dengan suara lantang" for suara).
func (d *Dictionary) examplePhrases(entry *Entry, query string, language Language) []*Entry {
	// A copy: the dictionary's own lists are shared by every request.
	phrases := slices.Clone(d.phrasesOfWord(entry))
	if senses := d.sensesOf[entry.ID]; len(senses) > 1 {
		nearest, best := senses[0], -1
		for _, sense := range senses {
			if score := d.relevanceOf(sense, query, language); score > best {
				nearest, best = sense, score
			}
		}
		own := d.phrasesOf[nearest.ID]
		phrases = append(slices.Clone(own), slices.DeleteFunc(slices.Clone(phrases), func(phrase *Entry) bool {
			return slices.Contains(own, phrase)
		})...)
	}
	if language != Arabic {
		searched := NormalizeLatin(query)
		saying := func(phrase *Entry) int {
			if strings.Contains(phrase.searchText(language), searched) {
				return 0
			}
			return 1
		}
		slices.SortStableFunc(phrases, func(a, b *Entry) int { return saying(a) - saying(b) })
	}
	return phrases
}
