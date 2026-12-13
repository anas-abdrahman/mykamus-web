package dictionary

import (
	"context"
	"database/sql"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	_ "modernc.org/sqlite" // reads the shipped dictionary file
)

// importBatch keeps each insert well under PostgreSQL's limit of bound values.
const importBatch = 1000

// Import fills an empty entries table from the SQLite file the Android app ships with. It returns how many words were
// added: none when the table already has words.
func Import(ctx context.Context, path string) (int, error) {
	exists, err := db.Table("entries").Exists(ctx)
	if err != nil || exists {
		return 0, err
	}

	rows, err := read(ctx, path)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", path, err)
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for batch := range slices.Chunk(rows, importBatch) {
			if err := db.Table("entries").Insert(ctx, batch...); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("import %s: %w", path, err)
	}
	return len(rows), nil
}

func read(ctx context.Context, path string) ([]db.Values, error) {
	file, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()

	rows, err := file.QueryContext(ctx, `SELECT id, arab_cari, arab_ori, arab_des, melayu, english FROM kamus ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	now := date.Now(ctx)
	var entries []db.Values
	for rows.Next() {
		var id int64
		var search, original, form, malay, english sql.NullString
		if err := rows.Scan(&id, &search, &original, &form, &malay, &english); err != nil {
			return nil, err
		}

		arabic := strings.TrimSpace(original.String)
		if arabic == "" {
			arabic = strings.TrimSpace(search.String)
		}
		entries = append(entries, db.Values{
			"id":            id,
			"arabic":        arabic,
			"arabic_search": strings.TrimSpace(search.String),
			"form":          strings.TrimSpace(form.String),
			"malay":         strings.TrimSpace(malay.String),
			"english":       strings.TrimSpace(english.String),
			"created_at":    now,
			"updated_at":    now,
		})
	}
	return entries, rows.Err()
}
