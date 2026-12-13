package dictionary

import (
	"context"
	"fmt"
	"sync/atomic"

	"mykamus/internal/store"
)

// Published is the dictionary visitors see now. It is reloaded after a publication.
type Published struct {
	queries *store.Queries
	current atomic.Pointer[Dictionary]
}

// Load reads the dictionary from the database.
func Load(ctx context.Context, queries *store.Queries) (*Published, error) {
	published := &Published{queries: queries}
	if err := published.Refresh(ctx); err != nil {
		return nil, err
	}
	return published, nil
}

// Current is safe to use from any request.
func (p *Published) Current() *Dictionary { return p.current.Load() }

// Refresh reads the dictionary again.
func (p *Published) Refresh(ctx context.Context) error {
	rows, err := p.queries.VisibleEntries(ctx)
	if err != nil {
		return fmt.Errorf("load the dictionary: %w", err)
	}
	p.current.Store(New(rows))
	return nil
}
