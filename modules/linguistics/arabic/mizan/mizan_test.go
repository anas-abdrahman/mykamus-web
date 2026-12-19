package mizan

import (
	"testing"

	"app/modules/linguistics/arabic"
)

func TestWeigh(t *testing.T) {
	for _, example := range []struct{ word, root, want string }{
		{"كِتَاب", "ك ت ب", "فِعَال"},
		{"كِتَابٌ", "ك ت ب", "فِعَال"},
		{"مَكْتَبَة", "ك ت ب", "مَفْعَلَة"},
		{"اِسْتِغْفَار", "غ ف ر", "اِسْتِفْعَال"},
		{"كَاتِب", "ك ت ب", "فَاعِل"},
		{"مَقَام", "ق و م", "مَفَال"},
		{"قَاضٍ", "ق ض ي", "فَاعٍ"},
		{"مُدَحْرِج", "د ح ر ج", "مُفَعْلِل"},
		{"مَسْؤُول", "س ء ل", "مَفْعُول"},
		{"قَلَم", "ك ت ب", ""},
	} {
		if got := Weigh(example.word, Root(example.root)); got != arabic.Normal(example.want) {
			t.Errorf("%s of %s: %q, want %q", example.word, example.root, got, example.want)
		}
	}
}

func TestRecognize(t *testing.T) {
	for _, example := range []struct{ word, root, pattern string }{
		{"كَرِيم", "ك ر م", "فَعِيل"},
		{"كَذَّاب", "ك ذ ب", "فَعَّال"},
		{"مِفْتَاح", "ف ت ح", "مِفْعَال"},
		{"مِكْنَسَة", "ك ن س", "مِفْعَلَة"},
		{"عَطْشَان", "ع ط ش", "فَعْلَان"},
		{"جُلُوس", "ج ل س", "فُعُول"},
		{"كِتَابَة", "ك ت ب", "فِعَالَة"},
		{"أَحْمَر", "ح م ر", "أَفْعَل"},
		{"عِلْمٌ", "ع ل م", "فِعْل"},
		{"شَهِيّ", "ش ه ي", "فَعِيل"},
		{"غَنِيّ", "غ ن ي", "فَعِيل"},
		{"عَدُوّ", "ع د و", "فَعُول"},
	} {
		found := false
		for _, reading := range Recognize(example.word) {
			if Keys(reading.Root)[0] == example.root && reading.Pattern.Text == arabic.Normal(example.pattern) {
				found = true
			}
		}
		if !found {
			t.Errorf("%s: %+v, want %s on %s", example.word, Recognize(example.word), example.root, example.pattern)
		}
	}
	// A doubled letter that is not weak is not a merged فَعِيل: مَرّ is no root ending in و or ي.
	for _, reading := range Recognize("سَرِرّ") {
		if reading.Pattern.Shape != "" {
			t.Errorf("سَرِرّ read as %s", reading.Pattern.Text)
		}
	}
	// A past verb is not a noun.
	if got := Recognize("دَفَعَ"); len(got) != 0 {
		t.Errorf("دَفَعَ: %+v", got)
	}
	// A word without marks fits too much to be read; كَرِيم is not كَرَّام.
	if got := Recognize("كريم"); len(got) != 0 {
		t.Errorf("كريم without marks: %+v", got)
	}
	for _, reading := range Recognize("كَرِيم") {
		if reading.Pattern.Text == arabic.Normal("فَعَّال") {
			t.Errorf("كَرِيم read as فَعَّال")
		}
	}
}
