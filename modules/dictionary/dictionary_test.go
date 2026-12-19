package dictionary

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"app/models"
)

func record(id int64, spelling string, content models.Content) Record {
	return Record{Entry: models.Entry{ID: id, Spelling: spelling}, Terms: termsOf(id, content)}
}

func sample() *Dictionary {
	return New([]Record{
		record(1, "كتاب", models.Content{Arabic: "كِتَاب", Malay: "Buku, Kitab", English: "Book"}),
		record(2, "المدرسة", models.Content{Arabic: "اَلْمَدْرَسَة", Malay: "Sekolah", English: "School"}),
		record(3, "اقصى", models.Content{Arabic: "أَقْصَى", Malay: "Maksimum", English: "Maximum"}),
		record(4, "مكتبة", models.Content{Arabic: "مَكْتَبَة", Malay: "Perpustakaan, kedai buku", English: "Library; bookshop"}),
		record(5, "سفر", models.Content{Arabic: "سِفْر", Malay: "Kitab", English: "Scripture"}),
	})
}

func ids(entries []*Entry) []int64 {
	found := []int64{}
	for _, entry := range entries {
		found = append(found, entry.ID)
	}
	return found
}

func TestSearch(t *testing.T) {
	words := sample()
	cases := []struct {
		query    string
		language Language
		want     []int64
	}{
		{"buku", Malay, []int64{1, 4}},      // a whole meaning comes before a word inside one
		{"BOOK", English, []int64{1, 4}},    // case does not matter
		{"المكتبة", Arabic, []int64{4}},     // nor the article
		{"مدرسه", Arabic, []int64{2}},       // nor how people type the letters
		{"اقصي", Arabic, []int64{3}},        //
		{"tiada apa-apa", Malay, []int64{}}, //
		{"", Malay, []int64{}},              //
	}
	for _, c := range cases {
		got, total := words.Search(c.query, c.language, 0, 10)
		if !slices.Equal(ids(got), c.want) || total != len(c.want) {
			t.Errorf("Search(%q, %s) = %v (%d), want %v", c.query, c.language, ids(got), total, c.want)
		}
	}

	page, total := words.Search("buku", Malay, 1, 10)
	if total != 2 || !slices.Equal(ids(page), []int64{4}) {
		t.Errorf("second page = %v of %d", ids(page), total)
	}
}

func TestDidYouMean(t *testing.T) {
	if got := sample().DidYouMean("maksmum", Malay, 3); !slices.Contains(got, "Maksimum") {
		t.Errorf("got %v", got)
	}
}

func TestSlug(t *testing.T) {
	words := sample()
	if got := words.Find(1).Slug; got != "1-buku" {
		t.Errorf("slug = %q", got)
	}
	if got := slug(7, "", "Ice cream (cold)"); got != "7-ice-cream-cold" {
		t.Errorf("slug = %q", got)
	}
	if words.Find(99) != nil {
		t.Error("found an entry that does not exist")
	}
}

// A suggestion starts with what was typed: "Perpustakaan, kedai buku" is found by bu, but is not suggested.
func TestSuggest(t *testing.T) {
	if got := sample().Suggest("bu", Malay, 5); !slices.Equal(got, []string{"Buku"}) {
		t.Errorf("got %v", got)
	}
}

// An Arabic search shows a word's example phrases only on the cards whose own headword it names.
func TestWrittenAs(t *testing.T) {
	for _, check := range []struct {
		headword, query string
		want            bool
	}{
		{"عِلْم", "علم", true},
		{"صَرْف", "علم", false},
		{"كَتَبَ - يَكْتُبُ", "كتب", true},
		{"كَتَبَ - يَكْتُبُ", "يكتب", true},
		{"قَلَعَ، قَلَّعَ", "قلع", true},
		{"الْمَرْأَة", "مرأة", true},
		{"أَلَمَّ بِـ", "ألم", true},
		{"اِبْتَعَدَ (عن)", "عن", false},
	} {
		entry := &Entry{Arabic: check.headword}
		if got := entry.writtenAs(check.query); got != check.want {
			t.Errorf("%s by %s: %v, want %v", check.headword, check.query, got, check.want)
		}
	}
}

