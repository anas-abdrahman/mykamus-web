package syntax

import "strings"

// Class is the kind of word (golongan kata) a part of a sentence is, as Tatabahasa Dewan names them.
type Class string

const (
	ClassNoun        Class = "noun"
	ClassVerb        Class = "verb"
	ClassPronoun     Class = "pronoun"
	ClassPreposition Class = "preposition"
	ClassConjunction Class = "conjunction"
	ClassAuxiliary   Class = "auxiliary"
	ClassIntensifier Class = "intensifier"
	ClassNegation    Class = "negation"
	ClassQuantifier  Class = "quantifier"
	ClassClassifier  Class = "classifier"
	ClassQuestion    Class = "question"
)

// Voice is whether the subject does the action (aktif: menulis) or has it done to it (pasif: ditulis).
type Voice string

const (
	VoiceActive  Voice = "active"
	VoicePassive Voice = "passive"
)

// Aspect is what a kata bantu aspek says of the action: done (telah), going on (sedang), to come (akan), done before
// (pernah), or not yet (belum).
type Aspect string

const (
	AspectCompleted   Aspect = "completed"
	AspectOngoing     Aspect = "ongoing"
	AspectFuture      Aspect = "future"
	AspectExperienced Aspect = "experienced"
	AspectNotYet      Aspect = "not_yet"
)

// The words of the closed classes, which a teacher can read and add to. A word in more than one keeps the first.
const (
	pronounWords = "saya aku beta patik kami kita engkau kau kamu awak anda dia ia beliau baginda mereka"
	// firstAndSecondWords are the pronouns of the first and second person, which a passive in di- does not take.
	firstAndSecondWords = "saya aku kami kita engkau kau kamu awak anda"
	prepositionWords    = "di ke dari daripada kepada pada untuk bagi dengan oleh tentang terhadap hingga sehingga " +
		"sejak demi seperti bagai umpama tanpa menerusi melalui mengenai"
	conjunctionWords = "dan atau tetapi serta lalu kerana sebab jika kalau apabila ketika semasa sambil supaya agar " +
		"walaupun meskipun sungguhpun bahawa yang"
	modalWords        = "mahu hendak ingin boleh dapat harus mesti perlu"
	intensifierWords  = "sangat amat terlalu paling agak sekali benar nian"
	negationWords     = "tidak tak bukan tiada jangan"
	quantifierWords   = "banyak beberapa semua segala para pelbagai berbagai setiap tiap-tiap kesemua sejumlah aneka"
	classifierWords   = "orang buah ekor biji helai batang keping butir pucuk utas kuntum tangkai bilah"
	questionWords     = "apa siapa mana bila bagaimana mengapa kenapa berapa"
	reduplicatedWords = "kanak-kanak kupu-kupu rama-rama labah-labah biri-biri kura-kura anai-anai cumi-cumi " +
		"ubur-ubur lumba-lumba undang-undang paru-paru mata-mata oleh-oleh layang-layang kunang-kunang " +
		"agar-agar gula-gula jari-jari kisi-kisi langit-langit pura-pura tiba-tiba kadang-kadang " +
		"masing-masing baik-baik awak-awak"
)

var (
	pronouns       = wordSet(pronounWords)
	firstAndSecond = wordSet(firstAndSecondWords)
	prepositions   = wordSet(prepositionWords)
	conjunctions   = wordSet(conjunctionWords)
	modals         = wordSet(modalWords)
	intensifiers   = wordSet(intensifierWords)
	negations      = wordSet(negationWords)
	// quantifiers are the kata bilangan that already say many, so the noun after them is not doubled.
	quantifiers = wordSet(quantifierWords)
	classifiers = wordSet(classifierWords)
	questions   = wordSet(questionWords)
	// reduplicated are the words that are always written doubled (kanak-kanak, kupu-kupu): doubling does not make
	// them many, so they may follow a quantifier.
	reduplicated = wordSet(reduplicatedWords)
	// aspects are the kata bantu aspek and what each says.
	aspects = map[string]Aspect{"telah": AspectCompleted, "sudah": AspectCompleted, "sedang": AspectOngoing,
		"tengah": AspectOngoing, "masih": AspectOngoing, "akan": AspectFuture, "pernah": AspectExperienced,
		"belum": AspectNotYet}
	// classifierPrefix is se- of a classifier with one: seorang, sebuah.
	classifierPrefix = "se"
)

// The words the engine reads by name.
const (
	wordSekali   = "sekali"
	wordOleh     = "oleh"
	wordDari     = "dari"
	wordDaripada = "daripada"
	hyphen       = "-"
)

// leadingIntensifiers are the kata penguat written before the word they strengthen, which sekali after it repeats.
var leadingIntensifiers = wordSet("sangat amat terlalu paling")

// notIntensifyingSekali are the words after sekali that make it mean once, not very: sekali lagi, sekali gus.
var notIntensifyingSekali = wordSet("lagi gus pun sahaja")

// takesDaripada are the words after which dari is daripada: lebih daripada, berbeza daripada, terdiri daripada.
var takesDaripada = wordSet("lebih kurang berbeza berlainan terdiri bebas")

// comparing are the words of a comparison, which take daripada after the adjective too: lebih besar daripada.
var comparing = wordSet("lebih kurang")

// placesAndTimes are the words after dari that make it a place or a time, even in a comparison: lebih awal dari pagi.
var placesAndTimes = wordSet("sini situ sana mana atas bawah luar dalam jauh dekat pagi petang malam semalam tadi " +
	"dahulu dulu kecil")

// wordSet is the words of a text, one per space.
func wordSet(text string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(text) {
		set[word] = true
	}
	return set
}
