// Package babguess suggests the bab of a bare triliteral verb whose dictionary entry does not give its present: يَكْتُبُ
// or يَكْتِبُ or يَكْتَبُ for كَتَبَ. It helps whoever reviews the dictionary; it never decides. Its suggestions are shown
// to an Arabic teacher, who picks the right one (ADR-008: rules first, a model only as a helper).
//
// It works in three steps. The rules of sarf leave some verbs one possible present (فَعُلَ is always يَفْعُلُ). Then a
// small naive Bayes model, trained on the verbs whose present the dictionary does give, ranks what is left by the kind
// of verb, the vowel of its past and its root letters. Each suggestion is written by package sarf, so it is a real
// conjugation, not a guess at spelling.
package babguess

import (
	"math"
	"slices"
	"sort"

	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/sarf"
)

// Reasons a suggestion is made.
const (
	ByRule  = "kaedah"
	ByModel = "model"
)

const (
	// unknownFeature stands in a feature for what only the present shows (see features).
	unknownFeature = "?"
	// featureYes and featureNo are the values of a feature that is true or false.
	featureYes = "yes"
	featureNo  = "no"
	// firstTwoSuggestions is how many of the first suggestions count for Accuracy.FirstTwo.
	firstTwoSuggestions = 2
	// confidentProbability is the probability from which a first suggestion counts as confident.
	confidentProbability = 0.8
	// The temperatures tried by Calibrate: from 1 (as naive Bayes says) to close to an even split, in these steps.
	lowestTemperature  = 1.0
	highestTemperature = 30.0
	temperatureStep    = 0.25
)

// presentVowels are the three vowels a present can take, in a fixed order so results do not depend on map order.
var presentVowels = []rune{arabic.Damma, arabic.Kasra, arabic.Fatha}

// Example is a bare triliteral verb whose present is known: what the model learns from.
type Example struct {
	Verb     sarf.Verb
	PastText string
}

// Suggestion is one possible present for a verb.
type Suggestion struct {
	Present      string
	PresentVowel rune
	Probability  float64
	Reason       string
	Verb         sarf.Verb
}

// Model counts how often each present vowel goes with each feature of the verbs it learnt from. Naive Bayes is sure
// of itself far beyond what it knows, so its scores are softened by a temperature chosen on the known verbs
// (see Calibrate): a suggestion shown at 80% (confidentProbability) is then right about 8 times in 10.
type Model struct {
	vowelCounts   map[rune]int
	featureCounts map[string]map[rune]int
	temperature   float64
}

// features describe a verb for the model: its kind, the vowel of its past, whether its middle and last root letters
// are throat letters, and the letters themselves. Only what the past alone shows is used: the middle letter of an
// ajwaf verb and the past vowel of a doubled one are known from the present, so using them would let the model see
// the answer.
func features(verb sarf.Verb) []string {
	kind := verb.Kind
	pastVowel, middle := string(verb.PastVowel), string(verb.Root[1])
	if kind == sarf.Mudaaf {
		pastVowel = unknownFeature
	}
	if kind == sarf.Ajwaf {
		middle = unknownFeature
	}
	return []string{
		"kind:" + kind,
		"past:" + kind + ":" + pastVowel,
		"throat-middle:" + kind + ":" + boolText(arabic.IsThroatLetter(verb.Root[1])),
		"throat-last:" + kind + ":" + boolText(arabic.IsThroatLetter(verb.Root[2])),
		"first:" + string(verb.Root[0]),
		"middle:" + middle,
		"last:" + string(verb.Root[2]),
	}
}

func boolText(value bool) string {
	if value {
		return featureYes
	}
	return featureNo
}

// Train learns from verbs whose present is known.
func Train(examples []Example) Model {
	model := Model{vowelCounts: map[rune]int{}, featureCounts: map[string]map[rune]int{}, temperature: lowestTemperature}
	for _, example := range examples {
		vowel := example.Verb.PresentVowel
		model.vowelCounts[vowel]++
		for _, feature := range features(example.Verb) {
			if model.featureCounts[feature] == nil {
				model.featureCounts[feature] = map[rune]int{}
			}
			model.featureCounts[feature][vowel]++
		}
	}
	return model
}

