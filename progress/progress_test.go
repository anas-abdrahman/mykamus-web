package progress

import (
	"testing"
	"time"
)

func TestStreak(t *testing.T) {
	date := func(number int) time.Time { return time.Date(2026, 12, number, 0, 0, 0, 0, time.UTC) }
	cases := []struct {
		days []time.Time
		want int
	}{
		{nil, 0},
		{[]time.Time{date(14)}, 1},
		{[]time.Time{date(14), date(13), date(12), date(10)}, 3},
		{[]time.Time{date(13), date(12)}, 2}, // nothing yet today keeps yesterday's streak
		{[]time.Time{date(12)}, 0},
	}
	for _, c := range cases {
		if got := streak(c.days, date(14)); got != c.want {
			t.Errorf("streak(%v) = %d, want %d", c.days, got, c.want)
		}
	}
}

func TestReviewSpacing(t *testing.T) {
	card := Card{}
	intervals := []int{}
	for range 3 {
		card = card.Next(5)
		intervals = append(intervals, card.Interval)
	}
	if intervals[0] != 1 || intervals[1] != 6 || intervals[2] <= 6 {
		t.Errorf("intervals = %v", intervals)
	}
	if forgotten := card.Next(1); forgotten.Repetitions != 0 || forgotten.Interval != 1 || forgotten.Ease < lowestEase {
		t.Errorf("a forgotten word: %+v", forgotten)
	}
}
