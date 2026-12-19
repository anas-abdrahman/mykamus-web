// Package dictcache keeps what is worked out from the whole dictionary (an index, a review, a list of problems), so a
// screen opened again and again works it out once. It works it out again when asked about another dictionary, as after
// every publication.
package dictcache

import (
	"log/slog"
	"reflect"
	"sync"
)

// Cache keeps the Result built from the entries of one dictionary. The zero value is ready to use and is safe for
// concurrent use; a request that arrives while the result is built waits for it, or with GetIfReady goes on without it.
//
// The dictionary is identified by a pointer to it (the published dictionary), compared by identity, so any kind of
// dictionary can be used. A source that is not a pointer has no identity: it is built for every time.
type Cache[Entries, Result any] struct {
	lock sync.Mutex
	// source is the dictionary the result was built for, held so that its address is not reused while it is cached.
	source any
	result Result
	// building is the dictionary a result is being built for in the background, if any.
	building any
}

// Get returns the result for the dictionary, building it only when the dictionary is not the one built for last.
// entries lists the entries of the dictionary when a result is needed. A build that fails leaves what was cached.
func (cache *Cache[Entries, Result]) Get(source any, entries func() Entries, build func(Entries) Result) Result {
	cache.lock.Lock()
	defer cache.lock.Unlock()
	if sameSource(cache.source, source) {
		return cache.result
	}
	result := build(entries())
	cache.source, cache.result, cache.building = source, result, nil
	return result
}

// GetIfReady returns the result for the dictionary when it is built, and otherwise starts building it in the
// background and reports false, so a page is not held up by it. A background build that fails is logged and forgotten,
// so the next request starts it again.
func (cache *Cache[Entries, Result]) GetIfReady(source any, entries func() Entries, build func(Entries) Result) (Result, bool) {
	cache.lock.Lock()
	defer cache.lock.Unlock()
	if sameSource(cache.source, source) {
		return cache.result, true
	}
	if !sameSource(cache.building, source) {
		cache.building = source
		listed := entries()
		go cache.buildInBackground(source, listed, build)
	}
	var nothing Result
	return nothing, false
}

// buildInBackground builds a result and keeps it, unless another dictionary was asked for meanwhile.
func (cache *Cache[Entries, Result]) buildInBackground(source any, listed Entries, build func(Entries) Result) {
	defer func() {
		if failure := recover(); failure != nil {
			slog.Error("dictionary cache: build failed", "failure", failure)
			cache.lock.Lock()
			defer cache.lock.Unlock()
			if sameSource(cache.building, source) {
				cache.building = nil
			}
		}
	}()
	result := build(listed)
	cache.lock.Lock()
	defer cache.lock.Unlock()
	if sameSource(cache.building, source) {
		cache.source, cache.result, cache.building = source, result, nil
	}
}

// sameSource reports whether two dictionaries are the same one: both pointers, to the same place. It never panics,
// whatever the dictionaries are made of.
func sameSource(first, second any) bool {
	firstValue, secondValue := reflect.ValueOf(first), reflect.ValueOf(second)
	return firstValue.Kind() == reflect.Pointer && secondValue.Kind() == reflect.Pointer && !firstValue.IsNil() &&
		firstValue.Type() == secondValue.Type() && firstValue.Pointer() == secondValue.Pointer()
}
