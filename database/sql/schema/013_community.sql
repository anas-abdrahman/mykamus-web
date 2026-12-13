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
    root_id        bigint REFERENCES community.contents (id) ON DELETE CASCADE,
    group_id       bigint REFERENCES community.groups (id),
    language_code  text NOT NULL REFERENCES language.languages (code),
    translation_of bigint REFERENCES community.contents (id) ON DELETE SET NULL,
    topic          text NOT NULL DEFAULT 'general'
        CHECK (topic IN ('general', 'lexicon', 'morphology', 'grammar', 'balaghah', 'translation', 'learning')),
    title          text NOT NULL DEFAULT '' CHECK (char_length(title) <= 200),
    body           text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 20000),
    -- public: listed. unlisted: whoever has the link. private: the author, or the members of its group.
    visibility     text NOT NULL DEFAULT 'public' CHECK (visibility IN ('public', 'unlisted', 'private')),
    status         text NOT NULL CHECK (status IN ('draft', 'published', 'removed')),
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
    content_id bigint NOT NULL REFERENCES community.contents (id) ON DELETE CASCADE,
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
    content_id bigint REFERENCES community.contents (id) ON DELETE CASCADE,
    group_id   bigint REFERENCES community.groups (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX activities_actor ON community.activities (actor_id, id DESC);
