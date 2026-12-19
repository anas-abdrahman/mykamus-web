package dictionary

import "time"

// A large prime, so that neighbouring days land far apart in the dictionary.
const dayStride = 7919

// malaysia is where the day starts: the word changes at midnight there, not at 8 in the morning. Malaysia keeps no
// summer time, so a fixed offset is exact and needs no time zone database on the server.
var malaysia = time.FixedZone("MYT", 8*60*60)

// OfTheDay picks the word shown on the front page on that day: the same for everyone, with a meaning in both languages.
func (lexicon *Dictionary) OfTheDay(day time.Time) *Entry {
	number := dayNumber(day)
	for attempt := range len(lexicon.entries) {
		entry := lexicon.At(number*dayStride + uint64(attempt))
		if entry.Malay != "" && entry.English != "" && len(entry.record.Terms) > 3 {
			return entry
		}
	}
	return lexicon.At(number)
}

// dayNumber counts the days since 1 January 1970 by the calendar in Malaysia.
func dayNumber(moment time.Time) uint64 {
	year, month, date := moment.In(malaysia).Date()
	return uint64(max(time.Date(year, month, date, 0, 0, 0, 0, time.UTC).Unix(), 0) / (24 * 60 * 60))
}
