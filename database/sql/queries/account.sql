-- Erasing what says who an account was. community/access runs these together, in one transaction.

-- name: LockAccount :one
SELECT id, role FROM identity.users WHERE id = $1 AND anonymised_at IS NULL FOR UPDATE;

-- name: CountOtherAdmins :one
SELECT count(*) FROM identity.users WHERE role = 'admin' AND id <> $1 AND anonymised_at IS NULL;

-- name: AnonymiseUser :exec
UPDATE identity.users SET name = 'Deleted account', email = 'deleted-' || id || '@invalid', email_verified_at = NULL,
    password = '!', remember_token = NULL, role = 'learner', anonymised_at = now(), updated_at = now()
WHERE identity.users.id = sqlc.arg(user_id)::bigint;

-- name: AnonymiseProfile :exec
-- The handle is replaced, not freed: whoever took it next would inherit what @mentions it.
UPDATE community.profiles SET handle = 'deleted_' || user_id, display_name = 'Deleted account', bio = '',
    updated_at = now()
WHERE user_id = sqlc.arg(user_id)::bigint;

-- name: EraseRoles :exec
DELETE FROM access.user_roles WHERE user_id = $1;

-- name: EraseDecks :exec
DELETE FROM learning.decks WHERE owner_id = $1;
