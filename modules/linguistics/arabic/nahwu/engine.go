package nahwu

import (
	"fmt"
	"slices"
	"strings"

	"app/models"
	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/sarf"
	"app/modules/linguistics/arabic/wordforms"
	"app/modules/linguistics/engine"
)

// The features a nahwu reading gives of each part of the sentence. Mistake is set on a part the engine finds written
// wrongly.
const (
	FeatureWordType engine.Feature = "word_type"
	FeatureRole     engine.Feature = "role"
	FeatureState    engine.Feature = "state"
	FeatureSign     engine.Feature = "sign"
	FeatureIrab     engine.Feature = "irab"
	FeatureMudaf    engine.Feature = "mudaf"
)

// IsMudaf is the value of FeatureMudaf.
const IsMudaf = "mudaf"

// The rules of the engine's findings.
const (
	RuleSentence engine.Rule = "ar.nahwu.sentence"
	RuleRole     engine.Rule = "ar.nahwu.role"
	// RuleJar is that a noun after a preposition is majrur: the one rule whose breach the engine calls a mistake, as
	// nothing in levels 1 to 3 excuses it.
	RuleJar engine.Rule = "ar.nahwu.jar"
)

// Verbs finds the verb a written word is a form of. wordforms.Index is one, over the dictionary's verbs.
type Verbs interface {
	Find(word string, most int) []wordforms.Match
}

// verbMatches is how many verbs a word is looked up against.
const verbMatches = 6

// verbKinds are the kinds of form that are verbs, and the role each gives; the participles and masdar wordforms also
// finds are nouns.
var verbKinds = map[string]Role{
	wordforms.KindName(wordforms.Past):           models.RoleFiilMadi,
	wordforms.KindName(wordforms.PassivePast):    models.RoleFiilMadi,
	wordforms.KindName(wordforms.Present):        models.RoleFiilMudari,
	wordforms.KindName(wordforms.PassivePresent): models.RoleFiilMudari,
	wordforms.KindName(wordforms.Imperative):     models.RoleFiilAmr,
}

// Engine reads the i'rab of an Arabic sentence of levels 1 to 3 of the plan: mubtada' and khabar, fi'il, fa'il and
// maf'ul bih, and huruf jar and idhafah. It suggests; a teacher confirms. The only mistake it calls is a noun after a
// preposition written not majrur, which it is sure of; every other reading is "likely" or "unknown".
type Engine struct {
	verbs Verbs
}

// New is an engine that finds verbs with verbs; nil reads every word that is not listed as an isim.
func New(verbs Verbs) *Engine { return &Engine{verbs: verbs} }

// Language is Arabic.
func (*Engine) Language() models.Language { return models.LanguageArabic }

// Name is engine.Nahwu.
func (*Engine) Name() engine.Name { return engine.Nahwu }

// part is a segment with what the engine reads of it.
type part struct {
	segment
	Type       WordType
	Role       Role
	State      State
	Sign       Sign
	SignKind   SignKind
	Because    string
	Mudaf      bool
	Confidence engine.Confidence
	// Pronoun is the person of a verb; HiddenFail and AttachedFail say whether its fa'il is a pronoun in it.
	Pronoun      string
	AttachedFail bool
	HiddenFail   bool
	// Place is the state a mabni noun stands in the place of (فِي مَحَلِّ رَفْعٍ).
	Place State
	// JarText is the preposition a majrur noun follows.
	JarText string
	Mistake *engine.Finding
}

// Analyze reads the i'rab of each part of the sentence.
func (nahwu *Engine) Analyze(text string) engine.Result {
	result := engine.Result{Language: nahwu.Language(), Engine: nahwu.Name(), Text: text,
		Readings: []engine.Reading{}, Findings: []engine.Finding{}}
	parts := nahwu.read(segments(text))
	if len(parts) == 0 {
		return result
	}
	result.Findings = append(result.Findings, sentenceNote(text, parts))
	for _, read := range parts {
		result.Readings = append(result.Readings, read.reading())
		if read.Role != NoRole {
			result.Findings = append(result.Findings, engine.Finding{Span: read.Span, Kind: engine.KindNote,
				Rule: RuleRole, Explanation: read.explanation(), Confidence: read.Confidence})
		}
		if read.Mistake != nil {
			result.Findings = append(result.Findings, *read.Mistake)
		}
	}
	return result
}

