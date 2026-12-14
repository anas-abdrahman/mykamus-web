-- name: CreateProfile :exec
INSERT INTO community.profiles (user_id, handle, display_name) VALUES ($1, $2, $3);

-- name: UpdateProfile :exec
UPDATE community.profiles SET display_name = $2, bio = $3, updated_at = now() WHERE user_id = $1;

-- name: GetProfile :one
SELECT * FROM community.profiles WHERE user_id = $1;

-- name: GetProfileByHandle :one
SELECT * FROM community.profiles WHERE handle = $1;

-- name: HandleTaken :one
SELECT EXISTS (SELECT 1 FROM community.profiles WHERE handle = $1);

-- name: CreateGroup :one
INSERT INTO community.groups (slug, name, description, language_code, kind, visibility, owner_id)
VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING *;

-- name: GetGroup :one
SELECT * FROM community.groups WHERE slug = $1;

-- name: GetGroupByID :one
SELECT * FROM community.groups WHERE id = $1;

-- name: ListPublicGroups :many
SELECT * FROM community.groups WHERE visibility = 'public' ORDER BY id DESC LIMIT sqlc.arg(most) OFFSET sqlc.arg(skip);

-- name: SetMember :exec
INSERT INTO community.group_members (group_id, user_id, role, status) VALUES ($1, $2, $3, $4)
ON CONFLICT (group_id, user_id) DO UPDATE SET role = excluded.role, status = excluded.status;

-- name: GetMember :one
SELECT * FROM community.group_members WHERE group_id = $1 AND user_id = $2;

-- name: RemoveMember :exec
DELETE FROM community.group_members WHERE group_id = $1 AND user_id = $2;

-- name: ListMembers :many
SELECT p.handle, p.display_name, m.role, m.status FROM community.group_members m
JOIN community.profiles p ON p.user_id = m.user_id
WHERE m.group_id = $1 ORDER BY m.joined_at, m.user_id LIMIT 200;

-- name: CreateContent :one
INSERT INTO community.contents
    (kind, author_id, root_id, group_id, language_code, translation_of, topic, title, body, visibility, status, published_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, sqlc.arg(status)::text,
    CASE WHEN sqlc.arg(status)::text = 'published' THEN now() END)
RETURNING id, public_id;

-- name: GetContent :one
SELECT * FROM community.contents WHERE public_id = $1;

-- name: GetContentByID :one
SELECT * FROM community.contents WHERE id = $1;

-- name: UpdateContent :exec
UPDATE community.contents SET title = $2, body = $3, visibility = $4, topic = $5, updated_at = now() WHERE id = $1;

-- name: SetContentStatus :exec
UPDATE community.contents SET status = sqlc.arg(status)::text, updated_at = now(),
    published_at = CASE WHEN sqlc.arg(status)::text = 'published' THEN coalesce(published_at, now()) ELSE published_at END
WHERE id = sqlc.arg(id);

-- name: SaveContentRevision :exec
INSERT INTO community.content_revisions (content_id, title, body, edited_by) VALUES ($1, $2, $3, $4);

-- name: ListPublicContent :many
-- What anyone may browse: published, public, in no private group. An empty search lists everything.
SELECT c.* FROM community.contents c
LEFT JOIN community.groups g ON g.id = c.group_id
WHERE c.kind = sqlc.arg(kind)::text AND c.status = 'published' AND c.visibility = 'public'
    AND (g.id IS NULL OR g.visibility = 'public')
    AND (sqlc.arg(pattern)::text = '' OR c.normalized LIKE '%' || sqlc.arg(pattern)::text || '%')
    AND (sqlc.arg(topic)::text = '' OR c.topic = sqlc.arg(topic)::text)
ORDER BY c.published_at DESC, c.id DESC LIMIT sqlc.arg(most) OFFSET sqlc.arg(skip);

-- name: ListGroupContent :many
-- A group's feed as this viewer may read it. Unlisted texts are reached by their link, not from a list.
SELECT * FROM community.contents
WHERE group_id = sqlc.arg(group_id)::bigint AND kind = sqlc.arg(kind)::text AND status = 'published'
    AND visibility <> 'unlisted' AND community.can_view(id, sqlc.arg(viewer)::bigint)
ORDER BY published_at DESC, id DESC LIMIT sqlc.arg(most) OFFSET sqlc.arg(skip);

-- name: ListOwnContent :many
SELECT * FROM community.contents WHERE author_id = $1 AND kind = sqlc.arg(kind)::text
ORDER BY id DESC LIMIT sqlc.arg(most) OFFSET sqlc.arg(skip);

-- name: ListAnswers :many
SELECT * FROM community.contents
WHERE root_id = sqlc.arg(root_id)::bigint AND kind = 'answer' AND status = 'published'
    AND community.can_view(id, sqlc.arg(viewer)::bigint)
ORDER BY id LIMIT 200;

-- name: ListComments :many
SELECT sqlc.embed(c), m.on_id FROM community.contents c JOIN discussion.comments m ON m.content_id = c.id
WHERE c.root_id = sqlc.arg(root_id)::bigint AND c.status = 'published'
    AND community.can_view(c.id, sqlc.arg(viewer)::bigint)
ORDER BY c.id LIMIT 500;

-- name: AddCommunityActivity :exec
INSERT INTO community.activities (actor_id, verb, content_id, group_id) VALUES ($1, $2, $3, $4);

