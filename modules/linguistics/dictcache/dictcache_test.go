package dictcache

import (
	"sync/atomic"
	"testing"
	"time"
)

type dictionary struct{ words []string }

func listWords(words ...string) func() []string { return func() []string { return words } }

func countWords(words []string) int { return len(words) }

func TestGetBuildsOncePerDictionary(t *testing.T) {
	var cache Cache[[]string, int]
	first, second := &dictionary{}, &dictionary{}
	var builds atomic.Int32
	build := func(words []string) int { builds.Add(1); return len(words) }

	for range 3 {
		if got := cache.Get(first, listWords("a", "b"), build); got != 2 {
			t.Fatalf("first dictionary: %d", got)
		}
	}
	if got := cache.Get(second, listWords("a"), build); got != 1 {
		t.Fatalf("second dictionary: %d", got)
	}
	if builds.Load() != 2 {
		t.Errorf("built %d times, want 2", builds.Load())
	}
}

// A source that is not a pointer (a slice, which == would panic on) has no identity: it is built, with no panic.
func TestGetWithASourceThatIsNotAPointer(t *testing.T) {
	var cache Cache[[]string, int]
	source := &dictionary{words: []string{"a"}}
	cache.Get(source, listWords("a"), countWords)
	if got := cache.Get([]string{"not", "a", "pointer"}, listWords("a", "b", "c"), countWords); got != 3 {
		t.Errorf("a source that is not a pointer: %d, want it built", got)
	}
}

func TestGetIfReadyBuildsInTheBackground(t *testing.T) {
	var cache Cache[[]string, int]
	source := &dictionary{}
	if _, ready := cache.GetIfReady(source, listWords("a", "b"), countWords); ready {
		t.Fatal("ready before it was built")
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if got, ready := cache.GetIfReady(source, listWords("a", "b"), countWords); ready {
			if got != 2 {
				t.Fatalf("built %d, want 2", got)
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("never became ready")
}

// A background build that panics does not stop the program, and the next request builds again.
func TestGetIfReadyBuildsAgainAfterAFailedBuild(t *testing.T) {
	var cache Cache[[]string, int]
	source := &dictionary{}
	var attempts atomic.Int32
	build := func(words []string) int {
		if attempts.Add(1) == 1 {
			panic("broken dictionary")
		}
		return len(words)
	}
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if got, ready := cache.GetIfReady(source, listWords("a"), build); ready {
			if got != 1 || attempts.Load() < 2 {
				t.Fatalf("got %d after %d attempts", got, attempts.Load())
			}
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatal("never recovered from the failed build")
}
