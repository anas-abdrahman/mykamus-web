package babguess

import (
	"math"
	"strings"
	"testing"

	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/sarf"
)

// known reads headwords that give their present as examples to learn from.
func known(t *testing.T, headwords ...string) []Example {
	t.Helper()
	examples := []Example{}
	for _, headword := range headwords {
		verb, err := sarf.Parse(headword)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		examples = append(examples, Example{verb, strings.Split(headword, " - ")[0]})
	}
	return examples
}

var teaching = []string{
	"كَتَبَ - يَكْتُبُ", "نَصَرَ - يَنْصُرُ", "قَتَلَ - يَقْتُلُ", "خَرَجَ - يَخْرُجُ", "دَخَلَ - يَدْخُلُ", "سَكَنَ - يَسْكُنُ",
	"ضَرَبَ - يَضْرِبُ", "جَلَسَ - يَجْلِسُ", "فَتَحَ - يَفْتَحُ", "ذَهَبَ - يَذْهَبُ", "عَلِمَ - يَعْلَمُ",
	"قَالَ - يَقُولُ", "بَاعَ - يَبِيعُ", "دَعَا - يَدْعُو", "رَمَى - يَرْمِي", "مَدَّ - يَمُدُّ", "وَعَدَ - يَعِدُ",
}

func suggest(t *testing.T, model Model, pastText string) []Suggestion {
	t.Helper()
	verb, err := sarf.ReadPast(pastText)
	if err != nil {
		t.Fatalf("%s: %v", pastText, err)
	}
	return model.Suggest(verb, pastText)
}

func presents(suggestions []Suggestion) []string {
	written := []string{}
	for _, suggestion := range suggestions {
		written = append(written, suggestion.Present)
	}
	return written
}

// Where the rules of sarf leave one present, it is given for certain.
func TestTheRulesDecideWhereTheyCan(t *testing.T) {
	model := Train(known(t, teaching...))
	for pastText, present := range map[string]string{"كَرُمَ": "يَكْرُمُ", "شَكَا": "يَشْكُو", "بَقِيَ": "يَبْقَى"} {
		suggestions := suggest(t, model, pastText)
		if len(suggestions) != 1 || suggestions[0].Present != arabic.Normal(present) || suggestions[0].Reason != ByRule ||
			suggestions[0].Probability != 1 {
			t.Errorf("%s: %+v", pastText, suggestions)
		}
	}
}

// فَعَلَ يَفْعَلُ needs a throat letter, so كَتَبَ is never offered يَكْتَبُ but فَتَحَ is offered يَفْتَحُ.
func TestFathaOnlyWithAThroatLetter(t *testing.T) {
	model := Train(known(t, teaching...))
	if got := presents(suggest(t, model, "رَكَبَ")); len(got) != 2 || strings.Contains(strings.Join(got, " "), "يَرْكَبُ") {
		t.Errorf("رَكَبَ: %v", got)
	}
	if got := presents(suggest(t, model, "نَحَتَ")); len(got) != 3 {
		t.Errorf("نَحَتَ: %v", got)
	}
}

func TestSuggestionsAreRankedConjugations(t *testing.T) {
	model := Train(known(t, teaching...))
	for _, pastText := range []string{"شَكَرَ", "صَامَ", "جَرَّ", "وَزَنَ"} {
		suggestions := suggest(t, model, pastText)
		if len(suggestions) < 2 {
			t.Fatalf("%s: %v", pastText, presents(suggestions))
		}
		total := 0.0
		for index, suggestion := range suggestions {
			total += suggestion.Probability
			if index > 0 && suggestion.Probability > suggestions[index-1].Probability {
				t.Errorf("%s: not ranked: %v", pastText, presents(suggestions))
			}
			if _, err := sarf.Conjugate(suggestion.Verb); err != nil {
				t.Errorf("%s %s: %v", pastText, suggestion.Present, err)
			}
		}
		if math.Abs(total-1) > 1e-9 {
			t.Errorf("%s: probabilities add up to %f", pastText, total)
		}
	}
	// Most of the sound verbs learnt from take a damma, so a new one is offered يَشْكُرُ first.
	if first := suggest(t, model, "شَكَرَ")[0].Present; first != arabic.Normal("يَشْكُرُ") {
		t.Errorf("شَكَرَ: first %s", first)
	}
	// An ajwaf verb is offered all three, each written as it is conjugated.
	if got := presents(suggest(t, model, "صَامَ")); !strings.Contains(strings.Join(got, " "), arabic.Normal("يَصُومُ")) ||
		!strings.Contains(strings.Join(got, " "), arabic.Normal("يَصِيمُ")) {
		t.Errorf("صَامَ: %v", got)
	}
}