-- name: ListProfileActivities :many
-- Only what a visitor may see, and only what is listed.
SELECT a.verb, a.created_at, c.public_id, c.title, c.kind FROM community.activities a
JOIN community.contents c ON c.id = a.content_id
LEFT JOIN community.contents r ON r.id = c.root_id
WHERE a.actor_id = $1 AND c.visibility = 'public' AND (r.id IS NULL OR r.visibility = 'public')
    AND community.can_view(c.id, 0)
ORDER BY a.id DESC LIMIT 20;

-- name: CreateForumQuestion :exec
INSERT INTO discussion.questions (content_id) VALUES ($1);

-- name: GetForumQuestion :one
SELECT * FROM discussion.questions WHERE content_id = $1;

-- name: AcceptAnswer :exec
UPDATE discussion.questions SET accepted_answer_id = $2 WHERE content_id = $1;

-- name: CreateComment :exec
INSERT INTO discussion.comments (content_id, on_id) VALUES ($1, $2);

-- name: GetVote :one
SELECT value FROM discussion.votes WHERE content_id = $1 AND user_id = $2;

-- name: SetVote :exec
INSERT INTO discussion.votes (content_id, user_id, value) VALUES ($1, $2, $3)
ON CONFLICT (content_id, user_id) DO UPDATE SET value = excluded.value;

-- name: DeleteVote :exec
DELETE FROM discussion.votes WHERE content_id = $1 AND user_id = $2;

-- name: ContentCounts :one
SELECT
    (SELECT coalesce(sum(v.value), 0) FROM discussion.votes v WHERE v.content_id = c.id)::bigint AS score,
    (SELECT count(*) FROM social.likes l WHERE l.content_id = c.id)::bigint AS likes,
    (SELECT count(*) FROM community.contents a WHERE a.root_id = c.id AND a.kind = 'answer' AND a.status = 'published')::bigint AS answers,
    (SELECT count(*) FROM knowledge.verifications k WHERE k.content_id = c.id AND k.revoked_at IS NULL)::bigint AS verifications,
    (SELECT count(*) FROM community.content_revisions e WHERE e.content_id = c.id)::bigint AS edits
FROM community.contents c WHERE c.id = $1;

-- name: CreateArticle :exec
INSERT INTO publishing.articles (content_id, kind, summary) VALUES ($1, $2, $3);

-- name: GetArticle :one
SELECT * FROM publishing.articles WHERE content_id = $1;

-- name: UpdateArticle :exec
UPDATE publishing.articles SET summary = $2 WHERE content_id = $1;

-- name: CountView :exec
INSERT INTO analytics.content_views (content_id, day) VALUES ($1, current_date)
ON CONFLICT (content_id, day) DO UPDATE SET views = analytics.content_views.views + 1;

-- name: Follow :execrows
INSERT INTO social.follows (follower_id, followee_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: Unfollow :exec
DELETE FROM social.follows WHERE follower_id = $1 AND followee_id = $2;

-- name: FollowCounts :one
SELECT (SELECT count(*) FROM social.follows a WHERE a.followee_id = sqlc.arg(user_id)::bigint)::bigint AS followers,
       (SELECT count(*) FROM social.follows b WHERE b.follower_id = sqlc.arg(user_id)::bigint)::bigint AS following;

-- name: ListFollowerIDs :many
SELECT follower_id FROM social.follows WHERE followee_id = $1 LIMIT 1000;

-- name: Like :exec
INSERT INTO social.likes (content_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: Unlike :exec
DELETE FROM social.likes WHERE content_id = $1 AND user_id = $2;

-- name: BookmarkContent :exec
INSERT INTO social.bookmarks (user_id, content_id) VALUES ($1, sqlc.arg(content_id)::bigint) ON CONFLICT DO NOTHING;

-- name: BookmarkEntry :exec
INSERT INTO social.bookmarks (user_id, entry_id) VALUES ($1, sqlc.arg(entry_id)::bigint) ON CONFLICT DO NOTHING;

-- name: UnbookmarkContent :exec
DELETE FROM social.bookmarks WHERE user_id = $1 AND content_id = sqlc.arg(content_id)::bigint;

-- name: UnbookmarkEntry :exec
DELETE FROM social.bookmarks WHERE user_id = $1 AND entry_id = sqlc.arg(entry_id)::bigint;

-- name: ListBookmarks :many
-- Saved things the member can still read. What has since become private, been removed or hidden is left out.
SELECT b.entry_id, c.public_id, c.kind, c.title, b.created_at FROM social.bookmarks b
LEFT JOIN community.contents c ON c.id = b.content_id
LEFT JOIN lexicon.entries e ON e.id = b.entry_id
WHERE b.user_id = sqlc.arg(viewer)::bigint
    AND CASE WHEN b.content_id IS NULL THEN NOT e.hidden
             ELSE community.can_view(b.content_id, sqlc.arg(viewer)::bigint) END
ORDER BY b.id DESC LIMIT 200;

-- name: AddShare :exec
INSERT INTO social.shares (content_id, user_id, channel) VALUES ($1, $2, $3);

-- name: LanguageExists :one
SELECT EXISTS (SELECT 1 FROM language.languages WHERE code = $1);

-- name: CanView :one
SELECT community.can_view(sqlc.arg(content_id)::bigint, sqlc.arg(viewer)::bigint)::boolean;

-- name: MayReview :one
SELECT moderation.may_review(sqlc.arg(content_id)::bigint)::boolean;
