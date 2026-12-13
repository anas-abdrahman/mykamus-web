-- name: OpenRevisionByID :one
SELECT * FROM entry_revisions WHERE id = $1 AND status <> 'published' FOR UPDATE;

-- name: RevisionsOfEntry :many
SELECT * FROM entry_revisions WHERE entry_id = $1 ORDER BY version DESC NULLS LAST, id DESC;

-- name: WaitingRevisions :many
SELECT * FROM entry_revisions WHERE status <> 'published' ORDER BY updated_at DESC LIMIT 100;

-- name: AllRevisions :many
SELECT * FROM entry_revisions ORDER BY id;

-- name: CountPublications :one
SELECT count(version) FROM entry_revisions;

-- name: CountRevisionsOfEntry :one
SELECT count(*) FROM entry_revisions WHERE entry_id = $1;

-- name: HasPublication :one
SELECT EXISTS (SELECT 1 FROM entry_revisions WHERE entry_id = $1 AND status = 'published');

-- Writes the draft of an entry. Changing a reviewed text makes it a draft again: the review was of the old words.
-- name: SaveDraft :exec
INSERT INTO entry_revisions (entry_id, arabic, form, malay, english, hidden, note, author_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (entry_id) WHERE status <> 'published' DO UPDATE
SET arabic = excluded.arabic, form = excluded.form, malay = excluded.malay, english = excluded.english,
    hidden = excluded.hidden, note = excluded.note, author_id = excluded.author_id,
    status = 'draft', reviewer_id = NULL, updated_at = now();

-- name: MarkReviewed :exec
UPDATE entry_revisions SET status = 'reviewed', reviewer_id = $2, updated_at = now() WHERE id = $1;

-- Held until the transaction ends, so versions are handed out in the order they become visible.
-- name: LockPublishing :exec
SELECT pg_advisory_xact_lock(7205190001);

-- name: MarkPublished :exec
UPDATE entry_revisions AS r
SET status = 'published', publisher_id = $2, updated_at = now(),
    version = (SELECT coalesce(max(other.version), 0) + 1 FROM entry_revisions AS other)
WHERE r.id = $1;

-- How an entry was before its first change.
-- name: KeepOriginal :exec
INSERT INTO entry_revisions (entry_id, arabic, form, malay, english, hidden, note, status, author_id, publisher_id)
SELECT e.id, e.arabic, e.form, e.malay, e.english, e.hidden, 'Asal', 'published', sqlc.arg(publisher_id)::bigint, sqlc.arg(publisher_id)::bigint
FROM entries AS e WHERE e.id = sqlc.arg(entry_id)::bigint;

-- name: DeleteRevision :exec
DELETE FROM entry_revisions WHERE id = $1;

-- name: PublishedAfter :many
SELECT * FROM entry_revisions WHERE status = 'published' AND version > sqlc.arg(after)::bigint ORDER BY version LIMIT sqlc.arg(most);
