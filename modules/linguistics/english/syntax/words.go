package syntax

import "strings"

// Class is the kind of word a part of a sentence is.
type Class string

const (
	ClassVerb        Class = "verb"
	ClassAuxiliary   Class = "auxiliary"
	ClassModal       Class = "modal"
	ClassPronoun     Class = "pronoun"
	ClassDeterminer  Class = "determiner"
	ClassPreposition Class = "preposition"
	ClassConjunction Class = "conjunction"
	ClassAdverb      Class = "adverb"
	ClassNegation    Class = "negation"
)

// Voice is whether the subject does the action (active) or has it done to it (passive).
type Voice string

const (
	VoiceActive  Voice = "active"
	VoicePassive Voice = "passive"
)

// person is who a subject is, as the verb agrees with it: I am, he is, they are.
type person string

const (
	personFirst person = "first_singular"
	personThird person = "third_singular"
	personOther person = "other"
)

// The words of the closed classes, which a teacher can read and add to. A word in more than one keeps the first.
const (
	determinerWords  = "a an the this that these those my your his its our their some any no every each either neither"
	prepositionWords = "in on at by for with about against between into through during before after above below " +
		"to from up down of off over under again further near across behind beside besides beyond inside outside " +
		"since until towards upon within without among along around"
	conjunctionWords = "and but or nor so yet because although though while whereas if unless whether when " +
		"whenever where wherever once than"
	adverbWords = "always never often usually sometimes seldom rarely also really just still only already even " +
		"actually certainly probably ever soon"
	objectPronounWords = "me him her us them myself yourself himself herself itself ourselves themselves"
	negationWord       = "not"
	modalWords         = "can could may might must shall should will would ought"
)

var (
	determiners  = wordSet(determinerWords)
	prepositions = wordSet(prepositionWords)
	conjunctions = wordSet(conjunctionWords)
	adverbs      = wordSet(adverbWords)
	modals       = wordSet(modalWords)
	// subjects are the pronouns that stand as the subject, with the person their verb agrees with.
	subjects = map[string]person{"i": personFirst, "he": personThird, "she": personThird, "it": personThird,
		"you": personOther, "we": personOther, "they": personOther}
	objectPronouns = wordSet(objectPronounWords)
	// futureModals make the future tenses; the other modals are read as modal, without a tense.
	futureModals = map[string]bool{modalWill: true, modalShall: true}
	// objectLikeSubjects are the subject pronouns that are objects too (let it go), read as subjects only at the
	// start of a clause.
	objectLikeSubjects = wordSet("it you")
	// joiningConjunctions join two subjects into one (he and she go), whose verb agrees with neither alone.
	joiningConjunctions = wordSet("and or nor")
)

// auxiliary is a form of be, have or do: its verb, and whether it is past.
type auxiliary struct {
	verb string
	past bool
}

// The three verbs that help another.
const (
	verbBe   = "be"
	verbHave = "have"
	verbDo   = "do"
)

// auxiliaries are the forms of be, have and do; agreementOf says which person each agrees with.
var auxiliaries = map[string]auxiliary{
	"am": {verbBe, false}, "is": {verbBe, false}, "are": {verbBe, false}, "was": {verbBe, true},
	"were": {verbBe, true}, "be": {verbBe, false}, "been": {verbBe, false}, "being": {verbBe, false},
	"have": {verbHave, false}, "has": {verbHave, false}, "had": {verbHave, true},
	"do": {verbDo, false}, "does": {verbDo, false}, "did": {verbDo, true},
}

// The forms of be that the tenses read: been after have (has been), being before a participle (is being written).
const (
	formBeen  = "been"
	formBeing = "being"
)

// agreements are the forms of an auxiliary for each person, in its present and past, plain and negative: the form a
// subject takes, given the form written. A person a row lacks takes no form of it (I isn't).
var agreements = []map[person]string{
	{personFirst: "am", personThird: "is", personOther: "are"},
	{personFirst: "was", personThird: "was", personOther: "were"},
	{personFirst: "have", personThird: "has", personOther: "have"},
	{personFirst: "do", personThird: "does", personOther: "do"},
	{personFirst: "don't", personThird: "doesn't", personOther: "don't"},
	{personThird: "isn't", personOther: "aren't"},
	{personFirst: "wasn't", personThird: "wasn't", personOther: "weren't"},
	{personFirst: "haven't", personThird: "hasn't", personOther: "haven't"},
}

