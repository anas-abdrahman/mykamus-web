package sarf

import (
	"slices"
	"strings"

	"app/modules/linguistics/arabic"
)

// Notes say why a verb is conjugated as it is, in plain Malay, for a student. Each is written from the rules that this
// verb went through, and its examples are forms from this verb's own table: what a note says can be seen in the
// table above it.

// Note is one rule a verb went through.
type Note struct {
	Rule     string    `json:"rule"`
	Text     string    `json:"text"`
	Examples []Example `json:"examples"`
}

// Example shows a rule at work: the word as it would be (Before), and as it is written (After). Before is empty when
// the example only points to a form.
type Example struct {
	Before string `json:"before"`
	After  string `json:"after"`
}

// babNames name the six abwab of the bare triliteral by their best-known verb, by the vowels of past and present.
var babNames = map[[2]rune]string{
	{arabic.Fatha, arabic.Damma}: "نَصَرَ (فَعَلَ يَفْعُلُ)",
	{arabic.Fatha, arabic.Kasra}: "ضَرَبَ (فَعَلَ يَفْعِلُ)",
	{arabic.Fatha, arabic.Fatha}: "فَتَحَ (فَعَلَ يَفْعَلُ)",
	{arabic.Kasra, arabic.Fatha}: "عَلِمَ (فَعِلَ يَفْعَلُ)",
	{arabic.Kasra, arabic.Kasra}: "حَسِبَ (فَعِلَ يَفْعِلُ)",
	{arabic.Damma, arabic.Damma}: "كَرُمَ (فَعُلَ يَفْعُلُ)",
}

// formMeanings say what each derived form usually adds to the meaning. They are the common uses that sarf books teach
// first; a verb may have others.
var formMeanings = map[int]string{
	2:                        "Wazan فَعَّلَ biasanya menguatkan atau membanyakkan perbuatan (كَسَّرَ: memecahkan berkali-kali), atau menjadikan kata kerja menerima objek (عَلَّمَ: mengajar, daripada عَلِمَ: tahu).",
	3:                        "Wazan فَاعَلَ biasanya bermaksud perbuatan antara dua pihak (قَاتَلَ: berperang dengan, شَارَكَ: berkongsi dengan).",
	4:                        "Wazan أَفْعَلَ biasanya menjadikan kata kerja menerima objek (أَخْرَجَ: mengeluarkan, daripada خَرَجَ: keluar).",
	5:                        "Wazan تَفَعَّلَ biasanya kesan daripada فَعَّلَ (تَعَلَّمَ: belajar, kesan daripada عَلَّمَ: mengajar), atau berusaha melakukan sesuatu.",
	6:                        "Wazan تَفَاعَلَ biasanya bermaksud saling melakukan (تَعَاوَنَ: saling membantu), atau berpura-pura (تَمَارَضَ: berpura-pura sakit).",
	7:                        "Wazan اِنْفَعَلَ biasanya kesan daripada perbuatan, tanpa objek (اِنْكَسَرَ: pecah, kesan daripada كَسَرَ: memecahkan).",
	8:                        "Wazan اِفْتَعَلَ biasanya kesan daripada perbuatan atau berusaha (اِجْتَمَعَ: berkumpul, daripada جَمَعَ: mengumpulkan).",
	9:                        "Wazan اِفْعَلَّ biasanya untuk warna dan kecacatan (اِحْمَرَّ: menjadi merah).",
	FormNineLengthened:       "Wazan اِفْعَالَّ seperti اِفْعَلَّ (warna dan rupa), tetapi lebih kuat maknanya (اِدْهَامَّ: menjadi hijau tua kehitaman).",
	FormQuadriliteralDoubled: "Wazan اِفْعَلَلَّ ialah ruba'i mazid tanpa objek, biasanya untuk keadaan yang kuat (اِقْشَعَرَّ: meremang, اِطْمَأَنَّ: tenang).",
	10:                       "Wazan اِسْتَفْعَلَ biasanya bermaksud meminta (اِسْتَغْفَرَ: meminta ampun) atau menganggap sesuatu begitu.",
}