// An Arabic search meets words from their start, after the article or a joined letter, and never looks in a field
// label. A hamza typed is kept; a word met only in an entry's other forms comes after its headword.
func TestArabicMatch(t *testing.T) {
	for _, check := range []struct {
		headword, forms, query string
		tier                   arabicTier
		found                  bool
	}{
		{"سَلَام", "", "سلام", wordItself, true},
		{"السَّلَامُ عَلَيْكُم", "", "سلام", afterArticle, true},
		{"سَلَامَة", "", "سلام", withEndings, true},
		{"كَتَبْتُمْ", "", "كتب", withEndings, true},
		{"مُعَلِّمَاتِهِ", "", "معلم", withEndings, true},
		{"بِأَسْرِهِ", "", "بأس", insideWord, true},
		{"بَأْساء", "", "بأس", insideWord, true},
		{"سُلَامَى", "", "سلام", insideWord, true},
		{"وَسَلَام", "", "سلام", afterJoinedLetter, true},
		{"غُسْل [شريعة إسلامية]", "", "سلام", wordItself, false},
		{"إِسْلَامِيّ", "", "سلام", insideWord, true},
		{"لِيَاقَة", "رَشَاقَة، سَلَامَة", "سلام", insideWord, true},
		{"تَحِيَّة", "سَلَام", "سلام", formsTier, true},
		{"بَأْس", "", "بَأْس", wordItself, true},
		{"بَأْس", "", "باس", wordItself, true},
		{"بَاسِل", "", "بَأْس", wordItself, false},
		{"إلْبَاس", "", "باس", insideWord, true},
		{"أَقْصَى", "", "اقصي", wordItself, true},
	} {
		entry := &Entry{searchHeadword: arabicText(check.headword), searchForms: arabicText(check.forms)}
		tier, found := arabicMatch(entry, newArabicNeedle(check.query))
		if found != check.found || found && tier != check.tier {
			t.Errorf("%s by %s: %d %v, want %d %v", check.headword, check.query, tier, found, check.tier, check.found)
		}
	}
}

// A word written as several entries is one card in a grouped search, with its senses numbered.
func TestSensesGroupedSearch(t *testing.T) {
	words := New([]Record{
		record(10, "بأس", models.Content{Arabic: "بَأْس", Malay: "Keberanian", English: "Courage"}),
		record(11, "بأس", models.Content{Arabic: "بَأْس", Malay: "Kekuatan", English: "Strength"}),
		record(12, "بأس", models.Content{Arabic: "بَأْس", Malay: "Bahaya", English: "Harm"}),
		record(13, "يأس", models.Content{Arabic: "يَأْس", Malay: "Putus asa", English: "Despair"}),
	})
	words.withSenses([]senseRow{{10, 10, 1}, {11, 10, 2}, {12, 10, 3}}, []copyRow{{9, 11}})

	got, total := words.Grouped("بأس", Arabic, 0, 10)
	if total != 1 || !slices.Equal(ids(got), []int64{10}) || len(got[0].Senses) != 3 {
		t.Fatalf("grouped: %v (%d)", ids(got), total)
	}
	// A sense found by its meaning brings its word, listed once.
	if got, _ := words.Grouped("bahaya", Malay, 0, 10); !slices.Equal(ids(got), []int64{10}) {
		t.Errorf("by meaning: %v", ids(got))
	}
	if senses := words.SensesOf(12); len(senses) != 3 || senses[2].Position != 3 || senses[2].Malay != "Bahaya" {
		t.Errorf("senses of the third: %+v", senses)
	}
	if words.SensesOf(13) != nil || words.MainOf(words.Find(13)).ID != 13 {
		t.Error("a word written once has no senses")
	}
	if words.MainOf(words.Find(11)).ID != 10 || words.CopyOf(9).ID != 11 {
		t.Error("main or copy")
	}
	if slugs := words.Slugs(0, 10); len(slugs) != 2 {
		t.Errorf("sitemap: %v", slugs)
	}
}

