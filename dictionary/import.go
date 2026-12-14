package dictionary

import (
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"go.laravel.com/db"

	"app/database/repository"
	"app/models"
)

// Seed is one line of the file a new database is filled from.
type Seed struct {
	ID int64 `json:"id"`
	// Spelling is the Arabic without diacritics.
	Spelling string     `json:"spelling"`
	Arabic   string     `json:"arabic"`
	Forms    []string   `json:"forms,omitempty"`
	Malay    [][]string `json:"malay,omitempty"`
	English  [][]string `json:"english,omitempty"`
}

// Content is the seed as the text of an entry.
func (s Seed) Content() models.Content {
	record := Record{Terms: s.terms()}
	return record.Content()
}

func (s Seed) terms() []models.Term {
	terms := []models.Term{{
		EntryID: s.ID, Language: string(Arabic), Kind: models.Headword, Text: s.Arabic,
	}}
	for position, form := range s.Forms {
		terms = append(terms, models.Term{
			EntryID: s.ID, Language: string(Arabic), Kind: models.Related, Position: position + 1, Text: form,
		})
	}
	for _, list := range []struct {
		language Language
		senses   [][]string
	}{{Malay, s.Malay}, {English, s.English}} {
		position := 0
		for sense, meanings := range list.senses {
			for _, meaning := range meanings {
				terms = append(terms, models.Term{
					EntryID: s.ID, Language: string(list.language), Kind: models.Meaning,
					Sense: sense, Position: position, Text: meaning,
				})
				position++
			}
		}
	}
	return terms
}

// ReadSeeds reads a gzipped file of one JSON entry per line.
func ReadSeeds(path string) ([]Seed, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	plain, err := gzip.NewReader(file)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}

	var seeds []Seed
	lines := bufio.NewScanner(plain)
	lines.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for lines.Scan() {
		var seed Seed
		if err := json.Unmarshal(lines.Bytes(), &seed); err != nil {
			return nil, fmt.Errorf("read %s, line %d: %w", path, len(seeds)+1, err)
		}
		seeds = append(seeds, seed)
	}
	return seeds, lines.Err()
}

// Import fills an empty database from a seed file. It returns how many words were added: none when there are words
// already.
func Import(ctx context.Context, path string) (int, error) {
	exists, err := repository.Queries(ctx).AnyEntry(ctx)
	if err != nil || exists {
		return 0, err
	}
	seeds, err := ReadSeeds(path)
	if err != nil {
		return 0, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for batch := range slices.Chunk(seeds, insertBatch) {
			if err := importBatch(ctx, batch); err != nil {
				return err
			}
		}
		return repository.Queries(ctx).ContinueEntryIDs(ctx)
	})
	if err != nil {
		return 0, fmt.Errorf("import %s: %w", path, err)
	}
	return len(seeds), nil
}

type entryRow struct {
	ID int64 `json:"id"`
}

type formRow struct {
	EntryID  int64  `json:"entry_id"`
	Language string `json:"language_code"`
	Script   string `json:"script_code"`
	Kind     string `json:"kind"`
	Position int    `json:"position"`
	Text     string `json:"text"`
}

type translationRow struct {
	EntryID  int64  `json:"entry_id"`
	Language string `json:"language_code"`
	Sense    int    `json:"sense_group"`
	Position int    `json:"position"`
	Text     string `json:"text"`
}

func importBatch(ctx context.Context, seeds []Seed) error {
	var entries []entryRow
	var forms []formRow
	var translations []translationRow
	for _, seed := range seeds {
		entries = append(entries, entryRow{seed.ID})
		terms := seed.terms()
		if seed.Spelling != "" {
			terms = append(terms, models.Term{EntryID: seed.ID, Language: string(Arabic), Kind: models.Spelling, Text: seed.Spelling})
		}
		for _, term := range terms {
			if term.Kind == models.Meaning {
				translations = append(translations, translationRow{seed.ID, term.Language, term.Sense, term.Position, term.Text})
			} else {
				forms = append(forms, formRow{seed.ID, term.Language, scripts[Language(term.Language)], string(term.Kind), term.Position, term.Text})
			}
		}
	}

	q := repository.Queries(ctx)
	for _, insert := range []struct {
		rows  any
		query func(context.Context, json.RawMessage) error
	}{{entries, q.ImportEntries}, {forms, q.ImportForms}, {translations, q.ImportTranslations}} {
		encoded, err := asRows(insert.rows)
		if err != nil {
			return err
		}
		if err := insert.query(ctx, encoded); err != nil {
			return err
		}
	}
	return nil
}
