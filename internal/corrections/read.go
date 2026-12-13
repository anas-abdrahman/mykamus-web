package corrections

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"

	"mykamus/internal/store"
)

// Detail is everything about one entry: what the dictionary holds, the open correction and the history.
type Detail struct {
	Entry   store.Entry
	Open    *store.EntryRevision // nil when nothing is waiting
	History []store.EntryRevision
	People  map[string]string // staff names by id
}

// Overview is what waits to be published.
type Overview struct {
	Waiting   []store.EntryRevision
	Published int64 // publications so far
}

// Entry returns the entry with the id, also when it is hidden from visitors.
func (s Service) Entry(ctx context.Context, id int64) (store.Entry, error) {
	entry, err := s.queries().EntryByID(ctx, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return store.Entry{}, ErrNotFound
	}
	return entry, err
}

// Detail reads one entry with its corrections.
func (s Service) Detail(ctx context.Context, id int64) (Detail, error) {
	entry, err := s.Entry(ctx, id)
	if err != nil {
		return Detail{}, err
	}
	revisions, err := s.queries().RevisionsOfEntry(ctx, id)
	if err != nil {
		return Detail{}, fmt.Errorf("revisions of entry %d: %w", id, err)
	}
	staff, err := s.queries().UserNames(ctx)
	if err != nil {
		return Detail{}, fmt.Errorf("staff names: %w", err)
	}

	detail := Detail{Entry: entry, History: []store.EntryRevision{}, People: map[string]string{}}
	for _, revision := range revisions {
		if revision.Status == statusPublished {
			detail.History = append(detail.History, revision)
		} else {
			detail.Open = &revision
		}
	}
	for _, person := range staff {
		detail.People[strconv.FormatInt(person.ID, 10)] = person.Name
	}
	return detail, nil
}

// Overview reads the drafts waiting and how much has been published.
func (s Service) Overview(ctx context.Context) (Overview, error) {
	waiting, err := s.queries().WaitingRevisions(ctx)
	if err != nil {
		return Overview{}, fmt.Errorf("waiting revisions: %w", err)
	}
	published, err := s.queries().CountPublications(ctx)
	if err != nil {
		return Overview{}, fmt.Errorf("count publications: %w", err)
	}
	return Overview{Waiting: waiting, Published: published}, nil
}

// Changes returns publications after a version, oldest first, and whether there are more.
func (s Service) Changes(ctx context.Context, after int64, most int32) ([]store.EntryRevision, bool, error) {
	revisions, err := s.queries().PublishedAfter(ctx, store.PublishedAfterParams{After: after, Most: most + 1})
	if err != nil {
		return nil, false, fmt.Errorf("changes after %d: %w", after, err)
	}
	if len(revisions) > int(most) {
		return revisions[:most], true, nil
	}
	return revisions, false, nil
}

// All returns every correction, for a backup.
func (s Service) All(ctx context.Context) ([]store.EntryRevision, error) {
	return s.queries().AllRevisions(ctx)
}

func (s Service) queries() *store.Queries { return store.New(s.Pool) }
