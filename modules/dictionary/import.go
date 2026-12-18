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

	"app/database/tables"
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
	// Hidden is a word folded into another with the same Arabic and meanings: its number still leads to that word.
	Hidden bool `json:"hidden,omitempty"`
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
	exists, err := Entries().Exists(ctx)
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
		// The entries brought their own ids, so new ones are numbered after the last. Raw: the builder has no way to move
		// a sequence.
		last, err := Entries().Max[int64](ctx, "id")
		if err != nil {
			return err
		}
		_, err = db.Exec(ctx, "SELECT setval(pg_get_serial_sequence(?, 'id'), ?)", tables.Entries, last)
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("import %s: %w", path, err)
	}
	return len(seeds), nil
}

// insertBatch is how many entries are read into one batch of an import.
const insertBatch = 5000

// RowsPerStatement is the most rows, or ids, one statement carries: with up to ten columns a row, it stays under
// PostgreSQL's limit of 65,535 parameters.
const RowsPerStatement = 5000

func importBatch(ctx context.Context, seeds []Seed) error {
	var entryRows, formRows, translationRows []db.Values
	for _, seed := range seeds {
		entryRows = append(entryRows, db.Values{"id": seed.ID, "hidden": seed.Hidden})
		terms := seed.terms()
		if seed.Spelling != "" {
			terms = append(terms, models.Term{EntryID: seed.ID, Language: string(Arabic), Kind: models.Spelling, Text: seed.Spelling})
		}
		for _, term := range terms {
			if term.Kind == models.Meaning {
				translationRows = append(translationRows, db.Values{
					"entry_id": seed.ID, "language_code": term.Language, "sense_group": term.Sense,
					"position": term.Position, "text": term.Text,
				})
			} else {
				formRows = append(formRows, db.Values{
					"entry_id": seed.ID, "language_code": term.Language, "script_code": models.ScriptOf(Language(term.Language)),
					"kind": string(term.Kind), "position": term.Position, "text": term.Text,
				})
			}
		}
	}

	for _, table := range []struct {
		name string
		rows []db.Values
	}{{tables.Entries, entryRows}, {tables.Forms, formRows}, {tables.Translations, translationRows}} {
		for chunk := range slices.Chunk(table.rows, RowsPerStatement) {
			if err := db.Table(table.name).Insert(ctx, chunk...); err != nil {
				return err
			}
		}
	}
	return nil
}
