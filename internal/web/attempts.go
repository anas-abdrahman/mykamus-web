package web

import (
	"sync"
	"time"
)

// attempts counts failures per key, so someone guessing passwords is stopped and staff are not.
type attempts struct {
	most   int
	window time.Duration

	mu     sync.Mutex
	failed map[string][]time.Time
}

func newAttempts(most int, window time.Duration) *attempts {
	return &attempts{most: most, window: window, failed: map[string][]time.Time{}}
}

func (a *attempts) blocked(key string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return len(a.recent(key)) >= a.most
}

func (a *attempts) fail(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.failed[key] = append(a.recent(key), time.Now())
}

func (a *attempts) clear(key string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.failed, key)
}

// recent drops what is older than the window. The lock must be held.
func (a *attempts) recent(key string) []time.Time {
	times := a.failed[key]
	for len(times) > 0 && time.Since(times[0]) > a.window {
		times = times[1:]
	}
	if len(times) == 0 {
		delete(a.failed, key)
		return nil
	}
	a.failed[key] = times
	return times
}