// cellOf finds the form of a person in a row of the table.
func cellOf(cells []Cell, personKey string) string {
	for _, cell := range cells {
		if cell.Person.Key == personKey {
			return cell.Text
		}
	}
	return ""
}

func show(after string) Example { return Example{After: after} }

// original writes a word as the rules first made it, before a weak letter changed: قَوَلَ for قَالَ.
func (verb Verb) original(pieces ...any) string { return arabic.Normal(compose(pieces...)) }

// explain lists the rules this verb went through.
func (verb Verb) explain(table Table) []Note {
	notes := []Note{verb.patternNote(table)}
	if meaning, ok := formMeanings[verb.Form]; ok {
		notes = append(notes, Note{Rule: "Makna wazan", Text: meaning})
	}
	if verb.isQuadriliteral() {
		notes = append(notes, Note{Rule: "Ruba'i", Text: "Kata kerja ini mempunyai empat huruf akar, jadi ia ditimbang dengan فَعْلَلَ (empat huruf: ف ع ل ل)."})
	}
	notes = append(notes, verb.kindNotes(table)...)
	notes = append(notes, verb.imperativeNote(table), verb.moodNote(table))
	if len(table.Emphatic.Present) > 0 {
		notes = append(notes, emphaticNote(table))
	}
	if len(table.PassivePast) > 0 {
		notes = append(notes, verb.passiveNote(table))
	}
	notes = append(notes, verb.nounNote(table))
	if verb.Form == 1 {
		notes = append(notes, heardFormsNote())
	}
	return notes
}

func (verb Verb) patternNote(table Table) Note {
	text := "Kata kerja ini ditimbang (mizan) dengan huruf ف ع ل menjadi " + table.Pattern + "."
	if verb.Form == 1 {
		if name, ok := babNames[verb.babVowelsPair()]; ok {
			text += " Ia thulathi mujarrad (tiga huruf akar tanpa tambahan) daripada bab " + name + ". Bab ditentukan oleh baris 'ain fi'il dalam madi dan mudari', dan ia perlu dihafal bersama kata kerja."
		}
	} else if category := Category(verb.Form); category != "" {
		text += " Ia " + strings.ToLower(category[:1]) + category[1:] + "."
	}
	return Note{Rule: "Wazan dan bab", Text: text, Examples: []Example{show(table.Past[0].Text), show(table.Present[0].Text)}}
}

func (verb Verb) babVowelsPair() [2]rune {
	past, present := verb.babVowels()
	return [2]rune{past, present}
}

