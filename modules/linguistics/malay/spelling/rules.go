package spelling

import "strings"

// This file holds what the Malay spelling engine checks against, as Pedoman Umum Ejaan Bahasa Melayu and Tatabahasa
// Dewan give it. They are tables a teacher reads and adds to, so the words are written out.

// The words of the rules.
const (
	prepositionDi = "di"
	prepositionKe = "ke"
	particlePun   = "pun"
)

// boundParticles are the particles written joined to the word before them (apakah, bacalah, apatah).
var boundParticles = wordSet("lah kah tah")

// places are the words of place and direction that di and ke, as prepositions, stand apart from: di sini, ke dalam,
// di antara. ke luar is left out: keluar (to go out) is a word of its own.
var places = wordSet("sini situ sana mana atas bawah dalam luar antara sebelah hadapan depan belakang tepi tengah " +
	"samping sekitar kalangan seberang tempat")

// notAfterKe are the places that, joined to ke, make a word of their own.
var notAfterKe = wordSet("luar")

// joinedPun are the words pun is written joined to, as conjunctions (walaupun, meskipun); after any other word pun
// stands apart (saya pun, apa pun).
var joinedPun = wordSet("adapun andaipun ataupun bagaimanapun biarpun kalaupun kendatipun lagipun mahupun meskipun " +
	"sekalipun sungguhpun walaupun")

// commonMistakeTable is each spelling learners often write, and the standard one. A spelling of two words stands for
// two words written apart; the standard one may be one word, or two.
const commonMistakeTable = `
merubah|mengubah
dirubah|diubah
memperolehi|memperoleh
diperolehi|diperoleh
menyintai|mencintai
resiko|risiko
kwaliti|kualiti
kwantiti|kuantiti
nasehat|nasihat
analisa|analisis
praktek|praktik
aktifiti|aktiviti
sistim|sistem
tehnik|teknik
tehnologi|teknologi
karena|kerana
mencoba|mencuba
telepon|telefon
universitas|universiti
sekedar|sekadar
jadwal|jadual
kebanyakkan|kebanyakan
kendaraan|kenderaan
ijasah|ijazah
hakekat|hakikat
rejeki|rezeki
niscaya|nescaya
atlit|atlet
ugama|agama
samada|sama ada
terimakasih|terima kasih
matapelajaran|mata pelajaran
tanggung jawab|tanggungjawab
kerja sama|kerjasama
suka rela|sukarela
warga negara|warganegara
jawatan kuasa|jawatankuasa
setia usaha|setiausaha
bumi putera|bumiputera
`

// commonMistakes are the common mistakes by how they are written, in lower case.
var commonMistakes = readPairs(commonMistakeTable)

// readPairs reads a table of pairs, one to a line, written wrong|right.
func readPairs(table string) map[string]string {
	pairs := map[string]string{}
	for line := range strings.Lines(table) {
		wrong, right, found := strings.Cut(strings.TrimSpace(line), "|")
		if found {
			pairs[wrong] = right
		}
	}
	return pairs
}

// wordSet is a set of the words written in text, separated by spaces.
func wordSet(text string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(text) {
		set[word] = true
	}
	return set
}