// read gives each segment its type and role, by the rules of levels 1 to 3, in the order the sentence is read.
func (nahwu *Engine) read(segments []segment) []part {
	parts := make([]part, len(segments))
	verbal := false
	var failTaken, mafulTaken, mubtadaTaken, khabarTaken, afterJar bool
	jarText := ""
	for index, current := range segments {
		read := part{segment: current, Type: models.WordIsm, Confidence: engine.Likely}
		switch {
		case current.Jar != nil:
			read.Type, read.Role, read.Confidence = models.WordHarf, models.RoleHarfJar, engine.Certain
			read.State, read.Sign = models.CaseMabni, current.Jar.BuiltOn
			afterJar, jarText = true, current.Text
		case afterJar:
			read.Role, read.JarText, read.Confidence = models.RoleMajrur, jarText, engine.Certain
			read.settle(models.CaseMajrur)
			read.Mistake = jarMistake(read)
			afterJar = false
		case index > 0 && parts[index-1].takesMudafIlayh() && current.Mabni == nil && current.Jar == nil &&
			(current.Definite || current.Ending.shows(models.CaseMajrur)):
			parts[index-1].Mudaf = true
			read.Role = models.RoleMudafIlayh
			read.settle(models.CaseMajrur)
		case nahwu.readVerb(&read, index == 0):
			if index == 0 {
				verbal = true
			}
			failTaken, mafulTaken = read.AttachedFail, false
		case verbal && !failTaken:
			failTaken = true
			if read.Ending.shows(models.CaseMansub) && !read.Ending.shows(models.CaseMarfu) {
				// A noun in nasb after the verb is its object; the fa'il is the pronoun hidden in the verb.
				read.Role, mafulTaken = models.RoleMafulBih, true
				markHiddenFail(parts[:index])
				read.settle(models.CaseMansub)
				break
			}
			read.Role = models.RoleFail
			read.settle(models.CaseMarfu)
		case verbal && !mafulTaken:
			read.Role, mafulTaken = models.RoleMafulBih, true
			read.settle(models.CaseMansub)
		case !verbal && !mubtadaTaken:
			read.Role, mubtadaTaken = models.RoleMubtada, true
			read.settle(models.CaseMarfu)
		case !verbal && !khabarTaken && index > 0 && parts[index-1].pointsAt() && current.Definite:
			// هَذَا الْكِتَابُ …: the definite noun after a demonstrative is the demonstrative's badal.
			read.Role = models.RoleBadal
			read.settle(models.CaseMarfu)
		case !verbal && !khabarTaken:
			read.Role, khabarTaken = models.RoleKhabar, true
			read.settle(models.CaseMarfu)
		default:
			read.Confidence = engine.Unknown
		}
		parts[index] = read
	}
	return parts
}

// settle gives a noun the state its role asks, with the sign its ending shows; a mabni noun keeps its ending and is
// only in the place of that state.
func (read *part) settle(state State) {
	switch {
	case read.Mabni != nil:
		read.State, read.Sign, read.Place = models.CaseMabni, read.Mabni.BuiltOn, state
	case read.Ending.Kind == models.SignImpossible, read.Ending.Kind == models.SignHeavy && read.Ending.shows(state):
		read.State, read.Sign, read.SignKind = state, vowelOf[state], read.Ending.Kind
	default:
		read.State, read.Sign = state, read.Ending.Sign
		read.SignKind, read.Because = read.Ending.Kind, read.Ending.Because
		if read.Sign == NoSign {
			read.Sign, read.SignKind = vowelOf[state], models.SignWritten
		}
		if !read.Ending.shows(state) && len(read.Ending.States) > 0 {
			read.Confidence = engine.Unknown
		}
	}
}

// pointsAt says whether the part is a demonstrative that is the mubtada', which a definite noun after it explains.
func (read part) pointsAt() bool {
	return read.Role == models.RoleMubtada && read.Mabni != nil && read.Mabni.Kind == demonstrativeNoun
}