// A search typed with marks keeps the words whose marks fit them.
func TestSearchWithMarks(t *testing.T) {
	words := New([]Record{
		record(1, "بأس", models.Content{Arabic: "بَأْس", Malay: "Keberanian"}),
		record(2, "بأسره", models.Content{Arabic: "بِأَسْرِهِ", Malay: "Seluruhnya"}),
		record(3, "لا بأس", models.Content{Arabic: "لاَ بَأْسَ", Malay: "Tidak mengapa"}),
		record(4, "بؤس", models.Content{Arabic: "بُؤْس", Malay: "Kesengsaraan"}),
		record(5, "البأس", models.Content{Arabic: "شَدِيدُ البَأْس", Malay: "Sangat kuat"}),
		record(6, "أرباح مجمدة بأسهم", models.Content{Arabic: "أرباح مجمدة بأسهم", Malay: "Dividen"}),
		record(7, "شوكة بأس", models.Content{Arabic: "شَوْكَة", Form: "قُوَّة، بَأْس", Malay: "Kekuatan"}),
	})
	got, _ := words.Search("بَأْس", Arabic, 0, 10)
	if !slices.Equal(ids(got), []int64{1, 3, 5}) {
		t.Errorf("بَأْس: %v", ids(got))
	}
	// شَوْكَة lists بَأْس among its forms: it is listed only when no headword is بَأْس.
	if got, _ := words.Search("قوة", Arabic, 0, 10); !slices.Equal(ids(got), []int64{7}) {
		t.Errorf("by a form alone: %v", ids(got))
	}
	// بأسهم may be بأس with هم; بِأَسْرِهِ is not بأس with an ending.
	if got, _ := words.Search("بأس", Arabic, 0, 10); !slices.Equal(ids(got), []int64{1, 3, 5, 6}) {
		t.Errorf("بأس without marks: %v", ids(got))
	}
}

// A meaning that is the word searched is nearer than one that says more besides it, and a phrase is less near.
func TestRelevance(t *testing.T) {
	words := New([]Record{
		record(1, "امن", models.Content{Arabic: "أَمْن", Malay: "Keamanan", English: "Security"}),
		record(2, "امني", models.Content{Arabic: "أَمْنِيّ", Malay: "Berkaitan Dengan Keamanan", English: "Security"}),
		record(3, "طيب الله ثراه", models.Content{Arabic: "طَيَّبَ اللهُ ثَرَاه", Malay: "Semoga Allah Memberi Keamanan"}),
		record(4, "سلام", models.Content{Arabic: "سَلَام", Malay: "Salam, Keamanan", English: "Peace"}),
	})
	got, _ := words.Search("keamanan", Malay, 0, 10)
	if !slices.Equal(ids(got), []int64{1, 4, 2, 3}) {
		t.Errorf("order: %v", ids(got))
	}
	scores := words.Relevance(got, "keamanan", Malay)
	if scores[1].Score != 100 || scores[4].Score >= 100 || scores[2].Score >= scores[4].Score ||
		scores[3].Score >= scores[2].Score {
		t.Errorf("scores: %v", scores)
	}
}

// Meanings given together for the same words are near: keamanan and ketenteraman.
func TestSynonyms(t *testing.T) {
	words := New([]Record{
		record(1, "امن", models.Content{Arabic: "أَمْن", Malay: "Keamanan, Ketenteraman"}),
		record(2, "امان", models.Content{Arabic: "أَمَان", Malay: "Keamanan, Ketenteraman, Perlindungan"}),
		record(3, "طمأنينة", models.Content{Arabic: "طُمَأْنِينَة", Malay: "Ketenteraman, Ketenangan"}),
		record(4, "سكينة", models.Content{Arabic: "سَكِينَة", Malay: "Ketenteraman"}),
		record(5, "كتاب", models.Content{Arabic: "كِتَاب", Malay: "Buku"}),
	})
	synonyms := words.Synonyms("keamanan", Malay)
	if len(synonyms) != 1 || synonyms[0].Text != "ketenteraman" {
		t.Fatalf("synonyms: %+v", synonyms)
	}
	// سَكِينَة and طُمَأْنِينَة mean ketenteraman, not keamanan: they come after the words that mean it.
	got, _ := words.Grouped("keamanan", Malay, 0, 10)
	if !slices.Equal(ids(got)[:2], []int64{1, 2}) || len(got) != 4 {
		t.Errorf("found: %v", ids(got))
	}
	if score := words.Relevance(got, "keamanan", Malay)[4].Score; score <= 0 || score > 60 {
		t.Errorf("by a synonym: %d", score)
	}
}

