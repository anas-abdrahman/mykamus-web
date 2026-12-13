// Package assessment marks quizzes. What can be checked by a machine is marked at once; typed answers that match
// nothing wait for a person, so a learner is never failed for a right answer worded differently.
package assessment

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"app/modules/dictionary"
)

// The kinds of question.
const (
	MultipleChoice = "multiple_choice"
	MultipleSelect = "multiple_select"
	TrueFalse      = "true_false"
	FillBlank      = "fill_blank"
	Matching       = "matching"
	Ordering       = "ordering"
	Translation    = "translation"
	ShortAnswer    = "short_answer"
)

// Option is a choice of a question, a pair of a matching one or a piece of an ordering one.
type Option struct {
	ID        int64
	Position  int
	Match     string
	IsCorrect bool
}

// Question is what is needed to mark an answer.
type Question struct {
	ID       int64
	Type     string
	Language string
	Points   float64
	Options  []Option
	// Accepted holds the right answers of each blank; translations and short answers use blank 0.
	Accepted map[int][]string
}

// Response is what a learner answered. Which field is used depends on the type of question.
type Response struct {
	Options []int64           `json:"options,omitempty"`
	Blanks  []string          `json:"blanks,omitempty"`
	Pairs   map[string]string `json:"pairs,omitempty"`
	Order   []int64           `json:"order,omitempty"`
	Text    string            `json:"text,omitempty"`
}

// Grade gives the part of the points an answer earns, from 0 to 1. marked is false when a person has to decide.
func Grade(question Question, response Response) (part float64, marked bool) {
	switch question.Type {
	case MultipleChoice, TrueFalse, MultipleSelect:
		var right []int64
		for _, option := range question.Options {
			if option.IsCorrect {
				right = append(right, option.ID)
			}
		}
		chosen := slices.Clone(response.Options)
		slices.Sort(chosen)
		slices.Sort(right)
		return whole(len(right) > 0 && slices.Equal(slices.Compact(chosen), right)), true

	case Ordering:
		options := slices.Clone(question.Options)
		slices.SortFunc(options, func(a, b Option) int { return a.Position - b.Position })
		right := make([]int64, len(options))
		for i, option := range options {
			right[i] = option.ID
		}
		return whole(slices.Equal(response.Order, right)), true

	case Matching:
		correct := 0
		for _, option := range question.Options {
			if same(response.Pairs[strconv.FormatInt(option.ID, 10)], option.Match, question.Language) {
				correct++
			}
		}
		return share(correct, len(question.Options)), true

	case FillBlank:
		correct := 0
		for blank, accepted := range question.Accepted {
			if blank < len(response.Blanks) && matches(response.Blanks[blank], accepted, question.Language) {
				correct++
			}
		}
		return share(correct, len(question.Accepted)), true

	case Translation, ShortAnswer:
		if strings.TrimSpace(response.Text) == "" {
			return 0, true
		}
		if matches(response.Text, question.Accepted[0], question.Language) {
			return 1, true
		}
	}
	return 0, false
}

func whole(right bool) float64 {
	if right {
		return 1
	}
	return 0
}

func share(correct, of int) float64 {
	if of == 0 {
		return 0
	}
	return float64(correct) / float64(of)
}

func matches(answer string, accepted []string, language string) bool {
	return slices.ContainsFunc(accepted, func(right string) bool { return same(answer, right, language) })
}

// same ignores what does not change the answer: case, apostrophes, spaces and, in Arabic, harakat.
func same(answer, right, language string) bool {
	fold := dictionary.NormalizeLatin
	if dictionary.Language(language) == dictionary.Arabic {
		fold = dictionary.NormalizeArabic
	}
	trim := func(text string) string { return strings.TrimRight(fold(text), " .!?؟") }
	return trim(answer) != "" && trim(answer) == trim(right)
}

// ParseResponse reads a stored or submitted answer.
func ParseResponse(data json.RawMessage) (Response, error) {
	var response Response
	err := json.Unmarshal(data, &response)
	return response, err
}
