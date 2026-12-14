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
    avatar_id = NULL, updated_at = now()
WHERE user_id = sqlc.arg(user_id)::bigint;

-- name: AnonymiseContributor :exec
UPDATE sources.contributors SET name = 'Deleted account', bio = '', user_id = NULL
WHERE user_id = sqlc.arg(user_id)::bigint;

-- name: EraseUnsharedContent :exec
-- Drafts and private texts were never public; with everything set, so is all they wrote. A reported text keeps its
-- words, which are the evidence, and moderation.reports holds its own copy either way.
UPDATE community.contents c SET title = '', body = '[deleted]', updated_at = now(),
    status = CASE WHEN c.status = 'removed' THEN 'removed' ELSE 'deleted' END
WHERE c.author_id = sqlc.arg(user_id)::bigint
    AND (sqlc.arg(everything)::boolean OR c.status = 'draft' OR c.visibility = 'private')
    AND NOT EXISTS (SELECT 1 FROM moderation.reports r WHERE r.content_id = c.id AND r.status = 'open');

-- name: EraseEditHistory :exec
-- Earlier wordings of the member's texts are theirs alone.
DELETE FROM community.content_revisions v USING community.contents c
WHERE c.id = v.content_id AND c.author_id = sqlc.arg(user_id)::bigint
    AND NOT EXISTS (SELECT 1 FROM moderation.reports r WHERE r.content_id = c.id);

-- name: EraseAccountKeys :exec
DELETE FROM identity.api_tokens WHERE user_id = $1;

-- name: EraseRoles :exec
DELETE FROM access.user_roles WHERE user_id = $1;

-- name: EraseFollows :exec
DELETE FROM social.follows WHERE follower_id = sqlc.arg(user_id)::bigint OR followee_id = sqlc.arg(user_id)::bigint;

-- name: EraseBookmarks :exec
DELETE FROM social.bookmarks WHERE user_id = $1;

-- name: EraseNotifications :exec
DELETE FROM notifications.notifications WHERE user_id = $1;

-- name: EraseMemberships :exec
DELETE FROM community.group_members WHERE user_id = $1;

-- name: EraseDecks :exec
DELETE FROM learning.decks WHERE owner_id = $1;

-- name: EraseStudy :exec
DELETE FROM progress.enrollments WHERE user_id = $1;

-- name: EraseLessonProgress :exec
DELETE FROM progress.lesson_progress WHERE user_id = $1;

-- name: EraseReviewStates :exec
DELETE FROM progress.review_states WHERE user_id = $1;

-- name: EraseStudyDays :exec
DELETE FROM progress.study_days WHERE user_id = $1;

-- name: EraseActivities :exec
DELETE FROM progress.activities WHERE user_id = $1;

-- name: EraseAchievements :exec
DELETE FROM progress.user_achievements WHERE user_id = $1;

-- name: EraseStudyPlans :exec
DELETE FROM progress.study_plans WHERE user_id = $1;

-- name: EraseTutoring :exec
DELETE FROM tutoring.sessions WHERE user_id = $1;

-- name: EraseQuizAttempts :exec
DELETE FROM assessment.attempts WHERE user_id = $1;

-- name: EraseWriting :exec
DELETE FROM writing.submissions WHERE user_id = $1;

-- name: EraseListening :exec
DELETE FROM listening.progress WHERE user_id = $1;

-- name: EraseSpeakingAttempts :exec
DELETE FROM speaking.attempts WHERE user_id = $1;

-- name: EraseRecordings :many
-- Returns the files the voice was in, so that their records go too.
DELETE FROM speaking.recordings WHERE user_id = $1 RETURNING audio_id;

-- name: DeleteAsset :exec
DELETE FROM media.assets WHERE id = $1;

-- name: HandOverGroups :exec
-- A group goes to its longest-standing moderator, or else member.
WITH heir AS (
    SELECT DISTINCT ON (m.group_id) m.group_id, m.user_id FROM community.group_members m
    JOIN community.groups g ON g.id = m.group_id
    WHERE g.owner_id = sqlc.arg(user_id)::bigint AND m.user_id <> sqlc.arg(user_id)::bigint AND m.status = 'active'
    ORDER BY m.group_id, m.role <> 'moderator', m.joined_at, m.user_id
), promoted AS (
    UPDATE community.group_members m SET role = 'owner' FROM heir
    WHERE m.group_id = heir.group_id AND m.user_id = heir.user_id
)
UPDATE community.groups g SET owner_id = heir.user_id FROM heir WHERE g.id = heir.group_id;

-- name: EraseProposalTexts :exec
UPDATE knowledge.proposals SET body = '[deleted]' WHERE proposed_by = $1 AND status <> 'accepted';