func TestEvaluateHidesEachVerbInTurn(t *testing.T) {
	examples := known(t, teaching...)
	accuracy := Evaluate(examples)
	if accuracy.Verbs != len(examples) || accuracy.First > accuracy.FirstTwo || accuracy.FirstTwo > accuracy.Verbs {
		t.Errorf("%+v", accuracy)
	}
	// The rules alone get فَعُلَ, دَعَا and the like right, so the model is never worse than nothing.
	if accuracy.First == 0 {
		t.Errorf("nothing right: %+v", accuracy)
	}
}

func TestEntriesThatBreakTheThroatRule(t *testing.T) {
	for headword, breaks := range map[string]bool{
		"حَذَفَ - يَحْذَفُ": true, "فَتَحَ - يَفْتَحُ": false, "كَتَبَ - يَكْتُبُ": false, "عَلِمَ - يَعْلَمُ": false,
	} {
		verb, err := sarf.Parse(headword)
		if err != nil {
			t.Fatalf("%s: %v", headword, err)
		}
		if BreaksTheThroatRule(verb) != breaks {
			t.Errorf("%s: breaks the rule %v, want %v", headword, !breaks, breaks)
		}
	}
}

func TestReviewOfADictionary(t *testing.T) {
	entries := []Entry{}
	for index, headword := range teaching {
		entries = append(entries, Entry{int64(index + 1), headword, "makna"})
	}
	entries = append(entries,
		Entry{100, "كَتَبَ", "menulis"},             // the same past as a known entry: its present is found
		Entry{101, "شَكَرَ", "berterima kasih"},     // unknown: suggested by the model
		Entry{102, "كَرُمَ", "mulia"},               // unknown: one present by the rules
		Entry{103, "قَلَم", "pena"},                 // a noun: left out
		Entry{104, "حَذَفَ - يَحْذَفُ", "membuang"}, // known, but breaks the throat rule
	)
	report := Review(entries)
	if report.Known != len(teaching)+1 {
		t.Errorf("learnt from %d verbs", report.Known)
	}
	sources := map[int64]string{}
	for _, row := range report.Rows {
		sources[row.ID] = row.Source
	}
	want := map[int64]string{100: ByDictionary, 101: ByModel, 102: ByRule}
	for id, source := range want {
		if sources[id] != source {
			t.Errorf("entry %d: source %q, want %q", id, sources[id], source)
		}
	}
	if len(report.Rows) != len(want) {
		t.Errorf("%d rows: %+v", len(report.Rows), sources)
	}
	if len(report.Suspicious) != 1 || report.Suspicious[0].ID != 104 {
		t.Errorf("suspicious: %+v", report.Suspicious)
	}
	if report.Accuracy.Verbs != report.Known {
		t.Errorf("accuracy over %d verbs", report.Accuracy.Verbs)
	}
}

// The temperature only softens: it never changes which present comes first, and it keeps probabilities that add up.
func TestCalibrationSoftensWithoutReordering(t *testing.T) {
	examples := known(t, teaching...)
	plain, calibrated := Train(examples), Train(examples)
	calibrated.temperature = Calibrate(examples)
	if calibrated.temperature < 1 {
		t.Fatalf("temperature %f", calibrated.temperature)
	}
	for _, pastText := range []string{"شَكَرَ", "صَامَ", "جَرَّ"} {
		before, after := suggest(t, plain, pastText), suggest(t, calibrated, pastText)
		if before[0].Present != after[0].Present {
			t.Errorf("%s: first changed from %s to %s", pastText, before[0].Present, after[0].Present)
		}
		if after[0].Probability > before[0].Probability+1e-9 {
			t.Errorf("%s: calibration made it surer", pastText)
		}
	}
}

func TestTheCacheReviewsEachDictionaryOnce(t *testing.T) {
	type dictionary struct{ name string }
	first, second := &dictionary{"first"}, &dictionary{"second"}
	reviews := 0
	entriesOf := func() []Entry {
		reviews++
		return []Entry{{1, "كَتَبَ - يَكْتُبُ", "menulis"}, {2, "شَكَرَ", "berterima kasih"}}
	}
	cache := &Cache{}
	cache.Review(first, entriesOf)
	cache.Review(first, entriesOf)
	if reviews != 1 {
		t.Errorf("the same dictionary was reviewed %d times", reviews)
	}
	report := cache.Review(second, entriesOf)
	if reviews != 2 || report.Known != 1 {
		t.Errorf("a new dictionary: %d reviews, %d known verbs", reviews, report.Known)
	}
}