// A meaning given alone is the surest answer; one among many less so.
func TestRelevanceOfFewMeanings(t *testing.T) {
	words := New([]Record{
		record(1, "صوت", models.Content{Arabic: "صَوْت", Malay: "Bunyi"}),
		record(2, "جرس", models.Content{Arabic: "جَرْس", Malay: "Bunyi, Suara"}),
		record(3, "رنين", models.Content{Arabic: "رَنِين", Malay: "Bunyi, Suara, Denting, Dering, Resonansi"}),
	})
	got, _ := words.Search("bunyi", Malay, 0, 10)
	scores := words.Relevance(got, "bunyi", Malay)
	if !slices.Equal(ids(got), []int64{1, 2, 3}) || scores[1].Score != 100 || scores[2].Score != 99 ||
		scores[3].Score != 96 {
		t.Errorf("%v %v", ids(got), scores)
	}
}

// A meaning that says the search again is not a meaning besides it: "Write Down" is still about write.
func TestRelevanceOfMeaningsThatRepeatTheSearch(t *testing.T) {
	words := New([]Record{
		record(1, "سطر", models.Content{Arabic: "سَطَرَ", English: "To Write, Pen, Inscribe"}),
		record(2, "كتب", models.Content{Arabic: "كَتَبَ", English: "To Write, Pen, Write Down"}),
	})
	got, _ := words.Search("write", English, 0, 10)
	scores := words.Relevance(got, "write", English)
	if !slices.Equal(ids(got), []int64{2, 1}) || scores[2].Score != 99 || scores[1].Score != 98 {
		t.Errorf("%v %v", ids(got), scores)
	}
}

// A verb of being is not the word that is: beautiful and cantik find جَمِيْل before جَمُلَ, "To Be Or Become Beautiful",
// unless the search asks for being.
func TestVerbOfBeingComesAfterTheWord(t *testing.T) {
	words := New([]Record{
		record(1, "جمل", models.Content{Arabic: "جَمُلَ", Malay: "Cantik", English: "To Be Or Become Beautiful"}),
		record(2, "جميل", models.Content{Arabic: "جَمِيْل", Malay: "Yang Cantik, Indah", English: "Beautiful, Pretty"}),
	})
	for _, search := range []struct {
		query    string
		language Language
	}{{"beautiful", English}, {"cantik", Malay}} {
		if got, _ := words.Search(search.query, search.language, 0, 10); !slices.Equal(ids(got), []int64{2, 1}) {
			t.Errorf("%s: %v", search.query, ids(got))
		}
	}
	found, _ := words.Search("beautiful", English, 0, 10)
	if words.Relevance(found, "be beautiful", English)[1].Score <= words.Relevance(found, "beautiful", English)[1].Score {
		t.Error("a search for being should not weigh a verb of being less")
	}
}

