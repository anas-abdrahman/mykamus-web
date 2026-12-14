-- name: CreateToken :exec
INSERT INTO identity.api_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3);

-- name: TokenUser :one
UPDATE identity.api_tokens SET last_used_at = now() WHERE token_hash = $1 AND expires_at > now() RETURNING user_id;

-- name: DeleteToken :exec
DELETE FROM identity.api_tokens WHERE token_hash = $1;

-- name: DeleteUserTokens :exec
DELETE FROM identity.api_tokens WHERE user_id = $1;

-- name: UserPermissions :many
SELECT DISTINCT p.permission_code FROM access.role_permissions p
WHERE p.role_code IN (
    SELECT CASE u.role WHEN 'teacher' THEN 'learner' ELSE u.role END FROM identity.users u WHERE u.id = sqlc.arg(user_id)::bigint
    UNION SELECT r.role_code FROM access.user_roles r WHERE r.user_id = sqlc.arg(user_id)::bigint AND r.role_code IN ('expert', 'editor', 'moderator')
);

-- name: UserRoles :many
SELECT CASE u.role WHEN 'teacher' THEN 'learner' ELSE u.role END AS role_code FROM identity.users u WHERE u.id = sqlc.arg(user_id)::bigint
UNION SELECT r.role_code FROM access.user_roles r WHERE r.user_id = sqlc.arg(user_id)::bigint AND r.role_code IN ('expert', 'editor', 'moderator')
ORDER BY 1;

-- name: GrantRole :exec
INSERT INTO access.user_roles (user_id, role_code, granted_by) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: RevokeRole :exec
DELETE FROM access.user_roles WHERE user_id = $1 AND role_code = $2;

-- name: AddExpertise :exec
INSERT INTO access.user_expertise (user_id, topic) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: ClearExpertise :exec
DELETE FROM access.user_expertise WHERE user_id = $1;

-- name: ListExpertise :many
SELECT topic FROM access.user_expertise WHERE user_id = $1 ORDER BY topic;
