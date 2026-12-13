package dictionary

import "time"

// A large prime, so that neighbouring days land far apart in the dictionary.
const dayStride = 7919

// OfTheDay picks the word shown on the front page on that day: the same for everyone, with a meaning in both languages.
func (d *Dictionary) OfTheDay(day time.Time) *Entry {
	number := uint64(max(day.Unix(), 0) / (24 * 60 * 60))
	for attempt := range len(d.entries) {
		entry := d.At(number*dayStride + uint64(attempt))
		if entry.Malay != "" && entry.English != "" && len(entry.record.Terms) > 3 {
			return entry
		}
	}
	return d.At(number)
}