// A verb in -kan is not the verb of its root: mencantikkan (to beautify) is not cantik.
func TestCausativeVerbIsNotTheRoot(t *testing.T) {
	words := New([]Record{
		record(1, "حسن", models.Content{Arabic: "حَسَّنَ", Malay: "Mencantikkan"}),
		record(2, "جمل", models.Content{Arabic: "جَمَّلَ", Malay: "Mencantik"}),
		record(3, "جمال", models.Content{Arabic: "جَمَال", Malay: "Kecantikan"}),
		record(4, "جميل", models.Content{Arabic: "جَمِيْل", Malay: "Cantik"}),
		record(5, "تجميل", models.Content{Arabic: "تَجْمِيْل", Malay: "Pencantikan"}),
		record(6, "بهي", models.Content{Arabic: "بَهِيّ", Malay: "Indah, Cantik"}),
	})
	if !words.isVerbOf("mencantik", "cantik", Malay) {
		t.Error("mencantik is not the verb of cantik")
	}
	if words.isVerbOf("mencantikkan", "cantik", Malay) {
		t.Error("mencantikkan is the verb of cantik")
	}
}

// An Arabic word's synonyms are the Arabic words that share its meanings.
func TestArabicSynonyms(t *testing.T) {
	words := New([]Record{
		record(1, "سلام", models.Content{Arabic: "سَلَام", Malay: "Keamanan, Perdamaian, Salam", English: "Peace"}),
		record(2, "سلم", models.Content{Arabic: "سِلْم", Malay: "Keamanan, Perdamaian", English: "Peace"}),
		record(3, "صلح", models.Content{Arabic: "صُلْح", Malay: "Perdamaian", English: "Peace, Reconciliation"}),
		record(4, "كتاب", models.Content{Arabic: "كِتَاب", Malay: "Buku", English: "Book"}),
	})
	synonyms := words.Synonyms("سلام", Arabic)
	if len(synonyms) != 2 || synonyms[0].Text != "سِلْم" || synonyms[1].Text != "صُلْح" {
		t.Errorf("%+v", synonyms)
	}
}

// A learner types the root; the dictionary gives a verb's meaning as its meN- form.
func TestRootFindsItsVerb(t *testing.T) {
	words := New([]Record{
		record(1, "اشترى", models.Content{Arabic: "اِشْتَرَى", Malay: "Membeli"}),
		record(2, "قوة شرائية", models.Content{Arabic: "قُوَّةٌ شِرَائِيَّة", Malay: "Kuasa beli"}),
		record(3, "شراء", models.Content{Arabic: "شِرَاء", Malay: "Pembelian"}),
		record(4, "تسوق", models.Content{Arabic: "تَسَوَّقَ", Malay: "Membeli-belah"}),
		record(5, "بائع", models.Content{Arabic: "بَائِع", Malay: "Penjual"}),
		record(6, "باع", models.Content{Arabic: "بَاعَ", Malay: "Menjual"}),
		record(7, "بيع", models.Content{Arabic: "بَيْع", Malay: "Jualan, Beli"}),
	})
	got, _ := words.Search("beli", Malay, 0, 10)
	if len(got) == 0 || got[0].ID != 1 {
		t.Errorf("beli: %v", ids(got))
	}
}

// The readable part of an address is cut at a length, and never ends on the dash that joined two words.
func TestSlugDoesNotEndWithADash(t *testing.T) {
	malay := strings.Repeat("a", longestSlugText-1) + " bbbb"
	if got, want := slug(7, malay, ""), "7-"+strings.Repeat("a", longestSlugText-1); got != want {
		t.Errorf("slug = %q, want %q", got, want)
	}
}

// A limit of nothing, or less, suggests nothing.
func TestSuggestWithoutALimit(t *testing.T) {
	for _, limit := range []int{0, -1} {
		if got := sample().Suggest("bu", Malay, limit); len(got) != 0 {
			t.Errorf("limit %d suggests %v", limit, got)
		}
		if got := sample().DidYouMean("maksmum", Malay, limit); len(got) != 0 {
			t.Errorf("limit %d corrects to %v", limit, got)
		}
	}
}

