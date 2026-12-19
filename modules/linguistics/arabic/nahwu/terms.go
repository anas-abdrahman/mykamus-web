package nahwu

import "app/models"

// This file names every term of nahwu the engine uses: an identifier for code and gold sets, the Malay name a learner
// reads (Malay first, as the owner chose), and the Arabic a kitab writes. It is a table a teacher reads, so the Arabic
// is typed out.

// The kinds, places, cases and signs are the enums of package models, which the database checks too.
type (
	WordType = models.GrammarWordType
	Role     = models.GrammarRole
	State    = models.CaseState
	Sign     = models.CaseSign
	SignKind = models.SignKind
)

// The values the engine leaves empty when it does not know them.
const (
	NoRole  Role  = ""
	NoState State = ""
	NoSign  Sign  = ""
)

// term is how a learner and a kitab name one thing.
type term struct {
	Malay  string
	Arabic string
}

var roleTerms = map[Role]term{
	models.RoleMubtada:    {"Mubtada'", "مُبْتَدَأٌ"},
	models.RoleKhabar:     {"Khabar", "خَبَرٌ"},
	models.RoleFail:       {"Fa'il", "فَاعِلٌ"},
	models.RoleMafulBih:   {"Maf'ul bih", "مَفْعُولٌ بِهِ"},
	models.RoleMajrur:     {"Isim majrur", "اسْمٌ مَجْرُورٌ"},
	models.RoleMudafIlayh: {"Mudhaf ilaih", "مُضَافٌ إِلَيْهِ"},
	models.RoleBadal:      {"Badal", "بَدَلٌ"},
	models.RoleHarfJar:    {"Huruf jar", "حَرْفُ جَرٍّ"},
	models.RoleFiilMadi:   {"Fi'il madhi", "فِعْلٌ مَاضٍ"},
	models.RoleFiilMudari: {"Fi'il mudhari'", "فِعْلٌ مُضَارِعٌ"},
	models.RoleFiilAmr:    {"Fi'il amar", "فِعْلُ أَمْرٍ"},
}

var stateTerms = map[State]term{
	models.CaseMarfu:  {"marfu'", "مَرْفُوعٌ"},
	models.CaseMansub: {"manshub", "مَنْصُوبٌ"},
	models.CaseMajrur: {"majrur", "مَجْرُورٌ"},
	models.CaseMajzum: {"majzum", "مَجْزُومٌ"},
	models.CaseMabni:  {"mabni", "مَبْنِيٌّ"},
}

// stateNouns name the case in "the sign of its …" (عَلَامَةُ رَفْعِهِ), and places name it in "in the place of …" (فِي
// مَحَلِّ رَفْعٍ), said of a mabni word.
var (
	stateNouns = map[State]string{
		models.CaseMarfu: "رَفْعِهِ", models.CaseMansub: "نَصْبِهِ", models.CaseMajrur: "جَرِّهِ", models.CaseMajzum: "جَزْمِهِ",
	}
	places = map[State]string{
		models.CaseMarfu: "رَفْعٍ", models.CaseMansub: "نَصْبٍ", models.CaseMajrur: "جَرٍّ", models.CaseMajzum: "جَزْمٍ",
	}
)

var signTerms = map[Sign]term{
	models.SignDamma:   {"dhammah", "الضَّمَّةُ"},
	models.SignFatha:   {"fathah", "الْفَتْحَةُ"},
	models.SignKasra:   {"kasrah", "الْكَسْرَةُ"},
	models.SignSukun:   {"sukun", "السُّكُونُ"},
	models.SignAlif:    {"alif", "الْأَلِفُ"},
	models.SignWaw:     {"waw", "الْوَاوُ"},
	models.SignYa:      {"ya", "الْيَاءُ"},
	models.SignNunKept: {"tsubut nun", "ثُبُوتُ النُّونِ"},
}

// roleReasons say in Malay why a noun has its role, for a learner.
var roleReasons = map[Role]string{
	models.RoleMubtada:    "isim di awal jumlah ismiyyah",
	models.RoleKhabar:     "yang memberitahu tentang mubtada'",
	models.RoleFail:       "pelaku bagi fi'il sebelumnya",
	models.RoleMafulBih:   "yang dikenakan perbuatan fi'il",
	models.RoleMajrur:     "isim selepas huruf jar",
	models.RoleMudafIlayh: "isim yang disandarkan kepada isim sebelumnya (idhafah)",
	models.RoleBadal:      "isim selepas isim isyarah, mengikut i'rabnya",
	models.RoleHarfJar:    "mabni, menjadikan isim selepasnya majrur",
}

