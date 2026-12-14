CREATE TABLE community.profiles (
    user_id      bigint PRIMARY KEY REFERENCES identity.users (id) ON DELETE CASCADE,
    handle       text NOT NULL UNIQUE CHECK (handle ~ '^[a-z0-9_]{3,30}$'),
    display_name text NOT NULL,
    bio          text NOT NULL DEFAULT '',
    avatar_id    bigint REFERENCES media.assets (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE community.groups (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id     uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    slug          text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9-]{3,60}$'),
    name          text NOT NULL,
    description   text NOT NULL DEFAULT '',
    language_code text NOT NULL REFERENCES language.languages (code),
    kind          text NOT NULL CHECK (kind IN ('community', 'class')),
    visibility    text NOT NULL CHECK (visibility IN ('public', 'private')),
    owner_id      bigint NOT NULL REFERENCES identity.users (id),
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE community.group_members (
    group_id  bigint NOT NULL REFERENCES community.groups (id) ON DELETE CASCADE,
    user_id   bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    role      text NOT NULL CHECK (role IN ('owner', 'moderator', 'member')),
    status    text NOT NULL CHECK (status IN ('active', 'pending', 'banned')),
    joined_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (group_id, user_id)
);
CREATE INDEX group_members_user ON community.group_members (user_id);

-- Everything a member writes: questions, answers, comments, articles. One table, so that votes, likes, reports and
-- verifications each point at one place. None of it is reference knowledge (see knowledge.articles).
CREATE TABLE community.contents (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id      uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    kind           text NOT NULL CHECK (kind IN ('question', 'answer', 'comment', 'article')),
    author_id      bigint NOT NULL REFERENCES identity.users (id),
    -- The question or article a reply belongs to; who may see the root decides who may see the reply.
    root_id        bigint REFERENCES community.contents (id),
    group_id       bigint REFERENCES community.groups (id),
    language_code  text NOT NULL REFERENCES language.languages (code),
    translation_of bigint REFERENCES community.contents (id) ON DELETE SET NULL,
    topic          text NOT NULL DEFAULT 'general'
        CHECK (topic IN ('general', 'lexicon', 'morphology', 'grammar', 'balaghah', 'translation', 'learning')),
    title          text NOT NULL DEFAULT '' CHECK (char_length(title) <= 200),
    body           text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 20000),
    -- public: listed. unlisted: whoever has the link. private: the author, or the members of its group.
    visibility     text NOT NULL DEFAULT 'public' CHECK (visibility IN ('public', 'unlisted', 'private')),
    -- deleted: taken back by its author. removed: taken down by a moderator. Neither can undo the other.
    status         text NOT NULL CHECK (status IN ('draft', 'published', 'deleted', 'removed')),
    normalized     text NOT NULL GENERATED ALWAYS AS (search.normalize(title || ' ' || body, language_code)) STORED,
    published_at   timestamptz,
    created_at     timestamptz NOT NULL DEFAULT now(),
    updated_at     timestamptz NOT NULL DEFAULT now(),
    CHECK ((kind IN ('answer', 'comment')) = (root_id IS NOT NULL))
);
CREATE INDEX contents_listing ON community.contents (kind, published_at DESC)
    WHERE status = 'published' AND visibility = 'public';
CREATE INDEX contents_root ON community.contents (root_id);
CREATE INDEX contents_author ON community.contents (author_id);
CREATE INDEX contents_group ON community.contents (group_id) WHERE group_id IS NOT NULL;
CREATE INDEX contents_search ON community.contents USING gin (normalized public.gin_trgm_ops);

-- What a text said before each edit.
CREATE TABLE community.content_revisions (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    content_id bigint NOT NULL REFERENCES community.contents (id),
    title      text NOT NULL,
    body       text NOT NULL,
    edited_by  bigint NOT NULL REFERENCES identity.users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX content_revisions_content ON community.content_revisions (content_id);

-- What members did, for their profile and group pages.
CREATE TABLE community.activities (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_id   bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    verb       text NOT NULL CHECK (verb IN ('asked', 'answered', 'commented', 'published', 'joined', 'taught')),
    content_id bigint REFERENCES community.contents (id),
    group_id   bigint REFERENCES community.groups (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX activities_actor ON community.activities (actor_id, id DESC);

-- A reply hangs under the right kind of thing: an answer under a question, a comment under a question or an article,
-- and in the same group. What kind a text is never changes.
CREATE OR REPLACE FUNCTION community.check_content() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    root community.contents;
BEGIN
    IF TG_OP = 'UPDATE' AND (NEW.kind <> OLD.kind OR NEW.root_id IS DISTINCT FROM OLD.root_id
            OR NEW.group_id IS DISTINCT FROM OLD.group_id) THEN
        RAISE EXCEPTION 'a text cannot change its kind or move' USING ERRCODE = 'check_violation';
    END IF;
    IF NEW.root_id IS NOT NULL THEN
        SELECT * INTO root FROM community.contents WHERE id = NEW.root_id;
        IF NEW.kind = 'answer' AND root.kind <> 'question' THEN
            RAISE EXCEPTION 'only a question takes answers' USING ERRCODE = 'check_violation';
        END IF;
        IF NEW.kind = 'comment' AND root.kind NOT IN ('question', 'article') THEN
            RAISE EXCEPTION 'a comment belongs to a question or an article' USING ERRCODE = 'check_violation';
        END IF;
        IF NEW.group_id IS DISTINCT FROM root.group_id THEN
            RAISE EXCEPTION 'a reply stays in the group of what it replies to' USING ERRCODE = 'check_violation';
        END IF;
    END IF;
    RETURN NEW;
END
$$;
CREATE TRIGGER contents_checked BEFORE INSERT OR UPDATE ON community.contents
    FOR EACH ROW EXECUTE FUNCTION community.check_content();

-- What has been in front of others is never erased, so that reports, verifications and the record keep their subject.
CREATE OR REPLACE FUNCTION community.keep_content() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.published_at IS NOT NULL THEN
        RAISE EXCEPTION 'published content is deleted by status, not erased' USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN OLD;
END
$$;
CREATE TRIGGER contents_kept BEFORE DELETE ON community.contents
    FOR EACH ROW EXECUTE FUNCTION community.keep_content();

-- The one rule for who may read a text; every list and page asks here. A reply is readable only when what it replies
-- to is too. Zero is a visitor. Moderators get no extra reach here: see moderation.may_review.
CREATE OR REPLACE FUNCTION community.can_view(content bigint, viewer bigint) RETURNS boolean
    LANGUAGE sql STABLE AS $$
    SELECT coalesce(bool_and(
        (viewer <> 0 AND c.author_id = viewer)
        OR (c.status = 'published' AND (
            (c.visibility <> 'private' AND (g.id IS NULL OR g.visibility = 'public'))
            OR (g.id IS NOT NULL AND EXISTS (SELECT 1 FROM community.group_members m
                WHERE m.group_id = g.id AND m.user_id = viewer AND m.status = 'active'))
        ))
    ), false)
    FROM community.contents t
    JOIN community.contents c ON c.id = t.id OR c.id = t.root_id
    LEFT JOIN community.groups g ON g.id = c.group_id
    WHERE t.id = content
$$;