// vowelOf is the vowel that shows each state on a singular noun.
var vowelOf = map[State]Sign{
	models.CaseMarfu: models.SignDamma, models.CaseMansub: models.SignFatha, models.CaseMajrur: models.SignKasra,
	models.CaseMajzum: models.SignSukun,
}

// takesMudafIlayh says whether a noun may be the first of an idhafah: no article, no tanwin, and not mabni.
func (read part) takesMudafIlayh() bool {
	return read.Type == models.WordIsm && read.Role != NoRole && read.Mabni == nil && !read.Definite && !read.Tanwin &&
		read.Ending.Because == ""
}

// readVerb says whether the part is a verb the dictionary conjugates, and reads its tense, person and state. A noun
// with the article or tanwin is never looked up. At the start of a sentence, a past the dictionary cannot conjugate
// for want of its present (فَهِمَ) is still read as a past by the rules of sarf; elsewhere such a word may be a noun
// in nasb (قَلَمَ), so it is not.
func (nahwu *Engine) readVerb(read *part, first bool) bool {
	if read.Mabni != nil || read.Definite || read.Tanwin {
		return false
	}
	if nahwu.verbs == nil {
		return first && readBarePast(read)
	}
	thirdSingular := map[string]bool{personPronoun(sarf.ThirdMasculineSingular): true,
		personPronoun(sarf.ThirdFeminineSingular): true}
	found := false
	for _, match := range nahwu.verbs.Find(read.Text, verbMatches) {
		role, isVerb := verbKinds[match.Kind]
		if !isVerb {
			continue
		}
		if !found {
			read.Type, read.Role, read.Pronoun = models.WordFiil, role, match.Pronoun
			read.AttachedFail = true
			found = true
		}
		// A verb of the third person singular may have its fa'il written after it.
		if thirdSingular[match.Pronoun] && role == read.Role {
			read.AttachedFail = false
		}
	}
	if !found {
		return first && readBarePast(read)
	}
	switch read.Role {
	case models.RoleFiilMudari:
		read.State, read.Sign, read.SignKind = models.CaseMarfu, models.SignDamma, models.SignWritten
		if fiveVerbs(read.Text) {
			read.Sign, read.Because = models.SignNunKept, becauseFiveVerbs
		}
	default:
		read.State, read.Sign = models.CaseMabni, madiBuiltOn(read.Pronoun)
		if read.Role == models.RoleFiilAmr {
			read.Sign = models.SignSukun
		}
	}
	return true
}

// readBarePast reads a part as the past of a bare triliteral verb for هُوَ, as sarf.ReadPast reads one written alone:
// a reading the engine is less sure of than one the dictionary conjugates.
func readBarePast(read *part) bool {
	letters := arabic.Split(read.Text)
	if len(letters) == 0 || !letters[len(letters)-1].HasMark(arabic.Fatha) {
		return false
	}
	if _, err := sarf.ReadPast(read.Text); err != nil {
		return false
	}
	read.Type, read.Role, read.Confidence = models.WordFiil, models.RoleFiilMadi, engine.Likely
	read.Pronoun = personPronoun(sarf.ThirdMasculineSingular)
	read.State, read.Sign = models.CaseMabni, models.SignFatha
	return true
}

// personPronoun is the Arabic pronoun of a person, as wordforms names it.
func personPronoun(key sarf.PersonKey) string {
	for _, person := range sarf.Persons {
		if person.Key == key {
			return person.Arabic
		}
	}
	return ""
}

// madiBuiltOn is the mark a past verb is built on: damma before the waw of the plural (كَتَبُوا), sukun before a
// pronoun of the speaker, the one spoken to, or the plural of women (كَتَبْتُ، كَتَبْنَ), fatha otherwise.
func madiBuiltOn(pronoun string) Sign {
	switch pronoun {
	case personPronoun(sarf.ThirdMasculinePlural):
		return models.SignDamma
	case personPronoun(sarf.ThirdMasculineSingular), personPronoun(sarf.ThirdFeminineSingular),
		personPronoun(sarf.ThirdMasculineDual):
		return models.SignFatha
	}
	return models.SignSukun
}

