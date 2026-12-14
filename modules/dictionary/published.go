package dictionary

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
)

// Published is the dictionary visitors see now. It is read from the database on first use and again after every
// publication, and searched in memory.
type Published struct {
	loading sync.Mutex
	current atomic.Pointer[Dictionary]
}

// Current is safe to use from any request.
func (p *Published) Current(ctx context.Context) (*Dictionary, error) {
	if current := p.current.Load(); current != nil {
		return current, nil
	}

	p.loading.Lock()
	defer p.loading.Unlock()

	// Another request may have loaded it while this one waited.
	if current := p.current.Load(); current != nil {
		return current, nil
	}
	return p.load(ctx)
}

// Refresh reads the dictionary again.
func (p *Published) Refresh(ctx context.Context) error {
	p.loading.Lock()
	defer p.loading.Unlock()

	_, err := p.load(ctx)
	return err
}

func (p *Published) load(ctx context.Context) (*Dictionary, error) {
	records, err := ReadAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("load the dictionary: %w", err)
	}

	loaded := New(records)
	phraseIDs, links, err := readPhrases(ctx)
	if err != nil {
		return nil, err
	}
	loaded.withPhrases(phraseIDs, links)
	senseRows, copies, err := readSenses(ctx)
	if err != nil {
		return nil, err
	}
	loaded.withSenses(senseRows, copies)
	p.current.Store(loaded)
	return loaded, nil
}
