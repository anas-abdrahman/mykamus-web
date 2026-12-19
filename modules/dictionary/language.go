package dictionary

import "app/models"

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

// otherTranslation is the other of the two languages the Arabic is explained in: English for Malay, Malay for any
// other.
func otherTranslation(language Language) Language {
	if language == English {
		return Malay
	}
	return English
}
