-- name: SaveSuggestion :exec
INSERT INTO ai.suggestions (entry_id, arabic, model, content, input_tokens, output_tokens, requested_by)
VALUES (sqlc.narg(entry_id), $1, $2, $3, $4, $5, $6);

-- name: CountRecentSuggestions :one
SELECT count(*) FROM ai.suggestions WHERE created_at > now() - interval '24 hours';
