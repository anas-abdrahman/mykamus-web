package dictionary

import (
	"slices"
	"strings"
)

// Search returns one page of results, best matches first, and the total number of matches. The language is the one the
// query is written in: Arabic, or the Malay or English the meanings are searched in.
func (lexicon *Dictionary) Search(query string, language Language, offset, limit int) ([]*Entry, int) {
	ranked := lexicon.rank(query, language)
	start := min(max(offset, 0), len(ranked))
	end := start + min(max(limit, 0), len(ranked)-start)

	// The page can not be grown into the ranking, which an Arabic search shares between requests.
	return ranked[start:end:end], len(ranked)
}

// Suggest returns up to limit distinct headwords for the autocomplete list, in the order of the search, and none for a
// limit of zero or less. A Malay or English suggestion starts with what was typed, as the reader is still typing it.
func (lexicon *Dictionary) Suggest(query string, language Language, limit int) []string {
	suggestions := []string{}
	if limit <= 0 {
		return suggestions
	}
	typed := normalizeLatin(query)

	seen := map[string]bool{}
	for _, entry := range lexicon.rank(query, language) {
		word := entry.Text(language)
		if language != Arabic {
			word = firstMeaning(word)
			if !strings.HasPrefix(normalizeLatin(word), typed) {
				continue
			}
		}
		if key := strings.ToLower(word); word != "" && !seen[key] {
			seen[key] = true
			suggestions = append(suggestions, word)
		}
		if len(suggestions) >= limit {
			break
		}
	}
	return suggestions
}

// rank lists the entries a search meets, best first. The list of an Arabic search is shared: it must not be changed.
func (lexicon *Dictionary) rank(query string, language Language) []*Entry {
	if language == Arabic {
		return lexicon.arabicRankings.answer(query, func() []*Entry { return lexicon.rankArabic(query) })
	}
	needle := normalizeLatin(query)
	if needle == "" {
		return []*Entry{}
	}

	var found []*Entry
	seen := map[*Entry]bool{}
	for index := range lexicon.entries {
		entry := &lexicon.entries[index]
		if strings.Contains(entry.searchText(language), needle) {
			found = append(found, entry)
			seen[entry] = true
		}
	}
	// Words built on the same root: tulis finds "Menulis".
	for _, entry := range lexicon.byRoots(needle, language) {
		if !seen[entry] {
			found = append(found, entry)
			seen[entry] = true
		}
	}
	return lexicon.byRelevance(found, query, language)
}

// arabicHit is an entry an Arabic search met, and how.
type arabicHit struct {
	tier  arabicTier
	entry *Entry
}

// rankArabic ranks the entries an Arabic search meets. An entry met only by its other forms and synonyms (شَوْكَة, which
// lists بَأْس) is listed only when no headword was met, and one met only inside a word (سلام in إسلامية) only when
// nothing else was.
func (lexicon *Dictionary) rankArabic(query string) []*Entry {
	needle := newArabicNeedle(query)
	if needle.text == "" {
		return []*Entry{}
	}
	var hits []arabicHit
	metOutsideWord, metByHeadword := false, false
	typed := strings.TrimSpace(query)
	searched := markedLetters(typed)
	withVowels := hasVowels(searched) && !strings.Contains(typed, " ")
	for index := range lexicon.entries {
		entry := &lexicon.entries[index]
		if tier, ok := arabicMatch(entry, needle); ok {
			if withVowels && tier < insideWord && !needle.marksAgree(searched, entry) {
				continue
			}
			hits = append(hits, arabicHit{tier, entry})
			metOutsideWord = metOutsideWord || tier < insideWord
			metByHeadword = metByHeadword || tier < formsTier
		}
	}
	switch {
	case metByHeadword:
		hits = slices.DeleteFunc(hits, func(hit arabicHit) bool { return hit.tier >= formsTier })
	case metOutsideWord:
		hits = slices.DeleteFunc(hits, func(hit arabicHit) bool { return hit.tier == insideWord })
	}
	entries := make([]*Entry, len(hits))
	for index, hit := range hits {
		entries[index] = hit.entry
	}
	return lexicon.byRelevance(entries, query, Arabic)
}
