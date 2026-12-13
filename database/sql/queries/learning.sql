-- name: CreateAsset :one
INSERT INTO media.assets (kind, disk, object_key, mime_type, size_bytes, duration_ms, language_code, uploaded_by)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8) RETURNING id;

-- name: GetAsset :one
SELECT * FROM media.assets WHERE id = $1;

-- name: CreateLesson :one
INSERT INTO learning.lessons (slug, target_language_code, level_code, minutes, status)
VALUES ($1, $2, $3, $4, $5) RETURNING id;

-- name: SetLessonText :exec
INSERT INTO learning.lesson_texts (lesson_id, language_code, title, summary) VALUES ($1, $2, $3, $4)
ON CONFLICT (lesson_id, language_code) DO UPDATE SET title = excluded.title, summary = excluded.summary;

-- name: CreateObjective :one
INSERT INTO learning.objectives (lesson_id, position) VALUES ($1, $2) RETURNING id;

-- name: SetObjectiveText :exec
INSERT INTO learning.objective_texts (objective_id, language_code, text) VALUES ($1, $2, $3)
ON CONFLICT (objective_id, language_code) DO UPDATE SET text = excluded.text;

-- name: ListObjectives :many
SELECT t.text FROM learning.objectives o JOIN learning.objective_texts t ON t.objective_id = o.id
WHERE o.lesson_id = $1 AND t.language_code = $2 ORDER BY o.position;

-- name: AddLessonBlock :exec
INSERT INTO learning.lesson_blocks (lesson_id, position, kind, language_code, body, media_id, entry_id, example_id, rule_id, quiz_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);

-- name: ListLessonBlocks :many
-- The blocks of one lesson for a reader of one language.
SELECT * FROM learning.lesson_blocks
WHERE lesson_id = sqlc.arg(lesson_id) AND (language_code IS NULL OR language_code = sqlc.arg(language)::text)
ORDER BY position;

-- name: CreateCourse :one
INSERT INTO learning.courses (slug, target_language_code, level_code, status) VALUES ($1, $2, $3, $4) RETURNING id;

-- name: SetCourseText :exec
INSERT INTO learning.course_texts (course_id, language_code, title, description) VALUES ($1, $2, $3, $4)
ON CONFLICT (course_id, language_code) DO UPDATE SET title = excluded.title, description = excluded.description;

-- name: PlaceLesson :exec
INSERT INTO learning.course_lessons (course_id, lesson_id, position) VALUES ($1, $2, $3);

-- name: ListCourseLessons :many
SELECT l.id, l.slug, t.title FROM learning.course_lessons c
JOIN learning.lessons l ON l.id = c.lesson_id
LEFT JOIN learning.lesson_texts t ON t.lesson_id = l.id AND t.language_code = sqlc.arg(language)
WHERE c.course_id = sqlc.arg(course_id)
ORDER BY c.position;

-- name: CreatePath :one
INSERT INTO learning.paths (slug, status) VALUES ($1, $2) RETURNING id;

-- name: SetPathText :exec
INSERT INTO learning.path_texts (path_id, language_code, title, description) VALUES ($1, $2, $3, $4)
ON CONFLICT (path_id, language_code) DO UPDATE SET title = excluded.title, description = excluded.description;

-- name: PlaceCourse :exec
INSERT INTO learning.path_courses (path_id, course_id, position) VALUES ($1, $2, $3);

-- name: ListPathCourses :many
SELECT c.id, c.slug FROM learning.path_courses p JOIN learning.courses c ON c.id = p.course_id
WHERE p.path_id = $1 ORDER BY p.position;

-- name: CreateDeck :one
INSERT INTO learning.decks (owner_id, title, description, is_shared) VALUES ($1, $2, $3, $4) RETURNING id;

-- name: AddDeckEntry :exec
INSERT INTO learning.deck_entries (deck_id, entry_id, position) VALUES ($1, $2, $3)
ON CONFLICT (deck_id, entry_id) DO UPDATE SET position = excluded.position;

-- name: ListDeckEntries :many
SELECT entry_id FROM learning.deck_entries WHERE deck_id = $1 ORDER BY position, entry_id;
