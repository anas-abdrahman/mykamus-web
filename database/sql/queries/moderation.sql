-- name: Suspend :exec
INSERT INTO moderation.suspensions (user_id, reason, until, created_by) VALUES ($1, $2, $3, $4);

-- name: LiftSuspensions :exec
UPDATE moderation.suspensions SET until = now() WHERE user_id = $1 AND until > now();

-- name: IsSuspended :one
SELECT EXISTS (SELECT 1 FROM moderation.suspensions WHERE user_id = $1 AND until > now());

-- name: WriteAudit :exec
INSERT INTO moderation.audit_log (actor_id, action, subject_type, subject_id, details) VALUES ($1, $2, $3, $4, $5);
