-- name: CreateProfile :exec
INSERT INTO community.profiles (user_id, handle, display_name) VALUES ($1, $2, $3);

-- name: GetProfileByHandle :one
SELECT * FROM community.profiles WHERE handle = $1;

-- name: HandleTaken :one
SELECT EXISTS (SELECT 1 FROM community.profiles WHERE handle = $1);
