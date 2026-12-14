-- name: AddContentReport :execrows
INSERT INTO moderation.reports (content_id, reporter_id, reason, details, snapshot)
SELECT c.id, sqlc.arg(reporter_id)::bigint, sqlc.arg(reason)::text, sqlc.arg(details)::text,
    btrim(c.title || E'\n' || c.body)
FROM community.contents c WHERE c.id = sqlc.arg(content_id)::bigint
ON CONFLICT (content_id, reporter_id) WHERE status = 'open' DO NOTHING;

-- name: ModerationQueue :many
SELECT c.public_id, c.kind, c.title, c.body, c.status, count(*)::bigint AS reports,
    min(r.created_at)::timestamptz AS first_reported, string_agg(DISTINCT r.reason, ',')::text AS reasons,
    -- The words as they were when first reported, whatever has happened to the text since.
    (array_agg(r.snapshot ORDER BY r.id))[1]::text AS reported_text
FROM moderation.reports r JOIN community.contents c ON c.id = r.content_id
WHERE r.status = 'open'
GROUP BY c.id ORDER BY count(*) DESC, min(r.created_at) LIMIT 100;

-- name: CloseReports :exec
UPDATE moderation.reports SET status = $2, closed_at = now() WHERE content_id = $1 AND status = 'open';

-- name: Suspend :exec
INSERT INTO moderation.suspensions (user_id, reason, until, created_by) VALUES ($1, $2, $3, $4);

-- name: LiftSuspensions :exec
UPDATE moderation.suspensions SET until = now() WHERE user_id = $1 AND until > now();

-- name: IsSuspended :one
SELECT EXISTS (SELECT 1 FROM moderation.suspensions WHERE user_id = $1 AND until > now());

-- name: WriteAudit :exec
INSERT INTO moderation.audit_log (actor_id, action, subject_type, subject_id, details) VALUES ($1, $2, $3, $4, $5);

-- name: ListAudit :many
SELECT * FROM moderation.audit_log ORDER BY id DESC LIMIT 100;

-- name: Notify :exec
INSERT INTO notifications.notifications (user_id, kind, actor_id, content_id) VALUES ($1, $2, $3, $4);

-- name: ListNotifications :many
-- A notification about a text the member can no longer read says nothing about it, so it is left out.
SELECT n.id, n.kind, p.handle AS actor, c.public_id AS content_id, c.title, n.read_at, n.created_at
FROM notifications.notifications n
LEFT JOIN community.profiles p ON p.user_id = n.actor_id
LEFT JOIN community.contents c ON c.id = n.content_id
WHERE n.user_id = sqlc.arg(viewer)::bigint
    AND (n.content_id IS NULL OR community.can_view(n.content_id, sqlc.arg(viewer)::bigint))
ORDER BY n.id DESC LIMIT 100;

-- name: CountUnread :one
SELECT count(*) FROM notifications.notifications n
WHERE n.user_id = sqlc.arg(viewer)::bigint AND n.read_at IS NULL
    AND (n.content_id IS NULL OR community.can_view(n.content_id, sqlc.arg(viewer)::bigint));

-- name: MarkRead :exec
UPDATE notifications.notifications SET read_at = now() WHERE user_id = $1 AND read_at IS NULL;
