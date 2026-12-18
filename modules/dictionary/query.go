package dictionary

import (
	"strconv"
	"strings"
)

// ChosenLanguage is Arabic for Arabic script, otherwise what was asked for, otherwise Malay.
func ChosenLanguage(query, requested string) Language {
	if IsArabic(query) {
		return Arabic
	}
	if language, ok := ParseLanguage(requested); ok {
		return language
	}
	return Malay
}

// LanguageOf is the language of a search whose language was not given: Arabic for Arabic script, otherwise Malay,
// unless the words are found only among the English meanings.
func (d *Dictionary) LanguageOf(query string) Language {
	if IsArabic(query) {
		return Arabic
	}
	if _, inMalay := d.Search(query, Malay, 0, 0); inMalay == 0 {
		if _, inEnglish := d.Search(query, English, 0, 0); inEnglish > 0 {
			return English
		}
	}
	return Malay
}

// Number reads a non-negative whole number, such as an id in an address.
func Number(text string) (int64, bool) {
	value, err := strconv.ParseInt(text, 10, 64)
	return value, err == nil && value >= 0
}

// BySlug returns the entry of an address such as "41204-buku", or nil.
func (d *Dictionary) BySlug(slug string) *Entry {
	number, _, _ := strings.Cut(slug, "-")
	id, ok := Number(number)
	if !ok {
		return nil
	}
	return d.Find(id)
}