// subjunctive are the forms a subject may take against agreement, in a wish or a condition: if I were, if he were.
var subjunctive = wordSet("were")

// agreementOf is the form of the auxiliary written that a subject of a person takes, if the auxiliary agrees.
func agreementOf(written string, subject person) (string, bool) {
	for _, row := range agreements {
		for _, form := range row {
			if form == written {
				right, found := row[subject]
				return right, found
			}
		}
	}
	return "", false
}

// The endings of a word written short with an apostrophe.
const (
	apostrophe       = "'"
	negativeEnding   = "n't"
	cannot           = "cannot"
	endingAm         = "'m"
	endingAre        = "'re"
	endingHave       = "'ve"
	endingWill       = "'ll"
	endingHadOrWould = "'d"
	endingIsOrHas    = "'s"
)

// The words the engine reads by name.
const (
	modalCan   = "can"
	modalWill  = "will"
	modalShall = "shall"
	modalWould = "would"
	modalOught = "ought"
	formIs     = "is"
	formHas    = "has"
	formHad    = "had"
	formGot    = "got"
	wordBetter = "better"
	wordTo     = "to"
	letterU    = "u"
	letterX    = "x"
)

// negativeStems are the auxiliaries whose negative is not the auxiliary with n't: won't, can't, shan't.
var negativeStems = map[string]string{"wo": modalWill, "ca": modalCan, "sha": modalShall}

// pronounEndings are the auxiliaries a subject pronoun may be written with: I'm, they're, we've, she'll.
var pronounEndings = map[string]string{endingAm: "am", endingAre: "are", endingHave: "have", endingWill: "will"}

// semiModals are verbs that may be used as modals, followed by a verb without -s: he need not go, he dare not.
var semiModals = wordSet("need dare")

// mandative words come before a subject whose verb takes no -s: we ask that he go.
var mandative = wordSet("that lest")

// The articles and the sounds that choose between them.
const (
	articleA  = "a"
	articleAn = "an"
	vowels    = "aeiou"
)

// silentH are the beginnings of words whose h is not sounded, which take an: an hour, an honest man.
var silentH = []string{"hour", "honest", "honour", "honor", "heir"}

// consonantVowels are the beginnings of words written with a vowel but sounded with a consonant, which take a: a
// university, a European, a one-way street.
var consonantVowels = []string{"uni", "unan", "use", "usu", "uti", "ura", "uri", "uro", "uk", "eu", "ewe", "one",
	"once", "ufo"}

// vowelU are the beginnings in u that are sounded as a vowel, the only ones in u the engine corrects: a umbrella is
// an umbrella, but a union and a unique stay, being sounded with y.
var vowelU = []string{"um", "up", "ug", "ut", "un"}

// The words that compare.
const (
	comparisonMore = "more"
	comparisonMost = "most"
)

// shortAdjectives are adjectives that compare with -er and -est, which the engine reads in a double comparison (more
// bigger): a teacher can add to them.
var shortAdjectives = wordSet("big small tall short long fast slow old young new happy easy early late hard high " +
	"low cheap strong weak rich poor clean nice large wide deep hot cold warm busy heavy pretty quick close far " +
	"near great kind safe smart dark bright light thin thick fat clever simple narrow quiet loud soft sweet")

// wordSet is the words of a text, one per space.
func wordSet(text string) map[string]bool {
	set := map[string]bool{}
	for _, word := range strings.Fields(text) {
		set[word] = true
	}
	return set
}

// hasPrefix says whether a word begins with any of the beginnings.
func hasPrefix(word string, beginnings []string) bool {
	for _, beginning := range beginnings {
		if strings.HasPrefix(word, beginning) {
			return true
		}
	}
	return false
}