// possibleVowels are the present vowels the rules of sarf allow for a verb read from its past alone.
func possibleVowels(verb sarf.Verb) []rune {
	throat := arabic.IsThroatLetter(verb.Root[1]) || arabic.IsThroatLetter(verb.Root[2])
	switch verb.Kind {
	case sarf.Ajwaf, sarf.Mudaaf:
		return presentVowels
	case sarf.Naqis:
		switch {
		case verb.PastVowel == arabic.Kasra:
			return []rune{arabic.Fatha} // رَضِيَ يَرْضَى
		case verb.Root[2] == arabic.Waw:
			return []rune{arabic.Damma} // دَعَا يَدْعُو
		case throat:
			return []rune{arabic.Kasra, arabic.Fatha} // رَمَى يَرْمِي، سَعَى يَسْعَى
		}
		return []rune{arabic.Kasra}
	}
	switch verb.PastVowel {
	case arabic.Damma:
		return []rune{arabic.Damma} // كَرُمَ يَكْرُمُ
	case arabic.Kasra:
		return []rune{arabic.Fatha, arabic.Kasra} // عَلِمَ يَعْلَمُ، حَسِبَ يَحْسِبُ
	}
	// فَعَلَ takes a fatha in the present only with a throat letter as its middle or last root letter (فَتَحَ يَفْتَحُ).
	if throat {
		return presentVowels
	}
	return []rune{arabic.Damma, arabic.Kasra}
}

// logScores are the naive Bayes scores of the allowed vowels, with add-one smoothing so an unseen feature does not
// rule a vowel out.
func (model Model) logScores(verb sarf.Verb, allowed []rune) map[rune]float64 {
	total := 0
	for _, count := range model.vowelCounts {
		total += count
	}
	logScores := map[rune]float64{}
	for _, vowel := range allowed {
		score := math.Log(float64(model.vowelCounts[vowel]+1) / float64(total+len(presentVowels)))
		for _, feature := range features(verb) {
			counts := model.featureCounts[feature]
			seen := 0
			for _, count := range counts {
				seen += count
			}
			score += math.Log(float64(counts[vowel]+1) / float64(seen+len(presentVowels)))
		}
		logScores[vowel] = score
	}
	return logScores
}

// probabilities turns the scores of the allowed vowels into probabilities that add up to one, softened by the
// temperature.
func (model Model) probabilities(verb sarf.Verb, allowed []rune) map[rune]float64 {
	return softmax(model.logScores(verb, allowed), model.temperature)
}

func softmax(logScores map[rune]float64, temperature float64) map[rune]float64 {
	highest := math.Inf(-1)
	for _, score := range logScores {
		highest = math.Max(highest, score)
	}
	sum := 0.0
	for _, score := range logScores {
		sum += math.Exp((score - highest) / temperature)
	}
	probabilities := map[rune]float64{}
	for vowel, score := range logScores {
		probabilities[vowel] = math.Exp((score-highest)/temperature) / sum
	}
	return probabilities
}

// heldOut is one known verb scored by a model that did not learn from it.
type heldOut struct {
	scores map[rune]float64
	right  rune
}

// scoreHeldOut scores each known verb with a model trained on all the others, for the verbs the rules leave more than
// one present.
func scoreHeldOut(examples []Example) []heldOut {
	scored := []heldOut{}
	for index, example := range examples {
		model := Train(slices.Concat(examples[:index], examples[index+1:]))
		past := asReadFromPast(example.Verb)
		allowed := []rune{}
		for _, vowel := range possibleVowels(past) {
			if _, _, err := sarf.WithPresentVowel(past, vowel, example.PastText); err == nil {
				allowed = append(allowed, vowel)
			}
		}
		if len(allowed) > 1 && slices.Contains(allowed, example.Verb.PresentVowel) {
			scored = append(scored, heldOut{model.logScores(past, allowed), example.Verb.PresentVowel})
		}
	}
	return scored
}

// Calibrate chooses the temperature under which the held-out probabilities best match what was right (the lowest
// negative log-likelihood), from lowestTemperature to highestTemperature.
func Calibrate(examples []Example) float64 {
	scored := scoreHeldOut(examples)
	best, bestLoss := lowestTemperature, math.Inf(1)
	for temperature := lowestTemperature; temperature <= highestTemperature; temperature += temperatureStep {
		loss := 0.0
		for _, verb := range scored {
			loss -= math.Log(softmax(verb.scores, temperature)[verb.right])
		}
		if loss < bestLoss {
			best, bestLoss = temperature, loss
		}
	}
	return best
}