// A word is a synonym once, as near as its nearest: the same Arabic word can be found by two of its senses.
func TestNearestSynonymsKeepEachTextOnce(t *testing.T) {
	got := nearestSynonyms([]Synonym{
		{Text: "صُلْح", Nearness: 0.4}, {Text: "سِلْم", Nearness: 0.9}, {Text: "صُلْح", Nearness: 0.7}, {Text: "سِلْم", Nearness: 0.5},
	})
	want := []Synonym{{Text: "سِلْم", Nearness: 0.9}, {Text: "صُلْح", Nearness: 0.7}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// A word's length is counted in letters, not bytes: eleven letters of two bytes each are not a long word.
func TestLongWordIsCountedInLetters(t *testing.T) {
	entryOf := func(text string) *Entry {
		return &Entry{record: Record{Terms: []models.Term{{Kind: models.Meaning, Text: text}}}}
	}
	if slices.Contains(problemsOf(entryOf(strings.Repeat("é", longestWord/2+1))), LongWord) {
		t.Error("letters of two bytes are counted twice")
	}
	if !slices.Contains(problemsOf(entryOf(strings.Repeat("e", longestWord+1))), LongWord) {
		t.Error("a word of too many letters is not found")
	}
}

// The ranking of an Arabic search is kept for the next ask of the same search: a page of it, and a list made from it,
// must leave it as it was.
func TestArabicSearchIsKeptWhole(t *testing.T) {
	words := sample()
	first, total := words.Search("كتاب", Arabic, 0, 10)
	if len(first) == 0 || cap(first) != len(first) {
		t.Fatalf("a page of %d results has room for %d", len(first), cap(first))
	}
	words.Grouped("كتاب", Arabic, 0, 10)
	words.Relevance(first, "كتاب", Arabic)
	again, againTotal := words.Search("كتاب", Arabic, 0, 10)
	if !slices.Equal(ids(first), ids(again)) || total != againTotal {
		t.Errorf("the search changed: %v of %d, then %v of %d", ids(first), total, ids(again), againTotal)
	}
}

// The words of a headword are its spellings, the past before its present, without notes or the article.
func TestHeadwordWords(t *testing.T) {
	for headword, want := range map[string][]string{
		"قَلَعَ، قَلَّعَ":     {"قلع", "قلع"},
		"كَتَبَ - يَكْتُبُ":   {"كتب", "يكتب"},
		"الشَّمْس":            {"شمس"},
		"اِبْتَعَدَ (عن)":     {"ابتعد"},
		"بَيْرَق ج: بَيَارِق": {"بيرق"},
		"الا":                 {"الا"},
	} {
		if got := HeadwordWords(headword); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", headword, got, want)
		}
	}
}

// An English search finds the forms of its word by the morphology engine: irregular forms and changes of spelling.
// A form that is also a word of its own stays apart: leave does not find "kiri: left".
func TestEnglishSearchFindsTheFormsOfItsWord(t *testing.T) {
	words := New([]Record{
		record(1, "جرى", models.Content{Arabic: "جَرَى", Malay: "Berlari", English: "To Run"}),
		record(2, "طفل", models.Content{Arabic: "طِفْل", Malay: "Kanak-kanak", English: "Child"}),
		record(3, "وقف", models.Content{Arabic: "وَقَفَ", Malay: "Berhenti", English: "Stopped"}),
		record(4, "يسار", models.Content{Arabic: "يَسَار", Malay: "Kiri", English: "Left"}),
		record(5, "ترك", models.Content{Arabic: "تَرَكَ", Malay: "Meninggalkan", English: "To Leave"}),
		record(6, "أطفال", models.Content{Arabic: "أَطْفَال", Malay: "Kanak-kanak", English: "Children"}),
		record(7, "توقف", models.Content{Arabic: "تَوَقَّفَ", Malay: "Berhenti", English: "Stop"}),
	})
	// Each search finds an entry that does not write it: only the engine joins them.
	for query, want := range map[string]int64{"ran": 1, "children": 2, "stopped": 7, "running": 1} {
		got, _ := words.Search(query, English, 0, 10)
		if !slices.Contains(ids(got), want) {
			t.Errorf("%s does not find %d: %v", query, want, ids(got))
		}
	}
	if got, _ := words.Search("leave", English, 0, 10); slices.Contains(ids(got), 4) {
		t.Errorf("leave finds left: %v", ids(got))
	}
}
