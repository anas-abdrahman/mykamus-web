package balaghah

import "app/modules/linguistics/engine"

// Style is an uslub of balaghah that a sentence shows by a sign in its words.
type Style string

// The styles of ma'ani: the kinds of insya' talabi, taukid and qasr.
const (
	StyleIstifham Style = "istifham"
	StyleAmr      Style = "amr"
	StyleNahy     Style = "nahy"
	StyleNida     Style = "nida"
	StyleTamanni  Style = "tamanni"
	StyleTarajji  Style = "tarajji"
	StyleTaukid   Style = "taukid"
	StyleQasr     Style = "qasr"
)

// The style of bayan: tasybih by its tool.
const StyleTasybih Style = "tasybih"

// The styles of badi'.
const (
	StyleTibaq Style = "tibaq"
	StyleJinas Style = "jinas"
	StyleSaja  Style = "saja"
)

// styleOrder is the order a word's styles are written in when it has more than one.
var styleOrder = []Style{StyleIstifham, StyleAmr, StyleNahy, StyleNida, StyleTamanni, StyleTarajji, StyleTaukid,
	StyleQasr, StyleTasybih, StyleTibaq, StyleJinas, StyleSaja}

// insya are the styles that make a sentence insya' talabi: it asks for something, so it is neither true nor false.
var insya = map[Style]bool{StyleIstifham: true, StyleAmr: true, StyleNahy: true, StyleNida: true, StyleTamanni: true,
	StyleTarajji: true}

// Sentence is what a sentence is in ma'ani: insya', or khabar of one of three degrees by how many times it is
// emphasised, for a listener who has no doubt (ibtida'i), who doubts (talabi), or who denies (inkari).
type Sentence string

const (
	SentenceInsya         Sentence = "insya"
	SentenceKhabarIbtidai Sentence = "khabar_ibtidai"
	SentenceKhabarTalabi  Sentence = "khabar_talabi"
	SentenceKhabarInkari  Sentence = "khabar_inkari"
)

// The emphases a khabar needs for each degree past ibtida'i.
const (
	talabiEmphases = 1
	inkariEmphases = 2
)

// manyStyles joins the styles of a word that has more than one.
const manyStyles = "+"

// The explanations of the engine's notes, in Malay with the Arabic terms, each with the words it is about.
const (
	explainSentence   = "Jenis ayat: %s"
	explainTaukid     = "Alat taukid (تَوْكِيدٌ): %s."
	explainQasrInnama = "Qasr (قَصْرٌ) dengan إِنَّمَا: hukum dikhususkan kepada yang disebut selepasnya."
	explainQasrNafi   = "Qasr (قَصْرٌ) dengan nafi dan istithna' (%s … إِلَّا): hukum dikhususkan kepada yang " +
		"disebut selepas إِلَّا."
	explainTasybih = "Tasybih (تَشْبِيهٌ) dengan alat %s: sesuatu disamakan dengan %s. Musyabbah dan wajh syabah " +
		"ditanda guru."
	explainTibaqIjab = "Tibaq ijab (طِبَاقُ الْإِيجَابِ): dua perkataan yang berlawanan makna, %s dan %s."
	explainTibaqSalb = "Tibaq salb (طِبَاقُ السَّلْبِ): perkataan yang sama, sekali positif dan sekali dinafikan, %s."
	explainJinas     = "Jinas tidak tam (جِنَاسٌ غَيْرُ تَامٍّ): dua perkataan yang hampir sama hurufnya, berbeza " +
		"satu huruf, %s dan %s."
	explainSaja = "Saja' (سَجْعٌ): ungkapan yang berturutan berakhir dengan bunyi yang sama, %s."
)

// FeatureStyle is the styles a word carries, joined with + when more than one; FeatureSentence is, on the first word
// of each sentence, what the sentence is; FeaturePart is the part of a tasybih a word is.
const (
	FeatureStyle    engine.Feature = "style"
	FeatureSentence engine.Feature = "sentence"
	FeaturePart     engine.Feature = "part"
)

// The parts of a tasybih the engine finds: its tool (adat) and what something is likened to (musyabbah bih). The
// musyabbah and the likeness (wajh syabah) depend on meaning: a teacher marks them.
const (
	PartAdat         = "adat"
	PartMusyabbahBih = "musyabbah_bih"
)

// The rules of the engine's notes, one for each style and one for what a sentence is.
const (
	RuleSentence engine.Rule = "ar.balaghah.sentence"
	RuleStyle    engine.Rule = "ar.balaghah.style"
)

// styleNotes explain each style of insya' to a learner, in Malay with the Arabic term.
var styleNotes = map[Style]string{
	StyleIstifham: "Istifham (اِسْتِفْهَامٌ): ayat tanya, insya' talabi.",
	StyleAmr:      "Amr (أَمْرٌ): ayat perintah, insya' talabi.",
	StyleNahy:     "Nahy (نَهْيٌ): larangan dengan لَا dan fi'il mudhari' majzum, insya' talabi.",
	StyleNida:     "Nida' (نِدَاءٌ): seruan, insya' talabi.",
	StyleTamanni:  "Tamanni (تَمَنِّي): angan-angan dengan لَيْتَ, sesuatu yang mustahil atau sukar dicapai.",
	StyleTarajji:  "Tarajji (تَرَجِّي): harapan dengan لَعَلَّ, sesuatu yang boleh dicapai.",
}

// sentenceNotes explain what each kind of sentence is.
var sentenceNotes = map[Sentence]string{
	SentenceInsya: "insya' (إِنْشَاءٌ): ayat yang meminta sesuatu, tidak boleh dikatakan benar atau dusta.",
	SentenceKhabarIbtidai: "khabar ibtida'i (اِبْتِدَائِيٌّ): tanpa alat taukid, untuk pendengar yang tidak " +
		"ragu-ragu.",
	SentenceKhabarTalabi: "khabar talabi (طَلَبِيٌّ): satu alat taukid, untuk pendengar yang ragu-ragu.",
	SentenceKhabarInkari: "khabar inkari (إِنْكَارِيٌّ): dua alat taukid atau lebih, untuk pendengar yang " +
		"menafikan.",
}
