package models

// The enums of nahwu: what the nahwu engine reads of each word of an Arabic sentence and what a teacher confirms. The
// database allows exactly these values; their Malay and Arabic names are in the nahwu engine (package nahwu).

// GrammarWordType is the kind of an Arabic word: isim, fi'il or harf.
type GrammarWordType string

const (
	WordIsm  GrammarWordType = "ism"
	WordFiil GrammarWordType = "fiil"
	WordHarf GrammarWordType = "harf"
)

// GrammarWordTypes are all the kinds of Arabic word.
func GrammarWordTypes() []GrammarWordType { return []GrammarWordType{WordIsm, WordFiil, WordHarf} }

// GrammarRole is a word's place in the sentence (mahall), which gives its case.
type GrammarRole string

const (
	RoleMubtada    GrammarRole = "mubtada"
	RoleKhabar     GrammarRole = "khabar"
	RoleFail       GrammarRole = "fail"
	RoleMafulBih   GrammarRole = "maful_bih"
	RoleMajrur     GrammarRole = "majrur"
	RoleMudafIlayh GrammarRole = "mudaf_ilayh"
	RoleBadal      GrammarRole = "badal"
	RoleHarfJar    GrammarRole = "harf_jar"
	RoleFiilMadi   GrammarRole = "fiil_madi"
	RoleFiilMudari GrammarRole = "fiil_mudari"
	RoleFiilAmr    GrammarRole = "fiil_amr"
)

// GrammarRoles are all the places a word may have, in the order a teacher picks from them.
func GrammarRoles() []GrammarRole {
	return []GrammarRole{RoleMubtada, RoleKhabar, RoleFiilMadi, RoleFiilMudari, RoleFiilAmr, RoleFail, RoleMafulBih,
		RoleHarfJar, RoleMajrur, RoleMudafIlayh, RoleBadal}
}

// CaseState is a word's case (hukum): the four of i'rab, or mabni when its ending never changes.
type CaseState string

const (
	CaseMarfu  CaseState = "marfu"
	CaseMansub CaseState = "mansub"
	CaseMajrur CaseState = "majrur"
	CaseMajzum CaseState = "majzum"
	CaseMabni  CaseState = "mabni"
)

// CaseStates are all the cases.
func CaseStates() []CaseState {
	return []CaseState{CaseMarfu, CaseMansub, CaseMajrur, CaseMajzum, CaseMabni}
}

// CaseSign is what shows a word's case (alamah), or the mark a mabni word is built on.
type CaseSign string

const (
	SignDamma   CaseSign = "damma"
	SignFatha   CaseSign = "fatha"
	SignKasra   CaseSign = "kasra"
	SignSukun   CaseSign = "sukun"
	SignAlif    CaseSign = "alif"
	SignWaw     CaseSign = "waw"
	SignYa      CaseSign = "ya"
	SignNunKept CaseSign = "nun"
)

// CaseSigns are all the signs.
func CaseSigns() []CaseSign {
	return []CaseSign{SignDamma, SignFatha, SignKasra, SignSukun, SignAlif, SignWaw, SignYa, SignNunKept}
}

// SignKind is whether a sign is written (zahir) or only understood (muqaddar), and why it cannot be written.
type SignKind string

const (
	SignWritten SignKind = "zahir"
	// SignImpossible cannot be said on an alif (ta'adhdhur): الْفَتَى، مُوسَى.
	SignImpossible SignKind = "taadhdhur"
	// SignHeavy is a damma or kasra too heavy on a ya after kasra (thiqal): الْقَاضِي.
	SignHeavy SignKind = "thiqal"
)

// SignKinds are all the kinds of sign.
func SignKinds() []SignKind { return []SignKind{SignWritten, SignImpossible, SignHeavy} }

// SentenceSource is where a sentence for nahwu comes from.
type SentenceSource string

const (
	SourceTeacher  SentenceSource = "teacher"
	SourceQuran    SentenceSource = "quran"
	SourceHadith   SentenceSource = "hadith"
	SourceTextbook SentenceSource = "textbook"
)

// SentenceSources are all the sources, the owner's first choices first: sentences teachers write, and the Quran.
func SentenceSources() []SentenceSource {
	return []SentenceSource{SourceTeacher, SourceQuran, SourceHadith, SourceTextbook}
}

// ReviewDecision is what a teacher decides of a sentence's i'rab.
type ReviewDecision string

const (
	DecisionApprove ReviewDecision = "approve"
	DecisionReject  ReviewDecision = "reject"
)

// ReviewDecisions are all the decisions.
func ReviewDecisions() []ReviewDecision { return []ReviewDecision{DecisionApprove, DecisionReject} }

// The levels of nahwu (pelan-nahwu.md), from mubtada' and khabar to i'rab taqdiri, and how many teachers approve a
// sentence before learners see it (the owner's choice: two).
const (
	FirstGrammarLevel  = 1
	LastGrammarLevel   = 8
	ApprovalsToPublish = 2
)