// builtOn names the mark a mabni word is built on (مَبْنِيٌّ عَلَى السُّكُونِ).
var builtOn = map[Sign]string{
	models.SignSukun: "السُّكُونِ", models.SignFatha: "الْفَتْحِ", models.SignDamma: "الضَّمِّ", models.SignKasra: "الْكَسْرِ",
}

// signKindTerms say where a sign is: on the last letter, or understood on it, and why.
var signKindTerms = map[SignKind]term{
	models.SignWritten: {"zahir", "الظَّاهِرَةُ عَلَى آخِرِهِ"},
	models.SignImpossible: {
		"muqaddar kerana ta'azzur",
		"الْمُقَدَّرَةُ عَلَى آخِرِهِ مَنَعَ مِنْ ظُهُورِهَا التَّعَذُّرُ"},
	models.SignHeavy: {"muqaddar kerana tsiqal", "الْمُقَدَّرَةُ عَلَى آخِرِهِ مَنَعَ مِنْ ظُهُورِهَا الثِّقَلُ"},
}

// The reasons a letter is the sign: the word is a dual or a sound masculine plural.
const (
	becauseDual   = "لِأَنَّهُ مُثَنًّى"
	becausePlural = "لِأَنَّهُ جَمْعُ مُذَكَّرٍ سَالِمٌ"
	// becauseFiveVerbs is the reason of the nun kept: the present is one of the five verbs.
	becauseFiveVerbs = "لِأَنَّهُ مِنَ الْأَفْعَالِ الْخَمْسَةِ"
)

// Other words of the i'rab text.
const (
	signOf             = "وَعَلَامَةُ"
	builtOnWord        = "عَلَى"
	inPlaceOf          = "فِي مَحَلِّ"
	noPlace            = "لَا مَحَلَّ لَهُ مِنَ الْإِعْرَابِ"
	attachedPronoun    = "وَالْفَاعِلُ ضَمِيرٌ مُتَّصِلٌ"
	hiddenPronoun      = "وَالْفَاعِلُ ضَمِيرٌ مُسْتَتِرٌ"
	majrurBy           = "بِـ"
	demonstrativeNoun  = "اسْمُ إِشَارَةٍ"
	separatePronoun    = "ضَمِيرٌ مُنْفَصِلٌ"
	indeclinableAdverb = "ظَرْفٌ"
	andIsMudaf         = "وَهُوَ مُضَافٌ"
)

var wordTypeTerms = map[WordType]term{
	models.WordIsm:  {"Isim", "اسْمٌ"},
	models.WordFiil: {"Fi'il", "فِعْلٌ"},
	models.WordHarf: {"Huruf", "حَرْفٌ"},
}

// Option is one value a teacher picks from, with how a learner and a kitab name it.
type Option struct {
	Value  string `json:"value"`
	Malay  string `json:"malay"`
	Arabic string `json:"arabic"`
}

// Options are the values of every list a teacher picks from when writing a word's i'rab, in the order of the enums.
type Options struct {
	WordTypes []Option `json:"word_types"`
	Roles     []Option `json:"roles"`
	States    []Option `json:"states"`
	Signs     []Option `json:"signs"`
	SignKinds []Option `json:"sign_kinds"`
}

// AllOptions names every word type, role, case, sign and kind of sign.
func AllOptions() Options {
	return Options{
		WordTypes: optionsOf(models.GrammarWordTypes(), wordTypeTerms),
		Roles:     optionsOf(models.GrammarRoles(), roleTerms),
		States:    optionsOf(models.CaseStates(), stateTerms),
		Signs:     optionsOf(models.CaseSigns(), signTerms),
		SignKinds: optionsOf(models.SignKinds(), signKindTerms),
	}
}

func optionsOf[Value ~string](values []Value, terms map[Value]term) []Option {
	options := make([]Option, len(values))
	for index, value := range values {
		options[index] = optionOf(value, terms)
	}
	return options
}

// WordNames are the names of a word's i'rab, as a learner reads them, and why it has its role.
type WordNames struct {
	WordType Option `json:"word_type"`
	Role     Option `json:"role"`
	State    Option `json:"state"`
	Sign     Option `json:"sign"`
	SignKind Option `json:"sign_kind"`
	Reason   string `json:"reason"`
}

// NamesOf names the i'rab a teacher confirmed of a word. A value the word lacks has an empty name.
func NamesOf(word models.SentenceWord) WordNames {
	return WordNames{
		WordType: optionOf(word.WordType, wordTypeTerms), Role: optionOf(word.Role, roleTerms),
		State: optionOf(word.State, stateTerms), Sign: optionOf(word.Sign, signTerms),
		SignKind: optionOf(word.SignKind, signKindTerms), Reason: roleReasons[word.Role],
	}
}

func optionOf[Value ~string](value Value, terms map[Value]term) Option {
	return Option{Value: string(value), Malay: terms[value].Malay, Arabic: terms[value].Arabic}
}
