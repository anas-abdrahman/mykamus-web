-- name: AnyEntry :one
SELECT EXISTS (SELECT 1 FROM lexicon.entries);

-- name: ImportEntries :exec
INSERT INTO lexicon.entries (id)
SELECT x.id FROM jsonb_to_recordset(@rows::jsonb) AS x(id bigint);

-- name: ImportForms :exec
INSERT INTO lexicon.forms (entry_id, language_code, script_code, kind, position, text)
SELECT x.entry_id, x.language_code, x.script_code, x.kind, x.position, x.text
FROM jsonb_to_recordset(@rows::jsonb)
    AS x(entry_id bigint, language_code text, script_code text, kind text, position smallint, text text);

-- name: ImportTranslations :exec
INSERT INTO translation.translations (entry_id, language_code, sense_group, position, text)
SELECT x.entry_id, x.language_code, x.sense_group, x.position, x.text
FROM jsonb_to_recordset(@rows::jsonb)
    AS x(entry_id bigint, language_code text, sense_group smallint, position smallint, text text);

-- name: ContinueEntryIDs :exec
-- After an import that brought its own ids, new entries are numbered after the last one.
SELECT setval(pg_get_serial_sequence('lexicon.entries', 'id'), (SELECT max(id) FROM lexicon.entries));

-- name: CreateEntry :one
INSERT INTO lexicon.entries (hidden) VALUES (true) RETURNING id;

-- name: GetEntry :one
SELECT * FROM lexicon.entries WHERE id = $1;

-- name: LockEntry :one
SELECT id FROM lexicon.entries WHERE id = $1 FOR UPDATE;

-- name: UpdateEntry :exec
UPDATE lexicon.entries SET part_of_speech_code = $2, hidden = $3, updated_at = now() WHERE id = $1;

-- name: DeleteEntry :exec
DELETE FROM lexicon.entries WHERE id = $1;

-- name: ListVisibleEntries :many
SELECT e.id, e.part_of_speech_code, r.letters AS root
FROM lexicon.entries e
LEFT JOIN morphology.entry_morphology m ON m.entry_id = e.id
LEFT JOIN morphology.roots r ON r.id = m.root_id
WHERE NOT e.hidden
ORDER BY e.id;

-- name: ListForms :many
SELECT entry_id, kind, position, text FROM lexicon.forms ORDER BY entry_id, position;

-- name: ListTranslations :many
SELECT entry_id, language_code, sense_group, position, text FROM translation.translations
ORDER BY entry_id, language_code, position;

-- name: ListExampleTexts :many
SELECT x.entry_id, x.id, t.language_code, t.text
FROM corpus.examples x
JOIN corpus.example_texts t ON t.example_id = x.id
WHERE x.entry_id IS NOT NULL
ORDER BY x.entry_id, x.position;

-- name: ListEntryForms :many
SELECT entry_id, kind, position, text FROM lexicon.forms WHERE entry_id = $1 ORDER BY position;

-- name: ListEntryTranslations :many
SELECT entry_id, language_code, sense_group, position, text FROM translation.translations
WHERE entry_id = $1 ORDER BY language_code, position;

-- name: ListEntryExampleTexts :many
SELECT x.entry_id, x.id, t.language_code, t.text
FROM corpus.examples x
JOIN corpus.example_texts t ON t.example_id = x.id
WHERE x.entry_id = sqlc.arg(entry_id)::bigint
ORDER BY x.position;

-- name: GetEntryRoot :one
SELECT r.letters FROM morphology.entry_morphology m
JOIN morphology.roots r ON r.id = m.root_id
WHERE m.entry_id = $1;

-- name: UpsertForm :exec
INSERT INTO lexicon.forms (entry_id, language_code, script_code, kind, position, text)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (entry_id, kind, position) DO UPDATE SET text = excluded.text;

-- name: DeleteFormsFrom :exec
DELETE FROM lexicon.forms WHERE entry_id = $1 AND kind = $2 AND position >= $3;

-- name: UpsertTranslation :exec
INSERT INTO translation.translations (entry_id, language_code, sense_group, position, text)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (entry_id, language_code, position)
DO UPDATE SET text = excluded.text, sense_group = excluded.sense_group;

-- name: DeleteTranslationsFrom :exec
DELETE FROM translation.translations WHERE entry_id = $1 AND language_code = $2 AND position >= $3;

-- name: UpsertExample :one
INSERT INTO corpus.examples (entry_id, position) VALUES (sqlc.arg(entry_id)::bigint, sqlc.arg(position))
ON CONFLICT (entry_id, position) DO UPDATE SET position = excluded.position
RETURNING id;

-- name: SetExampleText :exec
INSERT INTO corpus.example_texts (example_id, language_code, text) VALUES ($1, $2, $3)
ON CONFLICT (example_id, language_code) DO UPDATE SET text = excluded.text;

-- name: DeleteExampleText :exec
DELETE FROM corpus.example_texts WHERE example_id = $1 AND language_code = $2;

-- name: DeleteExamplesFrom :exec
DELETE FROM corpus.examples WHERE entry_id = sqlc.arg(entry_id)::bigint AND position >= sqlc.arg(position);

-- name: UpsertRoot :one
INSERT INTO morphology.roots (letters) VALUES ($1)
ON CONFLICT (language_code, letters) DO UPDATE SET letters = excluded.letters
RETURNING id;

-- name: SetEntryRoot :exec
INSERT INTO morphology.entry_morphology (entry_id, root_id) VALUES ($1, $2)
ON CONFLICT (entry_id) DO UPDATE SET root_id = excluded.root_id, review_status = 'unverified', verified_by = NULL,
    verified_at = NULL
WHERE morphology.entry_morphology.root_id IS DISTINCT FROM excluded.root_id;
