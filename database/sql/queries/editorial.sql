-- name: LockPublishing :exec
-- Held until the transaction ends, so versions are handed out in the order they become visible.
SELECT pg_advisory_xact_lock(7205190001);

-- name: CreateRevision :one
INSERT INTO knowledge.revisions (entry_id, content, note, status, version, author_id, publisher_id)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id;

-- name: SaveDraft :exec
-- A changed text is a draft again: the review was of the old words.
INSERT INTO knowledge.revisions (entry_id, content, note, status, author_id) VALUES ($1, $2, $3, 'draft', $4)
ON CONFLICT (entry_id) WHERE status <> 'published'
DO UPDATE SET content = excluded.content, note = excluded.note, status = 'draft', author_id = excluded.author_id,
    reviewer_id = NULL, updated_at = now();

-- name: LockOpenRevision :one
SELECT * FROM knowledge.revisions WHERE id = $1 AND status <> 'published' FOR UPDATE;

-- name: ReviewRevision :exec
UPDATE knowledge.revisions SET status = 'reviewed', reviewer_id = $2, updated_at = now() WHERE id = $1;

-- name: PublishRevision :exec
UPDATE knowledge.revisions SET status = 'published', publisher_id = $2,
    version = (SELECT coalesce(max(version), 0) + 1 FROM knowledge.revisions), updated_at = now()
WHERE knowledge.revisions.id = $1;

-- name: DeleteRevision :exec
DELETE FROM knowledge.revisions WHERE id = $1;

-- name: CountEntryRevisions :one
SELECT count(*) FROM knowledge.revisions WHERE entry_id = $1;

-- name: HasPublishedRevision :one
SELECT EXISTS (SELECT 1 FROM knowledge.revisions WHERE entry_id = $1 AND status = 'published');

-- name: ListOpenRevisions :many
SELECT * FROM knowledge.revisions WHERE status <> 'published' ORDER BY updated_at DESC, id DESC LIMIT $1;

-- name: ListEntryRevisions :many
SELECT * FROM knowledge.revisions WHERE entry_id = $1 ORDER BY version DESC NULLS LAST, id DESC;

-- name: ListRevisions :many
SELECT * FROM knowledge.revisions ORDER BY id;

-- name: CountPublications :one
SELECT count(*) FROM knowledge.revisions WHERE version IS NOT NULL;

-- name: ListChanges :many
SELECT * FROM knowledge.revisions WHERE version > sqlc.arg(after)::bigint ORDER BY version LIMIT sqlc.arg(most);

-- name: CreateReport :exec
INSERT INTO knowledge.reports (entry_id, message) VALUES ($1, $2);

-- name: CountOpenReports :one
SELECT count(*) FROM knowledge.reports WHERE resolved_at IS NULL;

-- name: CountOpenEntryReports :one
SELECT count(*) FROM knowledge.reports WHERE entry_id = $1 AND resolved_at IS NULL;

-- name: ListOpenReports :many
SELECT * FROM knowledge.reports WHERE resolved_at IS NULL ORDER BY id DESC LIMIT $1;

-- name: ListOpenEntryReports :many
SELECT * FROM knowledge.reports WHERE entry_id = $1 AND resolved_at IS NULL ORDER BY id DESC;

-- name: ResolveReport :execrows
UPDATE knowledge.reports SET resolved_at = now(), resolved_by = $2 WHERE id = $1 AND resolved_at IS NULL;

-- name: CreateSource :one
INSERT INTO knowledge.sources (kind, title, author, publisher, year, url, license)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id;

-- name: CreateCitation :exec
INSERT INTO knowledge.citations (source_id, entry_id, locator, quote) VALUES ($1, $2, $3, $4);

-- name: ListCitations :many
SELECT s.title, s.author, c.locator, c.quote FROM knowledge.citations c
JOIN knowledge.sources s ON s.id = c.source_id
WHERE c.entry_id = $1 ORDER BY c.id;

-- name: CreateContributor :one
INSERT INTO knowledge.contributors (user_id, name) VALUES ($1, $2) RETURNING id;

-- name: AddEntryContributor :exec
INSERT INTO knowledge.entry_contributors (entry_id, contributor_id, role) VALUES ($1, $2, $3)
ON CONFLICT DO NOTHING;

-- name: ListEntryContributors :many
SELECT c.name, e.role FROM knowledge.entry_contributors e
JOIN knowledge.contributors c ON c.id = e.contributor_id
WHERE e.entry_id = $1 ORDER BY e.role, c.name;
