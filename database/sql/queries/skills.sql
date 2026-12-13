-- name: CreateSpeakingExercise :one
INSERT INTO speaking.exercises (kind, language_code, level_code, prompt, expected_text, entry_id)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING id;

-- name: CreateRecording :one
INSERT INTO speaking.recordings (user_id, audio_id) VALUES ($1, $2) RETURNING id;

-- name: CreateSpeakingAttempt :one
INSERT INTO speaking.attempts (exercise_id, user_id, recording_id) VALUES ($1, $2, $3) RETURNING id;

-- name: CreateSpeakingEvaluation :one
INSERT INTO speaking.evaluations (attempt_id, source, overall, accuracy, fluency, completeness, feedback, model)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id;

-- name: VerifySpeakingEvaluation :execrows
UPDATE speaking.evaluations SET verified_by = $2 WHERE id = $1;

-- name: ListSpeakingHistory :many
SELECT a.id AS attempt_id, a.created_at, e.source, e.overall, e.verified_by
FROM speaking.attempts a
LEFT JOIN speaking.evaluations e ON e.attempt_id = a.id
WHERE a.user_id = $1 AND a.exercise_id = $2 ORDER BY a.id, e.id;

-- name: CreateTrack :one
INSERT INTO listening.tracks (audio_id, language_code, level_code, title, transcript) VALUES ($1, $2, $3, $4, $5) RETURNING id;

-- name: CreateListeningExercise :one
INSERT INTO listening.exercises (track_id, title) VALUES ($1, $2) RETURNING id;

-- name: PlaceListeningQuestion :exec
INSERT INTO listening.exercise_questions (exercise_id, question_id, position) VALUES ($1, $2, $3);

-- name: ListListeningQuestions :many
SELECT q.id, q.type, q.prompt FROM listening.exercise_questions p
JOIN assessment.questions q ON q.id = p.question_id
WHERE p.exercise_id = $1 ORDER BY p.position;

-- name: SaveListeningProgress :exec
INSERT INTO listening.progress (user_id, track_id, position_ms, completed_at)
VALUES (sqlc.arg(user_id), sqlc.arg(track_id), sqlc.arg(position_ms), CASE WHEN sqlc.arg(completed)::boolean THEN now() END)
ON CONFLICT (user_id, track_id) DO UPDATE SET position_ms = excluded.position_ms,
    completed_at = coalesce(listening.progress.completed_at, excluded.completed_at), updated_at = now();

-- name: GetListeningProgress :one
SELECT * FROM listening.progress WHERE user_id = $1 AND track_id = $2;

-- name: CreateWritingExercise :one
INSERT INTO writing.exercises (language_code, level_code, prompt, min_words, max_words) VALUES ($1, $2, $3, $4, $5) RETURNING id;

-- name: SubmitWriting :one
-- Numbers the learner's versions of one exercise 1, 2, 3 and so on.
INSERT INTO writing.submissions (exercise_id, user_id, version, body)
SELECT sqlc.arg(exercise_id)::bigint, sqlc.arg(user_id)::bigint, coalesce(max(version), 0) + 1, sqlc.arg(body)::text
FROM writing.submissions WHERE exercise_id = sqlc.arg(exercise_id)::bigint AND user_id = sqlc.arg(user_id)::bigint
RETURNING id, version;

-- name: AddWritingCorrection :exec
INSERT INTO writing.corrections (submission_id, source, start_at, end_at, replacement, explanation)
VALUES ($1, $2, $3, $4, $5, $6);

-- name: ListWritingCorrections :many
SELECT * FROM writing.corrections WHERE submission_id = $1 ORDER BY start_at, id;

-- name: CreateWritingEvaluation :one
INSERT INTO writing.evaluations (submission_id, source, score, feedback, model) VALUES ($1, $2, $3, $4, $5) RETURNING id;

-- name: VerifyWritingEvaluation :execrows
UPDATE writing.evaluations SET verified_by = $2 WHERE id = $1;