// kindNotes explain what the kind of the verb changes.
func (verb Verb) kindNotes(table Table) []Note {
	first, middle, last := verb.firstLetter(), verb.middleLetter(), verb.lastLetter()
	notes := []Note{}
	if slices.Contains(verb.rootLetters(), arabic.Hamza) {
		note := Note{
			Rule: "Hamzah (mahmuz)",
			Text: "Salah satu huruf akar ialah hamzah. Hamzah ditulis di atas kerusi mengikut barisnya sendiri dan baris huruf sebelumnya: kasrah paling kuat (ئ), kemudian dhammah (ؤ), kemudian fathah (أ). Di hujung perkataan, baris huruf sebelumnya sahaja yang menentukan.",
		}
		for _, form := range []string{cellOf(table.Past, "3mp"), cellOf(table.Present, "2fs"), table.Active, table.Passive} {
			if form != "" && strings.ContainsAny(form, "أإؤئء") {
				note.Examples = append(note.Examples, show(form))
			}
		}
		if strings.ContainsRune(strings.Join([]string{cellOf(table.Present, "1s"), table.Noun, table.Past[0].Text, table.Active}, " "), arabic.AlifMadda) {
			note.Text += " Dua hamzah berturut (yang kedua bersukun) dijadikan satu huruf mad: أَأْ menjadi آ، أُؤْ menjadi أُو، إِئْ menjadi إِي."
		}
		notes = append(notes, note)
	}
	switch verb.Kind {
	case Mithal:
		if verb.DropsWaw {
			notes = append(notes, Note{
				Rule:     "Mithal: wau gugur",
				Text:     "Huruf pertama ialah wau. Dalam mudari' (dan amr) wau itu gugur kerana ia jatuh antara fathah dan kasrah, atau kerana bab ini mengikut kebiasaan Arab.",
				Examples: []Example{{Before: verb.original(arabic.Ya, arabic.Fatha, first, arabic.Sukun, middle, verb.PresentVowel, last, arabic.Damma), After: table.Present[0].Text}},
			})
		} else {
			notes = append(notes, Note{Rule: "Mithal: wau kekal", Text: "Huruf pertama ialah wau, dan dalam kata kerja ini ia kekal dalam mudari'. Dalam amr, wau bersukun selepas kasrah ditulis ya."})
		}
	case Ajwaf:
		notes = append(notes, verb.ajwafNote(table))
	case Naqis:
		notes = append(notes, verb.naqisNote(table))
	case Mudaaf:
		notes = append(notes, Note{
			Rule:     "Mudha'af: idgham",
			Text:     "Huruf kedua dan ketiga akar sama. Apabila kedua-duanya berbaris, ia digabung menjadi satu huruf bersyaddah (idgham); jika huruf sebelumnya bersukun, baris huruf pertama dipindah kepadanya. Apabila huruf ketiga bersukun (sebelum ـتُ، ـنَا، ـنَ), ia ditulis terpisah.",
			Examples: []Example{show(table.Past[0].Text), show(cellOf(table.Past, "1s")), show(table.Present[0].Text)},
		})
	}
	if verb.Form == 8 {
		if ta, joined := formEightTa(first); ta != arabic.Ta || joined {
			text := "Dalam wazan اِفْتَعَلَ, huruf ت selepas huruf pertama berubah supaya mudah disebut (ibdal): selepas ص dan ض ia menjadi ط, selepas ز ia menjadi د."
			if joined {
				text = "Dalam wazan اِفْتَعَلَ, huruf pertama dan ت yang sama (atau wau/ya yang dijadikan ت) digabung menjadi satu huruf bersyaddah (idgham)."
				if slices.Contains([]rune{arabic.Tha, arabic.Thal, arabic.Zah}, first) {
					text = "Dalam wazan اِفْتَعَلَ, huruf ت selepas ث، ذ atau ظ dijadikan huruf itu juga, lalu kedua-duanya digabung menjadi satu huruf bersyaddah (ibdal dan idgham). Sebahagian kitab menulis اِدَّكَرَ atau اِتَّأَرَ; kamus ini menulis اِذَّكَرَ."
				}
			}
			notes = append(notes, Note{Rule: "Ibdal wazan اِفْتَعَلَ", Text: text, Examples: []Example{show(table.Past[0].Text), show(table.Noun)}})
		}
	}
	return notes
}

func (verb Verb) ajwafNote(table Table) Note {
	first, middle, last := verb.firstLetter(), verb.middleLetter(), verb.lastLetter()
	note := Note{
		Rule: "Ajwaf: huruf tengah illah",
		Text: "Huruf tengah akar ialah wau atau ya. Ia berbaris dan huruf sebelumnya berbaris fathah, maka ia bertukar menjadi alif. Apabila huruf akhir bersukun, alif itu dibuang kerana dua huruf mati tidak boleh bertemu (iltiqa' sakinain); baris huruf pertama menunjukkan asal huruf yang dibuang.",
		Examples: []Example{show(table.Past[0].Text), show(cellOf(table.Past, "1s")), show(table.Present[0].Text),
			show(cellOf(table.Jussive, "3ms"))},
	}
	if verb.Form == 1 && middle != unknownWeakLetter {
		note.Examples[0].Before = verb.original(first, arabic.Fatha, middle, arabic.Fatha, last, arabic.Fatha)
		note.Examples[1].Before = verb.original(first, arabic.Fatha, middle, arabic.Fatha, last, arabic.Sukun, arabic.Ta,
			arabic.Damma)
	}
	return note
}

