package syntax

import (
	"slices"

	"app/modules/linguistics/engine"
	"app/modules/linguistics/english/morphology"
)

// Tense is the time and aspect a verb group shows: the twelve tenses of English, and modal for a modal other than
// will and shall, which says how likely or needed an action is rather than when.
type Tense string

const (
	TensePresentSimple            Tense = "present_simple"
	TensePresentContinuous        Tense = "present_continuous"
	TensePresentPerfect           Tense = "present_perfect"
	TensePresentPerfectContinuous Tense = "present_perfect_continuous"
	TensePastSimple               Tense = "past_simple"
	TensePastContinuous           Tense = "past_continuous"
	TensePastPerfect              Tense = "past_perfect"
	TensePastPerfectContinuous    Tense = "past_perfect_continuous"
	TenseFutureSimple             Tense = "future_simple"
	TenseFutureContinuous         Tense = "future_continuous"
	TenseFuturePerfect            Tense = "future_perfect"
	TenseFuturePerfectContinuous  Tense = "future_perfect_continuous"
	TenseModal                    Tense = "modal"
)

// FeatureTense is the tense of each word of a verb group.
const FeatureTense engine.Feature = "tense"

// time is when a verb group sets its action.
type time int

const (
	timeUnknown time = iota
	timePresent
	timePast
	timeFuture
	timeModal
)

// aspect is how a verb group sees its action: as a whole, going on, done, or done after going on.
type aspect struct{ perfect, continuous bool }

// tenses are the tense of each time and aspect.
var tenses = map[time]map[aspect]Tense{
	timePresent: {{}: TensePresentSimple, {continuous: true}: TensePresentContinuous,
		{perfect: true}: TensePresentPerfect, {perfect: true, continuous: true}: TensePresentPerfectContinuous},
	timePast: {{}: TensePastSimple, {continuous: true}: TensePastContinuous,
		{perfect: true}: TensePastPerfect, {perfect: true, continuous: true}: TensePastPerfectContinuous},
	timeFuture: {{}: TenseFutureSimple, {continuous: true}: TenseFutureContinuous,
		{perfect: true}: TenseFuturePerfect, {perfect: true, continuous: true}: TenseFuturePerfectContinuous},
}

// tenseNotes explain each tense to a learner, in Malay, with how it is made.
var tenseNotes = map[Tense]string{
	TensePresentSimple:     "Present simple: kebiasaan, fakta atau keadaan sekarang (he writes).",
	TensePresentContinuous: "Present continuous: am/is/are + -ing, perbuatan yang sedang berlaku (he is writing).",
	TensePresentPerfect: "Present perfect: have/has + past participle, perbuatan yang sudah selesai dan masih " +
		"berkait dengan sekarang (he has written).",
	TensePresentPerfectContinuous: "Present perfect continuous: have/has been + -ing, perbuatan yang bermula dahulu " +
		"dan masih berterusan (he has been writing).",
	TensePastSimple: "Past simple: perbuatan yang selesai pada masa lalu (he wrote).",
	TensePastContinuous: "Past continuous: was/were + -ing, perbuatan yang sedang berlaku pada suatu masa lalu (he " +
		"was writing).",
	TensePastPerfect: "Past perfect: had + past participle, perbuatan yang selesai sebelum perbuatan lain pada masa " +
		"lalu (he had written).",
	TensePastPerfectContinuous: "Past perfect continuous: had been + -ing, perbuatan yang berterusan sehingga suatu " +
		"masa lalu (he had been writing).",
	TenseFutureSimple: "Future simple: will/shall + kata kerja dasar, perbuatan pada masa hadapan (he will write).",
	TenseFutureContinuous: "Future continuous: will be + -ing, perbuatan yang akan sedang berlaku (he will be " +
		"writing).",
	TenseFuturePerfect: "Future perfect: will have + past participle, perbuatan yang akan selesai sebelum suatu masa " +
		"hadapan (he will have written).",
	TenseFuturePerfectContinuous: "Future perfect continuous: will have been + -ing, perbuatan yang akan berterusan " +
		"sehingga suatu masa hadapan (he will have been writing).",
	TenseModal: "Kata kerja modal + kata kerja dasar: kebolehan, kemungkinan atau keperluan (he can write).",
}

// passiveNote explains the passive voice to a learner, in Malay.
const passiveNote = "Ayat pasif: be + past participle; subjek menerima perbuatan (the letter was written)."

// helpingModal stands, among the verbs that help, for a modal: the verb after it is in its base form.
const helpingModal = string(ClassModal)

// verbal is one word of a verb group as the tenses read it: an auxiliary or modal, or the main verb with its forms.
type verbal struct {
	word  string
	forms []morphology.Form
	main  bool
}

// tenseOf is the tense and voice of a verb group, read word by word: the first word that has a time gives it, have
// before a participle makes it perfect, be before -ing continuous, and be before a past participle passive. A main
// verb alone that may be present or past (put) is past only for a subject in the third person (he put); otherwise
// the time is not known.
func tenseOf(words []verbal, subject person) (Tense, Voice, bool) {
	when, form, passive, helping := timeUnknown, aspect{}, false, ""
	for _, word := range words {
		switch {
		case modals[word.word]:
			if when == timeUnknown {
				when = timeModal
				if futureModals[word.word] {
					when = timeFuture
				}
			}
			helping = helpingModal
		case !word.main:
			helper := auxiliaries[word.word]
			if when == timeUnknown && word.word != verbBe && word.word != formBeen && word.word != formBeing {
				when = timePresent
				if helper.past {
					when = timePast
				}
			}
			switch {
			case helping == verbHave && word.word == formBeen:
				form.perfect = true
			case helping == verbBe && word.word == formBeing:
				form.continuous = true
			}
			helping = helper.verb
		default:
			has := func(wanted morphology.Form) bool { return slices.Contains(word.forms, wanted) }
			switch helping {
			case verbBe:
				if has(morphology.FormPresentParticiple) {
					form.continuous = true
				} else if has(morphology.FormPastParticiple) {
					passive = true
				}
			case verbHave:
				form.perfect = true
			case "":
				switch {
				case has(morphology.FormPast) && (!has(morphology.FormBase) || subject == personThird):
					when = timePast
				case has(morphology.FormBase) && has(morphology.FormPast):
					return "", "", false
				default:
					when = timePresent
				}
			}
		}
	}
	voice := VoiceActive
	if passive {
		voice = VoicePassive
	}
	if when == timeModal {
		return TenseModal, voice, true
	}
	tense, found := tenses[when][form]
	return tense, voice, found
}
