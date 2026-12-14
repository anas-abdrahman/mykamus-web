-- name: AddReputation :execrows
INSERT INTO reputation.events (user_id, kind, points, actor_id, content_id, proposal_id)
VALUES ($1, $2, $3, $4, $5, $6) ON CONFLICT DO NOTHING;

-- name: RemoveVoteReputation :exec
DELETE FROM reputation.events WHERE actor_id = $1 AND content_id = $2 AND kind IN ('upvoted', 'downvoted');

-- name: RemoveReputation :exec
DELETE FROM reputation.events WHERE actor_id = $1 AND content_id = $2 AND kind = $3;

-- name: Reputation :one
SELECT coalesce(sum(points), 0)::bigint FROM reputation.events WHERE user_id = $1;

-- name: AwardBadge :execrows
INSERT INTO progress.user_achievements (user_id, achievement_id)
SELECT sqlc.arg(user_id)::bigint, a.id FROM progress.achievements a WHERE a.code = sqlc.arg(code)::text
ON CONFLICT DO NOTHING;

-- name: ListBadges :many
SELECT a.code FROM progress.user_achievements u JOIN progress.achievements a ON a.id = u.achievement_id
WHERE u.user_id = $1 ORDER BY u.earned_at, a.code;
