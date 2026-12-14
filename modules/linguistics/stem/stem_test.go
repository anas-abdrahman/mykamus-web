package stem

import "testing"

// The words a dictionary's meanings use, and how often: a root is only kept when the meanings use it.
var malayCounts = map[string]int{
	"aman": 40, "keamanan": 30, "pengamanan": 3, "mengamankan": 4, "berani": 25, "keberanian": 12, "damai": 15,
	"perdamaian": 20, "kedamaian": 10, "tahu": 30, "ketahuan": 2, "pengetahuan": 25, "menteri": 50, "teri": 1,
	"ajar": 10, "pelajar": 20, "pengajaran": 15, "ubah": 21, "rubah": 6, "mengubah": 15, "perubahan": 20,
	"kubah": 3, "tulis": 8, "menulis": 30, "nanti": 9, "anti": 12, "menanti": 4, "makan": 40, "makanan": 30,
	"kata": 50, "perkataan": 20, "berkata": 10, "selamat": 30, "keselamatan": 25,
}

func TestMalay(t *testing.T) {
	stemmer := Malay(malayCounts).Prepare()
	for word, want := range map[string]string{
		"keamanan": "aman", "pengamanan": "aman", "mengamankan": "aman", "keberanian": "berani",
		"perdamaian": "damai", "kedamaian": "damai", "pengetahuan": "tahu", "menteri": "menteri", "pelajar": "ajar",
		"pengajaran": "ajar", "mengubah": "ubah", "perubahan": "ubah", "menulis": "tulis", "menanti": "nanti",
		"makanan": "makan", "perkataan": "kata", "keselamatan": "selamat", "Keamanan": "aman", "rubah": "rubah",
		"mengamankannya": "aman",
	} {
		if got := stemmer.Stem(word); got != want {
			t.Errorf("%s: %s, want %s", word, got, want)
		}
	}
}

func TestEnglish(t *testing.T) {
	stemmer := English(map[string]int{
		"book": 30, "books": 10, "write": 20, "writing": 10, "study": 10, "studies": 4, "peace": 20, "peaceful": 3,
		"teacher": 15, "teachers": 5, "kindness": 4, "kind": 30,
	}).Prepare()
	for word, want := range map[string]string{
		"books": "book", "writing": "write", "studies": "study", "teachers": "teacher", "kindness": "kind",
		"peace": "peace",
	} {
		if got := stemmer.Stem(word); got != want {
			t.Errorf("%s: %s, want %s", word, got, want)
		}
	}
}
