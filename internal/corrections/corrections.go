// Package corrections is the life of a change to the dictionary: written as a draft, reviewed, then published.
package corrections

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"mykamus/internal/dictionary"
	"mykamus/internal/store"
)

const statusPublished = "published"

// ErrNotFound means the entry or the unpublished revision does not exist.
var ErrNotFound = errors.New("not found")

// Words is one entry as an admin typed it.
type Words struct {
	Arabic  string `json:"arabic"`
	Form    string `json:"form"`
	Malay   string `json:"malay"`
	English string `json:"english"`
	Hidden  bool   `json:"hidden"`
	Note    string `json:"note"`
}

// Validate trims the words and returns a message for each field that is not acceptable.
func (w *Words) Validate() map[string]string {
	problems := map[string]string{}
	check := func(field string, text *string, most int) {
		*text = strings.TrimSpace(*text)
		if utf8.RuneCountInString(*text) > most {
			problems[field] = "Teks ini terlalu panjang."
		}
	}
	check("arabic", &w.Arabic, 500)
	check("form", &w.Form, 500)
	check("malay", &w.Malay, 1000)
	check("english", &w.English, 1000)
	check("note", &w.Note, 500)

	if w.Arabic == "" {
		problems["arabic"] = "Perkataan Arab diperlukan."
	}
	return problems
}

// Service changes the dictionary.
type Service struct {
	Pool      *pgxpool.Pool
	Published *dictionary.Published
}

// AddWord starts a new word under the next free id and returns that id. Visitors see nothing until it is published.
func (s Service) AddWord(ctx context.Context, author store.User, words Words) (int64, error) {
	var id int64
	err := s.transaction(ctx, func(queries *store.Queries) error {
		// Two admins adding at once must not be given the same id.
		if err := queries.LockPublishing(ctx); err != nil {
			return err
		}
		var err error
		if id, err = queries.CreateEmptyEntry(ctx); err != nil {
			return err
		}
		return queries.SaveDraft(ctx, draft(author, id, words))
	})
	return id, err
}

// SaveDraft writes the one unpublished correction of an entry.
func (s Service) SaveDraft(ctx context.Context, author store.User, entryID int64, words Words) error {
	return s.transaction(ctx, func(queries *store.Queries) error {
		if _, err := queries.EntryByID(ctx, entryID); err != nil {
			return err
		}
		return queries.SaveDraft(ctx, draft(author, entryID, words))
	})
}

// Discard drops a draft, and the word itself if it was new and never published.
func (s Service) Discard(ctx context.Context, revisionID int64) error {
	return s.transaction(ctx, func(queries *store.Queries) error {
		revision, err := queries.OpenRevisionByID(ctx, revisionID)
		if err != nil {
			return err
		}
		if err := queries.DeleteRevision(ctx, revision.ID); err != nil {
			return err
		}

		history, err := queries.CountRevisionsOfEntry(ctx, revision.EntryID)
		if err != nil || history > 0 {
			return err
		}
		entry, err := queries.EntryByID(ctx, revision.EntryID)
		if err != nil || !entry.Hidden || entry.Arabic != "" {
			return err
		}
		return queries.DeleteEntry(ctx, entry.ID)
	})
}

// Review records that someone checked the draft.
func (s Service) Review(ctx context.Context, reviewer store.User, revisionID int64) error {
	return s.transaction(ctx, func(queries *store.Queries) error {
		revision, err := queries.OpenRevisionByID(ctx, revisionID)
		if err != nil {
			return err
		}
		return queries.MarkReviewed(ctx, store.MarkReviewedParams{ID: revision.ID, ReviewerID: &reviewer.ID})
	})
}

// Publish puts the correction in front of visitors and apps.
func (s Service) Publish(ctx context.Context, publisher store.User, revisionID int64) error {
	err := s.transaction(ctx, func(queries *store.Queries) error {
		if err := queries.LockPublishing(ctx); err != nil {
			return err
		}
		revision, err := queries.OpenRevisionByID(ctx, revisionID)
		if err != nil {
			return err
		}
		entry, err := queries.EntryByID(ctx, revision.EntryID)
		if err != nil {
			return err
		}

		// Before an entry changes for the first time, its history gets a copy of how it was.
		changedBefore, err := queries.HasPublication(ctx, entry.ID)
		if err != nil {
			return err
		}
		if !changedBefore && entry.Arabic != "" {
			err := queries.KeepOriginal(ctx, store.KeepOriginalParams{PublisherID: publisher.ID, EntryID: entry.ID})
			if err != nil {
				return err
			}
		}

		// The shipped spelling still finds the word as long as the Arabic itself is unchanged.
		search := revision.Arabic
		if entry.Arabic == revision.Arabic {
			search = entry.ArabicSearch
		}
		err = queries.UpdateEntry(ctx, store.UpdateEntryParams{
			ID:           entry.ID,
			Arabic:       revision.Arabic,
			ArabicSearch: search,
			Form:         revision.Form,
			Malay:        revision.Malay,
			English:      revision.English,
			Hidden:       revision.Hidden,
		})
		if err != nil {
			return err
		}

		return queries.MarkPublished(ctx, store.MarkPublishedParams{ID: revision.ID, PublisherID: &publisher.ID})
	})
	if err != nil {
		return err
	}
	return s.Published.Refresh(ctx)
}

// transaction runs the work as one change, reporting a missing row as ErrNotFound.
func (s Service) transaction(ctx context.Context, work func(*store.Queries) error) error {
	err := pgx.BeginFunc(ctx, s.Pool, func(tx pgx.Tx) error { return work(store.New(tx)) })
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func draft(author store.User, entryID int64, words Words) store.SaveDraftParams {
	var note *string
	if words.Note != "" {
		note = &words.Note
	}
	return store.SaveDraftParams{
		EntryID:  entryID,
		Arabic:   words.Arabic,
		Form:     words.Form,
		Malay:    words.Malay,
		English:  words.English,
		Hidden:   words.Hidden,
		Note:     note,
		AuthorID: author.ID,
	}
}
