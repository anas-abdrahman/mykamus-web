package arabic

// IsWrittenMark reports whether the character is written on a letter or between letters rather than being one: a
// diacritic (a mark, maddah, hamza above, the dagger alif …) or the tatweel. Unicode counts the marks as no script of
// their own, so a word is not split at them.
func IsWrittenMark(character rune) bool { return IsDiacritic(character) || character == Tatweel }

// IsIgnorable reports whether the character says nothing of which word it is, when two spellings are compared: a
// written mark, or one of the signs the Quran writes for its reciters.
func IsIgnorable(character rune) bool { return IsWrittenMark(character) || IsQuranicMark(character) }

// WritesHamza reports whether the letter writes a hamza: the hamza on its own or on any seat, and alif madda, which is
// a hamza and an alif.
func WritesHamza(character rune) bool { return IsHamza(character) || character == AlifMadda }