// PossiblePresents are the presents the rules of sarf allow for a verb read by sarf.ReadPast, each conjugated, in a
// fixed order and without probabilities. A choice made by a person is checked against these.
func PossiblePresents(verb sarf.Verb, pastText string) []Suggestion {
	possible := []Suggestion{}
	for _, vowel := range possibleVowels(verb) {
		completed, table, err := sarf.WithPresentVowel(verb, vowel, pastText)
		if err != nil {
			continue
		}
		possible = append(possible, Suggestion{Present: table.Present[0].Text, PresentVowel: vowel, Verb: completed})
	}
	return possible
}

// Suggest lists the possible presents of a verb read by sarf.ReadPast, most likely first. Each is conjugated by sarf;
// one the rules cannot write is left out. A verb the rules leave one present gets it with certainty.
func (model Model) Suggest(verb sarf.Verb, pastText string) []Suggestion {
	suggestions := PossiblePresents(verb, pastText)
	if len(suggestions) == 0 {
		return nil
	}
	if len(suggestions) == 1 {
		suggestions[0].Probability, suggestions[0].Reason = 1, ByRule
		return suggestions
	}
	allowed := make([]rune, len(suggestions))
	for index, suggestion := range suggestions {
		allowed[index] = suggestion.PresentVowel
	}
	probabilities := model.probabilities(verb, allowed)
	for index := range suggestions {
		suggestions[index].Probability = probabilities[suggestions[index].PresentVowel]
		suggestions[index].Reason = ByModel
	}
	sort.SliceStable(suggestions, func(first, second int) bool {
		return suggestions[first].Probability > suggestions[second].Probability
	})
	return suggestions
}

// Accuracy is how often the right present came first, or among the first two, when each known verb was hidden from
// the model in turn (leave-one-out). Confident counts the first suggestions shown at 80% or more, and ConfidentRight
// how many of them were right, to check that the confidence means what it says.
type Accuracy struct {
	Verbs          int
	First          int
	FirstTwo       int
	Confident      int
	ConfidentRight int
	Temperature    float64
}

// Evaluate measures the model on verbs whose present is known: each is suggested by a model trained on all the others.
func Evaluate(examples []Example) Accuracy {
	accuracy := Accuracy{Temperature: Calibrate(examples)}
	for index, example := range examples {
		model := Train(slices.Concat(examples[:index], examples[index+1:]))
		model.temperature = accuracy.Temperature
		past := asReadFromPast(example.Verb)
		suggestions := model.Suggest(past, example.PastText)
		accuracy.Verbs++
		if len(suggestions) > 0 && suggestions[0].Probability >= confidentProbability {
			accuracy.Confident++
			if suggestions[0].PresentVowel == example.Verb.PresentVowel {
				accuracy.ConfidentRight++
			}
		}
		for rank, suggestion := range suggestions {
			if suggestion.PresentVowel != example.Verb.PresentVowel {
				continue
			}
			if rank == 0 {
				accuracy.First++
			}
			if rank < firstTwoSuggestions {
				accuracy.FirstTwo++
			}
		}
	}
	return accuracy
}

// asReadFromPast forgets what only the present of a known verb shows, so it is what sarf.ReadPast would give.
func asReadFromPast(verb sarf.Verb) sarf.Verb {
	verb.PresentVowel, verb.DropsWaw = 0, false
	switch verb.Kind {
	case sarf.Mudaaf:
		verb.PastVowel = 0
	case sarf.Ajwaf:
		verb.Root[1] = arabic.UnknownWeak
	}
	return verb
}

// BreaksTheThroatRule reports a known verb whose dictionary entry gives فَعَلَ يَفْعَلُ without a throat letter as its
// middle or last root letter. The rules of sarf all but rule that out, so the entry is worth a teacher's look.
func BreaksTheThroatRule(verb sarf.Verb) bool {
	return verb.Form == 1 && (verb.Kind == sarf.Sound || verb.Kind == sarf.Hamzah) &&
		verb.PastVowel == arabic.Fatha && verb.PresentVowel == arabic.Fatha &&
		!arabic.IsThroatLetter(verb.Root[1]) && !arabic.IsThroatLetter(verb.Root[2])
}