// fiveVerbs says whether a present ends in the nun of the five verbs: يَكْتُبَانِ، يَكْتُبُونَ، تَكْتُبِينَ.
func fiveVerbs(word string) bool {
	letters := arabic.Split(word)
	count := len(letters)
	if count < 3 || letters[count-1].Character != arabic.Nun {
		return false
	}
	return slices.Contains([]rune{arabic.Alif, arabic.Waw, arabic.Ya}, letters[count-2].Character)
}

// markHiddenFail says of the last verb before a part that its fa'il is a pronoun hidden in it.
func markHiddenFail(before []part) {
	for index := len(before) - 1; index >= 0; index-- {
		if before[index].Type == models.WordFiil {
			before[index].HiddenFail = !before[index].AttachedFail
			return
		}
	}
}

// jarMistake is the finding that a noun after a preposition is written not majrur: with damma or tanwin of damma,
// tanwin of fatha, or the waw or alif of a marfu' plural or dual. Plain fatha is left alone, as a noun without tanwin
// is majrur by it.
func jarMistake(read part) *engine.Finding {
	if read.Mabni != nil || len(read.Ending.States) == 0 || read.Ending.shows(models.CaseMajrur) ||
		read.Ending.Sign == models.SignFatha && !read.Tanwin {
		return nil
	}
	return &engine.Finding{Span: read.Span, Kind: engine.KindMistake, Rule: RuleJar, Confidence: engine.Certain,
		Explanation: fmt.Sprintf("Isim selepas huruf jar %s mesti majrur; tandanya %s, bukan %s.",
			read.JarText, signTerms[majrurSignOf(read.Ending)].Malay, signTerms[read.Ending.Sign].Malay),
		Suggestion: majrurOf(read.Text)}
}

// majrurSignOf is the sign a noun written with this ending takes when majrur: ya for a dual or plural, kasra otherwise.
func majrurSignOf(written ending) Sign {
	if written.Because != "" {
		return models.SignYa
	}
	return models.SignKasra
}

// majrurOf writes a noun in jarr: its last vowel made kasra (الْمَدْرَسَةُ → الْمَدْرَسَةِ), tanwin made tanwin of
// kasra with the alif after it dropped (كِتَابًا → كِتَابٍ), and a marfu' dual or plural given its ya
// (الْمُعَلِّمُونَ → الْمُعَلِّمِينَ).
func majrurOf(word string) string {
	letters := arabic.Split(word)
	count := len(letters)
	replace := func(letter *arabic.Letter, from, to rune) {
		for index, mark := range letter.Marks {
			if mark == from {
				letter.Marks[index] = to
			}
		}
	}
	last := &letters[count-1]
	switch {
	case count > 3 && last.Character == arabic.Nun && letters[count-2].Character == arabic.Waw:
		letters[count-2] = arabic.Letter{Character: arabic.Ya}
		replace(&letters[count-3], arabic.Damma, arabic.Kasra)
	case count > 3 && last.Character == arabic.Nun && letters[count-2].Character == arabic.Alif:
		letters[count-2] = arabic.Letter{Character: arabic.Ya, Marks: []rune{arabic.Sukun}}
	case last.Character == arabic.Alif && count > 1 && letters[count-2].HasMark(arabic.Fathatan):
		letters = letters[:count-1]
		replace(&letters[count-2], arabic.Fathatan, arabic.Kasratan)
	default:
		replace(last, arabic.Damma, arabic.Kasra)
		replace(last, arabic.Dammatan, arabic.Kasratan)
		replace(last, arabic.Fathatan, arabic.Kasratan)
	}
	return arabic.Join(letters)
}

// sentenceNote says what kind of sentence the text is: verbal when it starts with a verb, nominal otherwise.
func sentenceNote(text string, parts []part) engine.Finding {
	whole := engine.Span{Start: 0, End: len([]rune(text))}
	if parts[0].Type == models.WordFiil {
		return engine.Finding{Span: whole, Kind: engine.KindNote, Rule: RuleSentence, Confidence: engine.Likely,
			Explanation: fmt.Sprintf("Jumlah fi'liyyah (ayat kerja): ayat bermula dengan fi'il %s.", parts[0].Text)}
	}
	return engine.Finding{Span: whole, Kind: engine.KindNote, Rule: RuleSentence, Confidence: engine.Likely,
		Explanation: fmt.Sprintf("Jumlah ismiyyah (ayat namaan): ayat bermula dengan isim %s.", parts[0].Text)}
}

