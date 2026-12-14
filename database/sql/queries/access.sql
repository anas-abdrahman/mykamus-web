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
