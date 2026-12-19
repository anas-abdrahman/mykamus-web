package dictionary

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"app/models"
)

func TestSenses(t *testing.T) {
	cases := []struct{ text, want string }{
		{"Buku, Kitab", "Buku, Kitab"},
		{"Buku ,  Kitab,", "Buku, Kitab"},
		{"Library;bookshop", "Library; bookshop"},
		{"To Welcome (Guests, Friends), Greet", "To Welcome (Guests, Friends), Greet"},
		{"God, Deity, god", "God, Deity"},
		{" , ; ", ""},
	}
	for _, c := range cases {
		if got := joinSenses(splitSenses(c.text)); got != c.want {
			t.Errorf("splitSenses(%q) reads %q, want %q", c.text, got, c.want)
		}
	}
	if got := len(splitSenses("To Welcome (Guests, Friends), Greet")[0]); got != 2 {
		t.Errorf("a comma inside brackets splits: %d meanings", got)
	}
}

func TestForms(t *testing.T) {
	got := Forms("طافَ ، جابَ,طافَ")
	if want := []string{"طافَ", "جابَ"}; !slices.Equal(got, want) {
		t.Errorf("got %q", got)
	}
}

func TestContentSurvivesStorage(t *testing.T) {
	content := models.Content{
		Arabic: "بَعَثَ", Form: "أَرْسَلَ، وَجَّهَ", Malay: "Hantar, Utus; Bangkitkan", English: "To Send",
		Examples: []models.Example{},
	}
	stored := Record{Terms: termsOf(1, content)}
	if got := stored.Content(); !reflect.DeepEqual(got, content) {
		t.Errorf("got %+v", got)
	}
}

// contentOf is a seed as the text of an entry.
func contentOf(seed Seed) models.Content {
	record := Record{Terms: seed.terms()}
	return record.Content()
}

// Every word of the shipped dictionary must come out of the tables exactly as it went in.
func TestSeedFile(t *testing.T) {
	seeds, err := readSeeds("../../database/data/dictionary.jsonl.gz")
	if err != nil {
		t.Fatal(err)
	}
	if len(seeds) != 79016 {
		t.Fatalf("%d entries", len(seeds))
	}
	previous := int64(0)
	for _, seed := range seeds {
		if seed.ID <= previous || seed.Arabic == "" {
			t.Fatalf("bad entry after %d: %+v", previous, seed)
		}
		previous = seed.ID

		content := contentOf(seed)
		if tidy := Tidy(content); tidy.Form != content.Form || tidy.Malay != content.Malay || tidy.English != content.English {
			t.Fatalf("entry %d changes when saved again: %+v", seed.ID, content)
		}
	}
}

func TestOfTheDay(t *testing.T) {
	words := sample()
	day := time.Date(2026, 12, 14, 0, 1, 0, 0, malaysia)
	if first, later := words.OfTheDay(day), words.OfTheDay(day.Add(23*time.Hour+58*time.Minute)); first == nil || first != later {
		t.Errorf("the word changes during the day: %v, %v", first, later)
	}
}

// The day starts at midnight in Malaysia. It used to start at 8 in the morning, when it does in UTC.
func TestTheDayStartsAtMidnightInMalaysia(t *testing.T) {
	at := func(day, hour, minute int) uint64 {
		return dayNumber(time.Date(2026, 12, day, hour, minute, 0, 0, malaysia))
	}
	if at(14, 7, 59) != at(14, 8, 1) {
		t.Error("the day changes at 8 in the morning")
	}
	if at(14, 0, 1) != at(14, 23, 59) {
		t.Error("the day changes before midnight")
	}
	if at(14, 23, 59)+1 != at(15, 0, 1) {
		t.Error("the day does not change at midnight")
	}
	// The time zone the server keeps does not matter.
	if at(14, 9, 0) != dayNumber(time.Date(2026, 12, 14, 1, 0, 0, 0, time.UTC)) {
		t.Error("the same moment counts as two days")
	}
}

func TestEnglishHiddenInMalay(t *testing.T) {
	records := []Record{}
	for id := range int64(3) {
		records = append(records, record(id+1, "", models.Content{
			Arabic: "ا", Malay: "Memperingati Hari, Bukti Identiti", English: "Commemoration Of The Day, Evidence Of Identity",
		}))
	}
	records = append(records,
		record(4, "", models.Content{Arabic: "ب", Malay: "Memperingaticommemoration Of"}),
		record(5, "", models.Content{Arabic: "ت", Malay: "Bukti Identiti Evidence Of Identity"}),
		record(6, "", models.Content{Arabic: "ث", Malay: "Bukti Identiti"}),
	)
	words := New(records)

	for id, want := range map[int64]Split{
		4: {Malay: "Memperingati", English: "commemoration Of"},
		5: {Malay: "Bukti Identiti", English: "Evidence Of Identity"},
	} {
		if got, ok := words.Suggestion(words.Find(id)); !ok || got != want {
			t.Errorf("entry %d: %+v (%v), want %+v", id, got, ok, want)
		}
	}
	if got, ok := words.Suggestion(words.Find(6)); ok {
		t.Errorf("Malay taken for English: %+v", got)
	}
}
