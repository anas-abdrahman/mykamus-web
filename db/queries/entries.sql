-- name: VisibleEntries :many
SELECT * FROM entries WHERE NOT hidden ORDER BY id;

-- name: EntryByID :one
SELECT * FROM entries WHERE id = $1;

-- name: CountEntries :one
SELECT count(*) FROM entries;

-- name: CreateEmptyEntry :one
INSERT INTO entries (id, arabic, arabic_search, form, malay, english, hidden)
SELECT coalesce(max(id), 0) + 1, '', '', '', '', '', true FROM entries
RETURNING id;

-- name: UpdateEntry :exec
UPDATE entries
SET arabic = $2, arabic_search = $3, form = $4, malay = $5, english = $6, hidden = $7, updated_at = now()
WHERE id = $1;

-- name: DeleteEntry :exec
DELETE FROM entries WHERE id = $1;

-- name: CopyEntries :copyfrom
INSERT INTO entries (id, arabic, arabic_search, form, malay, english) VALUES ($1, $2, $3, $4, $5, $6);
