package babguess

import "sync"

// Cache keeps the last review, so a screen opened again and again reviews the dictionary once. It reviews again when
// asked about another dictionary, as after every publication, since the published dictionary is then a new one.
// It is safe for concurrent use; a request that arrives while a review runs waits for it.
type Cache struct {
	lock       sync.Mutex
	dictionary any
	report     Report
}

// Review returns the review of the dictionary, working it out only when the dictionary is not the one reviewed last.
// dictionary identifies it (a pointer to the published dictionary); entries lists its entries when a review is needed.
func (cache *Cache) Review(dictionary any, entries func() []Entry) Report {
	cache.lock.Lock()
	defer cache.lock.Unlock()
	if cache.dictionary != nil && cache.dictionary == dictionary {
		return cache.report
	}
	cache.report = Review(entries())
	cache.dictionary = dictionary
	return cache.report
}
