package dictionary

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
	"app/modules/linguistics/arabic"
)

// phraseLink is one word a phrase is built on. A phrase (أَلْقَى تَحِيَّةً أو سَلَاماً) is an entry built on words of the
// dictionary (أَلْقَى، تَحِيَّة، سَلَام). Package phrases makes the links and keeps them in the table tables.PhraseWords;
// here they are held in memory, so a word can show its phrases as examples and a search can list a phrase under its
// word rather than beside it.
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
func (lexicon *Dictionary) withPhrases(phraseIDs []int64, links []phraseLink) {
	lexicon.phrasesOf = map[int64][]*Entry{}
	lexicon.wordsOf = map[int64][]*Entry{}
	for _, id := range phraseIDs {
		if entry := lexicon.Find(id); entry != nil {
			entry.Phrase = true
		}
	}
	for _, link := range links {
		phrase, word := lexicon.Find(link.PhraseEntryID), lexicon.Find(link.WordEntryID)
		if phrase == nil || word == nil || !phrase.Phrase {
			continue
		}
		lexicon.phrasesOf[word.ID] = append(lexicon.phrasesOf[word.ID], phrase)
		lexicon.wordsOf[phrase.ID] = append(lexicon.wordsOf[phrase.ID], word)
	}
	for id := range lexicon.phrasesOf {
		shortestFirst(lexicon.phrasesOf[id])
	}
}

// shortestFirst orders phrases with the shortest first: they show a word's use most plainly.
func shortestFirst(phrases []*Entry) {
	slices.SortStableFunc(phrases, func(first, second *Entry) int { return cmp.Compare(len(first.Arabic), len(second.Arabic)) })
}

// PhrasesOf are the phrases built on a word, shortest first.
func (lexicon *Dictionary) PhrasesOf(id int64) []*Entry { return lexicon.phrasesOf[id] }

// WordsOf are the words a phrase is built on, in the order they are written.
func (lexicon *Dictionary) WordsOf(id int64) []*Entry { return lexicon.wordsOf[id] }

// Grouped is a page of search results in which a phrase whose word was found too is not listed: it is shown under
// that word instead. A phrase none of whose words was found is listed as before. A word written as several entries is
// listed once, as its main entry with its senses numbered.
func (lexicon *Dictionary) Grouped(query string, language Language, offset, limit int) ([]*Entry, int) {
	ranked := lexicon.rank(query, language)
	// Then the words that mean a synonym of it (ketenteraman for keamanan), after all the words that mean it.
	seen := make(map[*Entry]bool, len(ranked))
	for _, entry := range ranked {
		seen[entry] = true
	}
	nearBySynonym, _ := lexicon.bySynonyms(lexicon.Synonyms(query, language), seen)
	ranked = slices.Concat(ranked, nearBySynonym)
	found := make(map[int64]bool, len(ranked))
	for _, entry := range ranked {
		found[entry.ID] = true
	}
	listed := make([]*Entry, 0, len(ranked))
	for _, entry := range ranked {
		if entry.Phrase && slices.ContainsFunc(lexicon.wordsOf[entry.ID], func(word *Entry) bool { return found[word.ID] }) {
			continue
		}
		listed = append(listed, entry)
	}
	listed = lexicon.byWord(listed)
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
func (lexicon *Dictionary) ExamplesOf(entries []*Entry, query string, language Language, shown int) map[int64]Examples {
	examples := map[int64]Examples{}
	for _, entry := range entries {
		if language == Arabic && !entry.writtenAs(query) {
			continue
		}
		if phrases := lexicon.examplePhrases(entry, query, language); len(phrases) > 0 {
			examples[entry.ID] = Examples{Total: len(phrases), Items: phrases[:min(shown, len(phrases))]}
		}
	}
	return examples
}

// headwordSeparators split a headword into the ways it is written: its spellings (قَلَعَ، قَلَّعَ) and its past and present
// (كَتَبَ - يَكْتُبُ). What is in brackets is left out.
var headwordSeparators = regexp.MustCompile(`[` + string(arabic.Comma) + `,]|\s-\s|` + bracketedNote.String())

// headwordSpellings are the ways a headword is written, as compared: without marks, notes in brackets or of the plural.
func headwordSpellings(headword string) []string {
	spellings := []string{}
	for _, part := range headwordSeparators.Split(pluralAfter.ReplaceAllString(headword, ""), -1) {
		if written := NormalizeArabic(part); written != "" {
			spellings = append(spellings, written)
		}
	}
	return spellings
}

// fewestLettersAfterArticle is how many letters a word keeps when its article is taken off: a word of one letter and
// the article is not an article and a word (الا).
const fewestLettersAfterArticle = 2

// HeadwordWords are the words a headword is written as, as compared: each spelling, the past before its present,
// without a note of the plural, and without the article when it leaves a word (الشَّمْس is شَمْس).
func HeadwordWords(headword string) []string {
	words := headwordSpellings(headword)
	for index, spelling := range words {
		if rest, found := strings.CutPrefix(spelling, definiteArticle); found && len([]rune(rest)) >= fewestLettersAfterArticle {
			words[index] = rest
		}
	}
	return words
}

// writtenAs says whether a search names this entry's own headword, in one of its spellings, with or without the
// article, rather than another form written under it.
func (entry *Entry) writtenAs(query string) bool {
	wanted := stripArticle(NormalizeArabic(query))
	if wanted == "" {
		return false
	}
	for _, written := range headwordSpellings(entry.Arabic) {
		if stripArticle(written) == wanted || stripArticle(strings.Fields(written)[0]) == wanted {
			return true
		}
	}
	return false
}

// examplePhrases are the phrases a result card shows: those of the sense the search met before the word's others, and
// of a Malay or English search, those whose meaning says what was searched first ("Dengan suara lantang" for suara).
func (lexicon *Dictionary) examplePhrases(entry *Entry, query string, language Language) []*Entry {
	// A copy: the dictionary's own lists are shared by every request.
	phrases := slices.Clone(lexicon.phrasesOfWord(entry))
	if senses := lexicon.sensesOf[entry.ID]; len(senses) > 1 {
		nearest, best := senses[0], -1
		for _, sense := range senses {
			if score := lexicon.relevanceOf(sense, query, language); score > best {
				nearest, best = sense, score
			}
		}
		ofNearest := lexicon.phrasesOf[nearest.ID]
		phrases = append(slices.Clone(ofNearest), slices.DeleteFunc(slices.Clone(phrases), func(phrase *Entry) bool {
			return slices.Contains(ofNearest, phrase)
		})...)
	}
	if language != Arabic {
		searched := normalizeLatin(query)
		saying := func(phrase *Entry) int {
			if strings.Contains(phrase.searchText(language), searched) {
				return 0
			}
			return 1
		}
		slices.SortStableFunc(phrases, func(first, second *Entry) int { return cmp.Compare(saying(first), saying(second)) })
	}
	return phrases
}