// reading is what the engine reads of a part, as the engine contract gives it.
func (read part) reading() engine.Reading {
	features := map[engine.Feature]string{FeatureWordType: string(read.Type)}
	for feature, value := range map[engine.Feature]string{FeatureRole: string(read.Role),
		FeatureState: string(read.State), FeatureSign: string(read.Sign), FeatureIrab: read.irab()} {
		if value != "" {
			features[feature] = value
		}
	}
	if read.Mudaf {
		features[FeatureMudaf] = IsMudaf
	}
	if read.Mistake != nil {
		features[engine.FeatureMistake] = engine.HasMistake
	}
	return engine.Reading{Span: read.Span, Text: read.Text, Features: features, Confidence: read.Confidence}
}

// irab is the i'rab of a part as a kitab writes it, such as
// فَاعِلٌ مَرْفُوعٌ وَعَلَامَةُ رَفْعِهِ الضَّمَّةُ الظَّاهِرَةُ عَلَى آخِرِهِ. Empty for a part without a role.
func (read part) irab() string {
	if read.Role == NoRole {
		return ""
	}
	words := []string{}
	switch {
	case read.Role == models.RoleHarfJar:
		words = append(words, roleTerms[read.Role].Arabic, read.builtOnText(), noPlace)
	case read.Type == models.WordFiil && read.State == models.CaseMabni:
		words = append(words, roleTerms[read.Role].Arabic, read.builtOnText())
		words = append(words, read.failPronoun()...)
	case read.Mabni != nil:
		words = append(words, read.Mabni.Kind, read.builtOnText(), inPlaceOf, places[read.Place],
			roleTerms[read.Role].Arabic)
	default:
		words = append(words, roleTerms[read.Role].Arabic)
		if read.Role == models.RoleMajrur {
			words = []string{roleTerms[read.Role].Arabic + " " + majrurBy + "(" + read.JarText + ")"}
		} else {
			words = append(words, stateTerms[read.State].Arabic)
		}
		words = append(words, signOf, stateNouns[read.State], signTerms[read.Sign].Arabic)
		switch {
		case read.Because != "":
			words = append(words, read.Because)
		case read.SignKind != "":
			words = append(words, signKindTerms[read.SignKind].Arabic)
		}
		if read.Type == models.WordFiil {
			words = append(words, read.failPronoun()...)
		}
		if read.Mudaf {
			words = append(words, andIsMudaf)
		}
	}
	return strings.Join(words, " ")
}

// builtOnText says what a mabni part is built on: مَبْنِيٌّ عَلَى السُّكُونِ.
func (read part) builtOnText() string {
	return strings.Join([]string{stateTerms[models.CaseMabni].Arabic, builtOnWord, builtOn[read.Sign]}, " ")
}

// failPronoun says, of a verb whose fa'il is a pronoun, where the pronoun is.
func (read part) failPronoun() []string {
	switch {
	case read.AttachedFail:
		return []string{attachedPronoun}
	case read.HiddenFail:
		return []string{hiddenPronoun}
	}
	return nil
}

// explanation says in Malay why a part has its role and state.
func (read part) explanation() string {
	role := roleTerms[read.Role].Malay
	switch {
	case read.Role == models.RoleHarfJar:
		return fmt.Sprintf("%s %s: mabni, menjadikan isim selepasnya majrur.", role, read.Text)
	case read.Type == models.WordFiil:
		return fmt.Sprintf("%s %s: %s.", role, read.Text, stateTerms[read.State].Malay)
	case read.Mabni != nil:
		return fmt.Sprintf("%s %s: mabni (baris akhirnya tidak berubah), di tempat %s.", role, read.Text,
			stateTerms[read.Place].Malay)
	}
	why := roleReasons[read.Role]
	if read.Role == models.RoleMajrur {
		why += " " + read.JarText
	}
	explained := fmt.Sprintf("%s %s: %s, jadi %s; tandanya %s", role, read.Text, why, stateTerms[read.State].Malay,
		signTerms[read.Sign].Malay)
	if read.SignKind != "" && read.SignKind != models.SignWritten {
		explained += " " + signKindTerms[read.SignKind].Malay
	}
	return explained + "."
}
