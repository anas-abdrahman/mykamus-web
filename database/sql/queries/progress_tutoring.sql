-- name: Enroll :exec
INSERT INTO progress.enrollments (user_id, course_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: SaveLessonProgress :exec
-- Progress only moves forward; a lesson once completed stays completed.
INSERT INTO progress.lesson_progress (user_id, lesson_id, percent, completed_at)
VALUES (sqlc.arg(user_id), sqlc.arg(lesson_id), sqlc.arg(percent)::smallint,
        CASE WHEN sqlc.arg(percent)::smallint = 100 THEN now() END)
ON CONFLICT (user_id, lesson_id) DO UPDATE SET percent = greatest(progress.lesson_progress.percent, excluded.percent),
    completed_at = coalesce(progress.lesson_progress.completed_at, excluded.completed_at), updated_at = now();

-- name: GetLessonProgress :one
SELECT * FROM progress.lesson_progress WHERE user_id = $1 AND lesson_id = $2;

-- name: AddActivity :exec
INSERT INTO progress.activities (user_id, kind, subject_id, percent, points, seconds, occurred_at)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: AddStudyDay :exec
INSERT INTO progress.study_days (user_id, day, seconds, points) VALUES ($1, $2, $3, $4)
ON CONFLICT (user_id, day) DO UPDATE SET seconds = progress.study_days.seconds + excluded.seconds,
    points = progress.study_days.points + excluded.points;

-- name: ListStudyDays :many
SELECT day FROM progress.study_days WHERE user_id = $1 AND day <= sqlc.arg(until)::date ORDER BY day DESC LIMIT sqlc.arg(most);

-- name: ListActivities :many
SELECT * FROM progress.activities WHERE user_id = $1 ORDER BY occurred_at DESC, id DESC LIMIT $2;

-- name: GetReviewState :one
SELECT * FROM progress.review_states WHERE user_id = $1 AND entry_id = $2;

-- name: SaveReviewState :exec
INSERT INTO progress.review_states (user_id, entry_id, ease, interval_days, repetitions, due_on)
VALUES ($1, $2, $3, $4, $5, $6)
ON CONFLICT (user_id, entry_id) DO UPDATE SET ease = excluded.ease, interval_days = excluded.interval_days,
    repetitions = excluded.repetitions, due_on = excluded.due_on, updated_at = now();

-- name: ListDueReviews :many
SELECT entry_id FROM progress.review_states WHERE user_id = $1 AND due_on <= sqlc.arg(day)::date ORDER BY due_on, entry_id LIMIT sqlc.arg(most);

-- name: CreateAchievement :one
INSERT INTO progress.achievements (code, points) VALUES ($1, $2) RETURNING id;

-- name: SetAchievementText :exec
INSERT INTO progress.achievement_texts (achievement_id, language_code, name, description) VALUES ($1, $2, $3, $4)
ON CONFLICT (achievement_id, language_code) DO UPDATE SET name = excluded.name, description = excluded.description;

-- name: AwardAchievement :execrows
INSERT INTO progress.user_achievements (user_id, achievement_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: CreateStudyPlan :one
INSERT INTO progress.study_plans (user_id, path_id, target_level, daily_minutes, ends_on) VALUES ($1, $2, $3, $4, $5) RETURNING id;

-- name: RetireStudyPlans :exec
UPDATE progress.study_plans SET is_active = false WHERE user_id = $1 AND is_active;

-- name: CreateTutorSession :one
INSERT INTO tutoring.sessions (user_id, target_language_code, explanation_language_code, level_code, topic)
VALUES ($1, $2, $3, $4, $5) RETURNING id;

-- name: AddTutorMessage :one
INSERT INTO tutoring.messages (session_id, position, role, content, model)
SELECT sqlc.arg(session_id)::bigint, coalesce(max(position) + 1, 0), sqlc.arg(role)::text, sqlc.arg(content)::text, sqlc.arg(model)::text
FROM tutoring.messages WHERE session_id = sqlc.arg(session_id)::bigint
RETURNING id, position;

-- name: ListTutorMessages :many
SELECT * FROM tutoring.messages WHERE session_id = $1 ORDER BY position;

-- name: AddMessageReference :exec
INSERT INTO tutoring.message_references (message_id, entry_id, rule_id) VALUES ($1, $2, $3);

-- name: SaveTutorFeedback :exec
INSERT INTO tutoring.feedback (message_id, user_id, helpful, comment) VALUES ($1, $2, $3, $4)
ON CONFLICT (message_id, user_id) DO UPDATE SET helpful = excluded.helpful, comment = excluded.comment;

-- name: CreateTutorEvaluation :one
INSERT INTO tutoring.evaluations (session_id, source, score, summary, model) VALUES ($1, $2, $3, $4, $5) RETURNING id;

-- name: VerifyTutorEvaluation :execrows
UPDATE tutoring.evaluations SET verified_by = $2 WHERE id = $1;
