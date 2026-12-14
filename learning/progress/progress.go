// Package progress keeps what a learner has done: the history of activities, the days studied and when to see a word
// again.
package progress

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"time"

	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
)

// Activity is one thing a learner finished. Kind is "lesson", "quiz", "speaking", "listening", "writing", "review" or
// "tutor", and Subject the id of what was done.
type Activity struct {
	Kind    string
	Subject int64
	// Percent is the result, when there is one.
	Percent *float64
	Points  int
	Seconds int
	At      time.Time
}

// Record adds an activity to the history and to the day's total. The day is that of At in its own time zone, so pass
// the learner's local time.
func Record(ctx context.Context, userID int64, activity Activity) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		params := queries.AddActivityParams{
			UserID: userID, Kind: activity.Kind, SubjectID: activity.Subject,
			Points: int32(activity.Points), Seconds: int32(activity.Seconds), OccurredAt: activity.At,
		}
		if activity.Percent != nil {
			params.Percent.Float64, params.Percent.Valid = *activity.Percent, true
		}
		if err := q.AddActivity(ctx, params); err != nil {
			return err
		}
		return q.AddStudyDay(ctx, queries.AddStudyDayParams{
			UserID: userID, Day: day(activity.At), Seconds: int32(activity.Seconds), Points: int32(activity.Points),
		})
	})
}

// The longest streak counted.
const mostDays = 3660

// Streak is how many days in a row the learner has studied, ending today or, if nothing is done yet today, yesterday.
func Streak(ctx context.Context, userID int64, now time.Time) (int, error) {
	days, err := repository.Queries(ctx).ListStudyDays(ctx, queries.ListStudyDaysParams{
		UserID: userID, Until: day(now), Most: mostDays,
	})
	if err != nil {
		return 0, err
	}
	return streak(days, day(now)), nil
}

// streak counts the unbroken run of days, newest first.
func streak(days []time.Time, today time.Time) int {
	next := today
	count := 0
	for _, studied := range days {
		studied = day(studied)
		if count == 0 && studied.Equal(today.AddDate(0, 0, -1)) {
			next = studied
		}
		if !studied.Equal(next) {
			break
		}
		count++
		next = next.AddDate(0, 0, -1)
	}
	return count
}

// day drops the time, keeping the date as seen where the time is.
func day(at time.Time) time.Time {
	year, month, number := at.Date()
	return time.Date(year, month, number, 0, 0, 0, 0, time.UTC)
}

// Card is where a learner stands with one word.
type Card struct {
	Ease        float64
	Interval    int
	Repetitions int
}

// The SM-2 method: how easy a word is starts here and never drops below the floor.
const (
	startingEase = 2.5
	lowestEase   = 1.3
)

// Next applies one review. quality is how well the word was remembered, from 0 (not at all) to 5 (at once); below 3 the
// word starts over.
func (c Card) Next(quality int) Card {
	quality = min(max(quality, 0), 5)
	if c.Ease == 0 {
		c.Ease = startingEase
	}

	if quality < 3 {
		c.Repetitions, c.Interval = 0, 1
	} else {
		switch c.Repetitions {
		case 0:
			c.Interval = 1
		case 1:
			c.Interval = 6
		default:
			c.Interval = int(math.Round(float64(c.Interval) * c.Ease))
		}
		c.Repetitions++
	}
	missed := float64(5 - quality)
	c.Ease = max(lowestEase, c.Ease+0.1-missed*(0.08+missed*0.02))
	return c
}

// Review records how well a word was remembered and returns the day to show it again.
func Review(ctx context.Context, userID, entryID int64, quality int, now time.Time) (time.Time, error) {
	var due time.Time
	err := db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		state, err := q.GetReviewState(ctx, queries.GetReviewStateParams{UserID: userID, EntryID: entryID})
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		card := Card{Ease: float64(state.Ease), Interval: int(state.IntervalDays), Repetitions: int(state.Repetitions)}.Next(quality)
		due = day(now).AddDate(0, 0, card.Interval)
		return q.SaveReviewState(ctx, queries.SaveReviewStateParams{
			UserID: userID, EntryID: entryID, Ease: float32(card.Ease),
			IntervalDays: int32(card.Interval), Repetitions: int32(card.Repetitions), DueOn: due,
		})
	})
	return due, err
}
