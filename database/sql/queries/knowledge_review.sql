-- name: AddVerification :execrows
INSERT INTO knowledge.verifications (content_id, verified_by, note) VALUES ($1, $2, $3)
ON CONFLICT (content_id, verified_by) WHERE revoked_at IS NULL DO NOTHING;

-- name: RevokeVerification :execrows
UPDATE knowledge.verifications SET revoked_at = now()
WHERE content_id = $1 AND verified_by = $2 AND revoked_at IS NULL;

-- name: RevokeAllVerifications :exec
UPDATE knowledge.verifications SET revoked_at = now() WHERE content_id = $1 AND revoked_at IS NULL;

-- name: ListVerifications :many
SELECT p.handle, p.display_name, v.note, v.created_at FROM knowledge.verifications v
LEFT JOIN community.profiles p ON p.user_id = v.verified_by
WHERE v.content_id = $1 AND v.revoked_at IS NULL ORDER BY v.id;

-- name: CreateProposal :one
INSERT INTO knowledge.proposals (kind, entry_id, content_id, proposed_by, language_code, body)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, public_id;

-- name: LockProposal :one
SELECT * FROM knowledge.proposals WHERE public_id = $1 FOR UPDATE;

-- name: ListPendingProposals :many
SELECT * FROM knowledge.proposals WHERE status = 'pending' ORDER BY created_at, id LIMIT 100;

-- name: DecideProposal :exec
UPDATE knowledge.proposals SET status = $2, reviewed_by = $3, review_note = $4, reviewed_at = now() WHERE id = $1;

-- name: PublishKnowledgeArticle :one
INSERT INTO knowledge.articles (content_id, version, language_code, topic, title, body, author_id, published_by, proposal_id)
SELECT c.id, (SELECT coalesce(max(a.version), 0) + 1 FROM knowledge.articles a WHERE a.content_id = c.id),
    c.language_code, c.topic, c.title, c.body, c.author_id, sqlc.arg(publisher)::bigint, sqlc.arg(proposal_id)::bigint
FROM community.contents c WHERE c.id = sqlc.arg(content_id)::bigint
RETURNING id, public_id;

-- name: ListKnowledgeArticles :many
-- The newest version of each that has not been withdrawn.
SELECT * FROM (
    SELECT DISTINCT ON (content_id) * FROM knowledge.articles WHERE status = 'published'
    ORDER BY content_id, version DESC
) latest ORDER BY id DESC LIMIT sqlc.arg(most) OFFSET sqlc.arg(skip);

-- name: GetKnowledgeArticle :one
SELECT * FROM knowledge.articles WHERE public_id = $1;

-- name: WithdrawKnowledgeArticle :execrows
-- Every version of it, so that an older one does not come back in its place.
UPDATE knowledge.articles SET status = 'withdrawn', withdrawn_by = sqlc.arg(withdrawn_by)::bigint,
    withdrawn_at = now(), withdrawn_reason = sqlc.arg(reason)::text
WHERE content_id = sqlc.arg(content_id)::bigint AND status = 'published';

-- name: CiteContent :exec
INSERT INTO sources.citations (source_id, content_id, locator, quote, added_by)
VALUES ($1, sqlc.arg(content_id)::bigint, $2, $3, sqlc.arg(added_by)::bigint);

-- name: CiteArticle :exec
INSERT INTO sources.citations (source_id, article_id, locator, quote, added_by)
VALUES ($1, sqlc.arg(article_id)::bigint, $2, $3, sqlc.arg(added_by)::bigint);

-- name: CopyCitations :exec
-- A reference article keeps the sources its text had when it was accepted.
INSERT INTO sources.citations (source_id, article_id, locator, quote, added_by)
SELECT source_id, sqlc.arg(article_id)::bigint, locator, quote, added_by
FROM sources.citations WHERE content_id = sqlc.arg(content_id)::bigint;

-- name: ListContentCitations :many
SELECT s.kind, s.title, s.author, s.url, c.locator, c.quote FROM sources.citations c
JOIN sources.sources s ON s.id = c.source_id
WHERE c.content_id = sqlc.arg(content_id)::bigint ORDER BY c.id;

-- name: ListArticleCitations :many
SELECT s.kind, s.title, s.author, s.url, c.locator, c.quote FROM sources.citations c
JOIN sources.sources s ON s.id = c.source_id
WHERE c.article_id = sqlc.arg(article_id)::bigint ORDER BY c.id;

-- name: CiteEntry :exec
INSERT INTO sources.citations (source_id, entry_id, locator, quote, added_by)
VALUES ($1, sqlc.arg(entry_id)::bigint, $2, $3, sqlc.arg(added_by)::bigint);
