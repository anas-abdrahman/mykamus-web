-- name: CreateQuestion :one
INSERT INTO assessment.questions (type, language_code, level_code, prompt, explanation, entry_id)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING id;

-- name: AddOption :one
INSERT INTO assessment.question_options (question_id, position, text, match_text, is_correct)
VALUES ($1, $2, $3, $4, $5) RETURNING id;

-- name: AddAcceptedAnswer :exec
INSERT INTO assessment.accepted_answers (question_id, blank, text) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING;

-- name: CreateQuiz :one
INSERT INTO assessment.quizzes (level_code, pass_percent, time_limit_seconds, status) VALUES ($1, $2, $3, $4) RETURNING id;

-- name: SetQuizText :exec
INSERT INTO assessment.quiz_texts (quiz_id, language_code, title, instructions) VALUES ($1, $2, $3, $4)
ON CONFLICT (quiz_id, language_code) DO UPDATE SET title = excluded.title, instructions = excluded.instructions;

-- name: PlaceQuestion :exec
INSERT INTO assessment.quiz_questions (quiz_id, question_id, position, points) VALUES ($1, $2, $3, $4);

-- name: GetQuiz :one
SELECT * FROM assessment.quizzes WHERE id = $1;

-- name: ListQuizQuestions :many
SELECT q.id, q.type, q.language_code, p.points FROM assessment.quiz_questions p
JOIN assessment.questions q ON q.id = p.question_id
WHERE p.quiz_id = $1 ORDER BY p.position;

-- name: ListQuizOptions :many
SELECT o.* FROM assessment.question_options o
JOIN assessment.quiz_questions p ON p.question_id = o.question_id
WHERE p.quiz_id = $1 ORDER BY o.question_id, o.position;

-- name: ListQuizAcceptedAnswers :many
SELECT a.question_id, a.blank, a.text FROM assessment.accepted_answers a
JOIN assessment.quiz_questions p ON p.question_id = a.question_id
WHERE p.quiz_id = $1 ORDER BY a.question_id, a.blank;

-- name: StartAttempt :one
INSERT INTO assessment.attempts (quiz_id, user_id) VALUES ($1, $2) RETURNING id;

-- name: LockAttempt :one
SELECT * FROM assessment.attempts WHERE id = $1 FOR UPDATE;

-- name: SaveAnswer :exec
INSERT INTO assessment.answers (attempt_id, quiz_id, question_id, response, points, marked_by)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (attempt_id, question_id)
DO UPDATE SET response = excluded.response, points = excluded.points, marked_by = excluded.marked_by;

-- name: MarkAnswer :execrows
UPDATE assessment.answers a SET points = sqlc.arg(points)::numeric, marked_by = sqlc.arg(marked_by)::text, feedback = sqlc.arg(feedback)
FROM assessment.quiz_questions p
WHERE a.attempt_id = sqlc.arg(attempt_id) AND a.question_id = sqlc.arg(question_id)
  AND p.quiz_id = a.quiz_id AND p.question_id = a.question_id AND sqlc.arg(points)::numeric <= p.points;

-- name: TallyAttempt :one
SELECT coalesce(sum(a.points), 0)::numeric AS score,
       count(*) FILTER (WHERE a.points IS NULL) AS unmarked
FROM assessment.answers a WHERE a.attempt_id = $1;

-- name: CloseAttempt :exec
UPDATE assessment.attempts SET status = $2, score = $3, max_score = $4, submitted_at = coalesce(submitted_at, now())
WHERE id = $1;

-- name: ListResults :many
SELECT quiz_id::bigint AS quiz_id, attempts, coalesce(best_percent, 0)::numeric AS best_percent, coalesce(passed, false)::boolean AS passed
FROM assessment.results WHERE user_id = sqlc.arg(user_id)::bigint ORDER BY quiz_id;
