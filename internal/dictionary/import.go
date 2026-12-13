package dictionary

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	_ "modernc.org/sqlite" // reads the shipped dictionary file

	"mykamus/internal/store"
)

// Import fills an empty entries table from the SQLite file the Android app ships with. It returns how many words were
// added: none when the table already has words.
func Import(ctx context.Context, queries *store.Queries, path string) (int64, error) {
	existing, err := queries.CountEntries(ctx)
	if err != nil || existing > 0 {
		return 0, err
	}

	file, err := sql.Open("sqlite", "file:"+path+"?mode=ro")
	if err != nil {
		return 0, fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = file.Close() }()

	rows, err := file.QueryContext(ctx, `SELECT id, arab_cari, arab_ori, arab_des, melayu, english FROM kamus ORDER BY id`)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", path, err)
	}
	defer func() { _ = rows.Close() }()

	var entries []store.CopyEntriesParams
	for rows.Next() {
		var id int64
		var search, original, form, malay, english sql.NullString
		if err := rows.Scan(&id, &search, &original, &form, &malay, &english); err != nil {
			return 0, fmt.Errorf("read %s: %w", path, err)
		}

		entry := store.CopyEntriesParams{
			ID:           id,
			Arabic:       strings.TrimSpace(original.String),
			ArabicSearch: strings.TrimSpace(search.String),
			Form:         strings.TrimSpace(form.String),
			Malay:        strings.TrimSpace(malay.String),
			English:      strings.TrimSpace(english.String),
		}
		if entry.Arabic == "" {
			entry.Arabic = entry.ArabicSearch
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return 0, fmt.Errorf("read %s: %w", path, err)
	}

	return queries.CopyEntries(ctx, entries)
}
