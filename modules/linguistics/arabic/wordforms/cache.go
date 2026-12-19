package wordforms

import "app/modules/linguistics/dictcache"

// Cache keeps the index of the dictionary, building it when first asked and again when the dictionary changes. It is
// safe for concurrent use; a request that arrives while the index builds waits for it, or with IndexIfReady goes on
// without it. The dictionary is identified by a pointer to it (see dictcache).
type Cache struct {
	indexes dictcache.Cache[[]Entry, *Index]
}

// IndexIfReady returns the index of the dictionary when it is built, and otherwise starts building it in the
// background and returns nil, so a page is not held up by it.
func (cache *Cache) IndexIfReady(dictionary any, entries func() []Entry) *Index {
	index, _ := cache.indexes.GetIfReady(dictionary, entries, Build)
	return index
}

// Index returns the index of the dictionary, building it only when it is not the one indexed last.
func (cache *Cache) Index(dictionary any, entries func() []Entry) *Index {
	return cache.indexes.Get(dictionary, entries, Build)
}