// passiveNote explains the passive, and how a weak letter changes in it.
func (verb Verb) passiveNote(table Table) Note {
	first, middle, last := verb.firstLetter(), verb.middleLetter(), verb.lastLetter()
	note := Note{
		Rule: "Fi'il majhul",
		Text: "Untuk membentuk fi'il majhul (pasif), huruf berbaris sebelum 'ain fi'il diberi dhammah dan 'ain fi'il diberi kasrah dalam madi; dalam mudari', huruf awalnya diberi dhammah dan 'ain fi'il diberi fathah. Majhul hanya untuk kata kerja yang menerima objek.",
		Examples: []Example{
			{Before: table.Past[0].Text, After: table.PassivePast[0].Text},
			{Before: table.Present[0].Text, After: table.PassivePresent[0].Text},
		},
	}
	switch {
	case verb.Kind == Ajwaf && verb.Form == 1:
		note.Text += " Bagi ajwaf, kasrah huruf tengah dipindah ke huruf pertama dan huruf tengah menjadi ya; dalam mudari' ia menjadi alif."
		if middle != unknownWeakLetter {
			note.Examples[0].Before = verb.original(first, arabic.Damma, middle, arabic.Kasra, last, arabic.Fatha)
		}
	case verb.Kind == Naqis:
		note.Text += " Bagi naqis, huruf akhir selepas kasrah ditulis ya dalam madi, dan alif maqsurah dalam mudari'."
		if verb.Form == 1 && last == arabic.Waw {
			note.Examples[0].Before = verb.original(first, arabic.Damma, middle, arabic.Kasra, last, arabic.Fatha)
		}
	}
	return note
}

func (verb Verb) naqisNote(table Table) Note {
	text := "Huruf akhir akar ialah wau atau ya. Ia berubah mengikut dhamir: menjadi alif atau alif maqsurah selepas fathah, kekal sebelum ـتُ dan ـنَا, dan gugur sebelum wau jamak. Dalam majzum dan amr ia gugur sama sekali."
	if verb.kindName() == Lafif {
		text = "Kata kerja ini lafif: ada dua huruf illah. " + text
		if verb.DropsWaw {
			text += " Wau di awal gugur dalam mudari' seperti mithal, jadi amrnya tinggal satu huruf."
		}
		if verb.middleLetter() == arabic.Ya {
			text += " Huruf tengahnya ya, dan alif maqsurah selepas ya ditulis alif biasa supaya dua bentuk ya tidak bertemu: يَحْيَا, bukan يَحْيَى."
		}
	}
	note := Note{
		Rule: "Naqis: huruf akhir illah",
		Text: text,
		Examples: []Example{show(table.Past[0].Text), show(cellOf(table.Past, "1s")), show(cellOf(table.Past, "3mp")),
			show(table.Present[0].Text), {Before: table.Present[0].Text, After: cellOf(table.Jussive, "3ms")},
			show(table.Imperative[0].Text)},
	}
	if verb.Form == 1 && verb.PastVowel == arabic.Fatha && verb.lastLetter() != unknownWeakLetter {
		note.Examples[0].Before = verb.original(verb.firstLetter(), arabic.Fatha, verb.middleLetter(), arabic.Fatha,
			verb.lastLetter(), arabic.Fatha)
	}
	return note
}

func (verb Verb) imperativeNote(table Table) Note {
	text := "Amr dibentuk daripada mudari' majzum bagi orang kedua: buang huruf ت di awalnya. Jika huruf seterusnya bersukun, tambah hamzah wasl di depan (berbaris dhammah jika 'ain fi'il mudari' berdhammah, kasrah jika tidak); jika berbaris, tiada hamzah."
	if verb.Form == 4 {
		text = "Amr wazan أَفْعَلَ dibentuk daripada mudari' majzum, dengan hamzah qath' berbaris fathah di awalnya (أَ)."
	}
	return Note{
		Rule:     "Amr (perintah)",
		Text:     text,
		Examples: []Example{{Before: cellOf(table.Jussive, "2ms"), After: table.Imperative[0].Text}},
	}
}

func (verb Verb) moodNote(table Table) Note {
	return Note{
		Rule: "Mansub dan majzum",
		Text: "Selepas لَنْ (mansub), dhammah di hujung menjadi fathah; selepas لَمْ (majzum), ia menjadi sukun. Bagi dhamir yang berakhir dengan nun (ـانِ، ـونَ، ـينَ), nun itu gugur. Nun perempuan jamak (ـنَ) tidak berubah.",
		Examples: []Example{
			{Before: table.Present[0].Text, After: table.Subjunctive[0].Text},
			{Before: table.Present[0].Text, After: table.Jussive[0].Text},
			{Before: cellOf(table.Present, "3mp"), After: cellOf(table.Jussive, "3mp")},
		},
	}
}

