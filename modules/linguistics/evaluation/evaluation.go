// Package evaluation measures the language engines against their gold sets: answers that teachers have checked. An
// engine is shown to learners only when it reaches the bar here, and a change to its rules must not lose a case it got
// right before. The gold sets are kept in gold/, one file for each engine, which a teacher can read and add to:
// the language, the input, the feature asked for, the answer wanted and a note on why.
package evaluation

import (
	"cmp"
	"embed"
	"encoding/csv"
	"fmt"
	"strings"

	"app/models"
	"app/modules/linguistics/engine"
)

// MinimumPrecision is the share of the parts an engine calls wrong that must really be wrong before learners see its
// corrections: calling a right word wrong costs a learner's trust more than a mistake missed.
const MinimumPrecision = 0.98

// MinimumRecall is the share of the real mistakes an engine must find before learners see its corrections. It starts
// low and is raised as the rules grow.
const MinimumRecall = 0.70

// goldFiles are the gold sets, built into the program so that it measures itself wherever it runs.
//
//go:embed gold/*.csv
var goldFiles embed.FS

// goldColumns are the columns of a gold set, in order.
var goldColumns = []string{"language", "input", "feature", "want", "note"}

// Case is one checked answer: the input, in its language, the feature of it asked for, and what the engine should
// answer. Note says why, for the teacher who reads the set; it may be empty.
type Case struct {
	Language models.Language
	Input    string
	Feature  engine.Feature
	Want     string
	Note     string
}

// Gold reads the gold set of an engine.
func Gold(name engine.Name) ([]Case, error) {
	file, err := goldFiles.Open("gold/" + string(name) + ".csv")
	if err != nil {
		return nil, fmt.Errorf("gold set %s: %w", name, err)
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("gold set %s: %w", name, err)
	}
	if len(rows) == 0 || len(rows[0]) != len(goldColumns) {
		return nil, fmt.Errorf("gold set %s: the first line must name the columns %v", name, goldColumns)
	}
	cases := make([]Case, 0, len(rows)-1)
	for _, row := range rows[1:] {
		cases = append(cases, Case{
			Language: models.Language(row[0]), Input: row[1], Feature: engine.Feature(row[2]), Want: row[3], Note: row[4],
		})
	}
	return cases, nil
}

// Miss is a case an engine answered wrongly, with what it answered.
type Miss struct {
	Case
	Got string
}

// Score is how an engine did on a gold set of readings: each answer right or wrong.
type Score struct {
	Total  int
	Right  int
	Misses []Miss
}

// Measure asks the engine, through answer, for each case and counts the right answers.
func Measure(cases []Case, answer func(Case) string) Score {
	score := Score{Total: len(cases), Misses: []Miss{}}
	for _, checked := range cases {
		if got := answer(checked); got == checked.Want {
			score.Right++
		} else {
			score.Misses = append(score.Misses, Miss{Case: checked, Got: got})
		}
	}
	return score
}

// Missing stands for a part of the text whose reading lacks the feature asked for, in an answer of several parts.
const Missing = "-"

// Answer asks the engine of each case's language to analyse its input, and gives the feature asked for of each part
// it reads, one after the other with a space between, Missing for a part without it; nothing when no engine (or a nil
// one) is given for the language. A word read as one part gives its feature alone.
func Answer(engines ...engine.Engine) func(Case) string {
	return func(checked Case) string {
		for _, languageEngine := range engines {
			if languageEngine == nil || languageEngine.Language() != checked.Language {
				continue
			}
			values := []string{}
			for _, reading := range languageEngine.Analyze(checked.Input).Readings {
				values = append(values, cmp.Or(reading.Features[checked.Feature], Missing))
			}
			return strings.Join(values, " ")
		}
		return ""
	}
}

// CheckFlags counts, over cases that give each part of a sentence the flag or Missing, how the parts an engine
// flagged match the parts a teacher flagged: the measure of an engine that finds mistakes.
func CheckFlags(cases []Case, answer func(Case) string, flag string) Checks {
	checks := Checks{}
	for _, checked := range cases {
		wanted, got := strings.Fields(checked.Want), strings.Fields(answer(checked))
		for index, want := range wanted {
			flagged := index < len(got) && got[index] == flag
			if want == flag {
				checks.Mistakes++
			}
			if flagged {
				checks.Flagged++
				if want == flag {
					checks.FlaggedRight++
				}
			}
		}
	}
	return checks
}

// Accuracy is the share of the cases answered rightly.
func (score Score) Accuracy() float64 { return share(score.Right, score.Total) }

// Checks counts how an engine did at finding mistakes: what it called wrong, how much of that was really wrong, and
// how many mistakes there were to find.
type Checks struct {
	Flagged      int
	FlaggedRight int
	Mistakes     int
}

// Precision is the share of what the engine called wrong that was really wrong.
func (checks Checks) Precision() float64 { return share(checks.FlaggedRight, checks.Flagged) }

// Recall is the share of the real mistakes the engine found.
func (checks Checks) Recall() float64 { return share(checks.FlaggedRight, checks.Mistakes) }

// Ready says whether the engine's corrections may be shown to learners.
func (checks Checks) Ready() bool {
	return checks.Flagged > 0 && checks.Precision() >= MinimumPrecision && checks.Recall() >= MinimumRecall
}

// share is part of whole as a fraction, nothing of nothing being nothing.
func share(part, whole int) float64 {
	if whole == 0 {
		return 0
	}
	return float64(part) / float64(whole)
}
