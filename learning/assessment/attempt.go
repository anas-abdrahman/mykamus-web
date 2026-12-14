package assessment

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
)

// Why an attempt cannot be submitted or marked.
var (
	ErrNotYours = errors.New("assessment: the attempt belongs to someone else")
	ErrClosed   = errors.New("assessment: the attempt is already submitted")
	ErrTooLate  = errors.New("assessment: the time for this quiz is over")
	ErrNoAnswer = errors.New("assessment: no such answer, or more points than the question is worth")
)

// What a slow network may add to a time limit.
const grace = 30 * time.Second

// Result is where an attempt stands.
type Result struct {
	Score    float64 `json:"score"`
	MaxScore float64 `json:"max_score"`
	// Waiting is how many answers a person still has to mark.
	Waiting int `json:"waiting"`
}

// Start begins a new attempt; earlier ones are kept.
func Start(ctx context.Context, quizID, userID int64) (int64, error) {
	return repository.Queries(ctx).StartAttempt(ctx, queries.StartAttemptParams{QuizID: quizID, UserID: userID})
}

// Submit hands in an attempt: every question of the quiz is marked, unanswered ones as zero.
func Submit(ctx context.Context, attemptID, userID int64, responses map[int64]Response) (Result, error) {
	var result Result
	err := db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		attempt, err := q.LockAttempt(ctx, attemptID)
		if err != nil {
			return repository.Found(err, "assessment.attempts")
		}
		if attempt.UserID != userID {
			return ErrNotYours
		}
		if attempt.Status != "in_progress" {
			return ErrClosed
		}
		quiz, err := q.GetQuiz(ctx, attempt.QuizID)
		if err != nil {
			return err
		}
		if quiz.TimeLimitSeconds.Valid {
			limit := time.Duration(quiz.TimeLimitSeconds.Int32)*time.Second + grace
			if date.Now(ctx).Sub(attempt.StartedAt) > limit {
				return ErrTooLate
			}
		}

		questions, err := questionsOf(ctx, attempt.QuizID)
		if err != nil {
			return err
		}
		for _, question := range questions {
			response := responses[question.ID]
			encoded, err := json.Marshal(response)
			if err != nil {
				return fmt.Errorf("encode an answer: %w", err)
			}
			answer := queries.SaveAnswerParams{
				AttemptID: attemptID, QuizID: attempt.QuizID, QuestionID: question.ID, Response: encoded,
			}
			if part, marked := Grade(question, response); marked {
				answer.Points.Float64, answer.Points.Valid = math.Round(part*question.Points*100)/100, true
				answer.MarkedBy = repository.Text("auto")
			}
			if err := q.SaveAnswer(ctx, answer); err != nil {
				return fmt.Errorf("save the answer of question %s: %w", strconv.FormatInt(question.ID, 10), err)
			}
			result.MaxScore += question.Points
		}
		return settle(ctx, attemptID, &result)
	})
	return result, err
}

// Mark gives points to an answer a machine could not judge, and closes the attempt once none is waiting. by is
// "teacher" or "ai".
func Mark(ctx context.Context, attemptID, questionID int64, points float64, by, feedback string) (Result, error) {
	var result Result
	err := db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		attempt, err := q.LockAttempt(ctx, attemptID)
		if err != nil {
			return repository.Found(err, "assessment.attempts")
		}
		changed, err := q.MarkAnswer(ctx, queries.MarkAnswerParams{
			AttemptID: attemptID, QuestionID: questionID, Points: points, MarkedBy: by, Feedback: feedback,
		})
		if err != nil {
			return err
		}
		if changed == 0 {
			return ErrNoAnswer
		}
		result.MaxScore = attempt.MaxScore.Float64
		return settle(ctx, attemptID, &result)
	})
	return result, err
}

// settle adds up the answers: graded when all are marked, otherwise submitted and waiting.
func settle(ctx context.Context, attemptID int64, result *Result) error {
	q := repository.Queries(ctx)
	tally, err := q.TallyAttempt(ctx, attemptID)
	if err != nil {
		return err
	}
	result.Score, result.Waiting = tally.Score, int(tally.Unmarked)

	status := "graded"
	if result.Waiting > 0 {
		status = "submitted"
	}
	closing := queries.CloseAttemptParams{ID: attemptID, Status: status}
	closing.Score.Float64, closing.Score.Valid = result.Score, true
	closing.MaxScore.Float64, closing.MaxScore.Valid = result.MaxScore, true
	return q.CloseAttempt(ctx, closing)
}

// questionsOf reads the questions of a quiz with what is needed to mark them.
func questionsOf(ctx context.Context, quizID int64) ([]Question, error) {
	q := repository.Queries(ctx)
	rows, err := q.ListQuizQuestions(ctx, quizID)
	if err != nil {
		return nil, err
	}
	options, err := q.ListQuizOptions(ctx, quizID)
	if err != nil {
		return nil, err
	}
	accepted, err := q.ListQuizAcceptedAnswers(ctx, quizID)
	if err != nil {
		return nil, err
	}

	questions := make([]Question, len(rows))
	place := map[int64]int{}
	for i, row := range rows {
		place[row.ID] = i
		questions[i] = Question{ID: row.ID, Type: row.Type, Language: row.LanguageCode, Points: row.Points, Accepted: map[int][]string{}}
	}
	for _, option := range options {
		question := &questions[place[option.QuestionID]]
		question.Options = append(question.Options, Option{
			ID: option.ID, Position: int(option.Position), Match: option.MatchText.String, IsCorrect: option.IsCorrect,
		})
	}
	for _, answer := range accepted {
		question := &questions[place[answer.QuestionID]]
		question.Accepted[int(answer.Blank)] = append(question.Accepted[int(answer.Blank)], answer.Text)
	}
	return questions, nil
}