// heardFormsNote explains what the rules do not make for a bare verb: which words come from it is learnt by hearing, but the
// patterns they come in are few. Only patterns are named, with words that belong to other verbs, so no word is made up.
func heardFormsNote() Note {
	return Note{
		Rule: "Bentuk sama'i",
		Text: "Beberapa kata nama daripada kata kerja thulathi tidak mengikut satu kaedah tetap, jadi enjin tidak menjananya. " +
			"Masdar biasanya pada wazan فَعْل (فَتْح)، فُعُول (جُلُوس)، فِعَالَة (كِتَابَة)، فَعَل (طَلَب)، فِعَال (قِتَال) atau فُعْل (شُكْر). " +
			"Sifat musyabbahah (sifat yang tetap) biasanya فَعِيل (كَرِيم)، فَعِل (فَرِح)، فَعْلَان (عَطْشَان)، أَفْعَل (أَحْمَر) atau فَعْل (سَهْل). " +
			"Sighah mubalaghah (sangat banyak berbuat) biasanya فَعَّال (كَذَّاب)، فَعُول (شَكُور) atau مِفْعَال (مِعْطَاء). " +
			"Perkataan yang betul bagi kata kerja ini perlu dicari dalam kamus, bukan diteka daripada wazan.",
	}
}

func (verb Verb) nounNote(table Table) Note {
	text := "Ism fa'il ialah pelaku dan ism maf'ul ialah yang dikenakan perbuatan."
	if verb.Form == 1 {
		text += " Masdar thulathi mujarrad tidak dijana kerana ia sama'i (didengar daripada orang Arab), contohnya كِتَابَة، جُلُوس، فَتْح."
	} else {
		text += " Masdar wazan mazid mengikut kaedah wazannya."
	}
	text += " Ism alat (alat perbuatan) juga sama'i, biasanya pada wazan مِفْعَال، مِفْعَل atau مِفْعَلَة, jadi ia tidak dijana."
	text += " Masdar mimi (masdar bermula dengan mim) mengikut wazan مَفْعَل bagi thulathi (مَفْعِل bagi mithal), dan sama bentuknya dengan ism maf'ul bagi mazid; ia sering sama tulisan dengan ism makan dan zaman."
	examples := []Example{}
	for _, form := range []string{table.Active, table.Passive, table.Noun, table.Place, table.MimiMasdar} {
		if form != "" {
			examples = append(examples, show(form))
		}
	}
	return Note{Rule: "Kata nama daripada kata kerja", Text: text, Examples: examples}
}

// emphaticNote explains the emphatic nun with forms of the verb's own table.
func emphaticNote(table Table) Note {
	examples := []Example{}
	for _, personKey := range []string{"3ms", "3mp", "2fs", "3fp"} {
		if before, after := cellOf(table.Present, personKey), cellOf(table.Emphatic.Present, personKey); after != "" {
			examples = append(examples, Example{Before: before, After: after})
		}
	}
	if imperative := cellOf(table.Emphatic.Imperative, "2ms"); imperative != "" {
		examples = append(examples, Example{Before: cellOf(table.Imperative, "2ms"), After: imperative})
	}
	return Note{
		Rule:     "Nun taukid",
		Text:     "Nun taukid menguatkan mudari' (selalunya selepas lam sumpah: لَيَفْعَلَنَّ) dan amr. Nun berat (thaqilah) bersyaddah, nun ringan (khafifah) bersukun. Ia dibina daripada mudari' mansub: bagi seorang dan dua orang, baris akhirnya fathah atau alif; bagi jamak lelaki, wau jamak gugur dan tinggal dhammah; bagi seorang perempuan, ya gugur dan tinggal kasrah; bagi jamak perempuan, alif ditambah sebelum nun. Nun ringan tidak dipakai bagi dua orang dan jamak perempuan.",
		Examples: examples,
	}
}
