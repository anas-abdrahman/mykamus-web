package dictionary

import (
	"strings"
	"unicode"
)

// IsArabic reports whether the text contains Arabic script.
func IsArabic(text string) bool {
	return strings.ContainsFunc(text, func(r rune) bool { return r >= 0x0600 && r <= 0x06FF })
}

// NormalizeLatin folds Malay and English text for comparing: lower case, no apostrophes, single spaces.
func NormalizeLatin(text string) string {
	folded := strings.Map(func(r rune) rune {
		switch r {
		case '\'', '`', '’', '‘', '´':
			return -1
		}
		return unicode.ToLower(r)
	}, text)

	return strings.Join(strings.Fields(folded), " ")
}

// NormalizeArabic removes harakat and tatweel and folds the letter forms people type interchangeably.
func NormalizeArabic(text string) string {
	folded := strings.Map(func(r rune) rune {
		switch {
		case r >= 0x064B && r <= 0x065F, r == 0x0670, r == 0x0640, r >= 0x06D6 && r <= 0x06ED:
			return -1
		case r == 'أ', r == 'إ', r == 'آ', r == 'ٱ':
			return 'ا'
		case r == 'ى', r == 'ئ':
			return 'ي'
		case r == 'ة':
			return 'ه'
		case r == 'ؤ':
			return 'و'
		}
		return r
	}, text)

	return strings.Join(strings.Fields(folded), " ")
}

// stripArticle drops a leading "ال", unless nothing would be left.
func stripArticle(text string) string {
	if stripped := strings.TrimPrefix(text, "ال"); stripped != "" {
		return stripped
	}
	return text
}
