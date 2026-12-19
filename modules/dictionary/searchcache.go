package dictionary

import "sync"

// mostCachedSearches is how many searches a cache keeps before it starts again.
const mostCachedSearches = 256

// searchCache keeps the answers to the latest searches. A page of results asks for one search several times (the
// ranking, the synonyms, the relevance of each card), and the dictionary does not change while it is held, so an answer
// is worked out once. An answer is shared by every request: it must not be changed.
type searchCache[Key comparable, Answer any] struct {
	mutex   sync.Mutex
	answers map[Key]Answer
}

// answer is the answer kept for the key, or what compute makes of it. Two requests that ask at once may both compute
// it; they make the same answer, so the last to finish is kept.
func (cache *searchCache[Key, Answer]) answer(key Key, compute func() Answer) Answer {
	cache.mutex.Lock()
	kept, found := cache.answers[key]
	cache.mutex.Unlock()
	if found {
		return kept
	}

	made := compute()
	cache.mutex.Lock()
	defer cache.mutex.Unlock()
	if cache.answers == nil || len(cache.answers) >= mostCachedSearches {
		cache.answers = make(map[Key]Answer, mostCachedSearches)
	}
	cache.answers[key] = made
	return made
}
