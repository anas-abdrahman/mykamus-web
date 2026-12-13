CREATE TABLE discussion.questions (
    content_id         bigint PRIMARY KEY REFERENCES community.contents (id) ON DELETE CASCADE,
    accepted_answer_id bigint REFERENCES community.contents (id) ON DELETE SET NULL
);

CREATE TABLE discussion.comments (
    content_id bigint PRIMARY KEY REFERENCES community.contents (id) ON DELETE CASCADE,
    -- The question, answer, article or comment being replied to.
    on_id      bigint NOT NULL REFERENCES community.contents (id) ON DELETE CASCADE
);
CREATE INDEX comments_on ON discussion.comments (on_id);

CREATE TABLE discussion.votes (
    content_id bigint NOT NULL REFERENCES community.contents (id) ON DELETE CASCADE,
    user_id    bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    value      smallint NOT NULL CHECK (value IN (-1, 1)),
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (content_id, user_id)
);

CREATE TABLE publishing.articles (
    content_id bigint PRIMARY KEY REFERENCES community.contents (id) ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN ('article', 'note', 'tutorial', 'material')),
    summary    text NOT NULL DEFAULT ''
);

CREATE TABLE social.follows (
    follower_id bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    followee_id bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (follower_id, followee_id),
    CHECK (follower_id <> followee_id)
);
CREATE INDEX follows_followee ON social.follows (followee_id);

CREATE TABLE social.likes (
    content_id bigint NOT NULL REFERENCES community.contents (id) ON DELETE CASCADE,
    user_id    bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (content_id, user_id)
);

-- A saved piece of community content, or a saved word of the dictionary.
CREATE TABLE social.bookmarks (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    content_id bigint REFERENCES community.contents (id) ON DELETE CASCADE,
    entry_id   bigint REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    CHECK ((content_id IS NULL) <> (entry_id IS NULL))
);
CREATE UNIQUE INDEX bookmarks_content ON social.bookmarks (user_id, content_id) WHERE content_id IS NOT NULL;
CREATE UNIQUE INDEX bookmarks_entry ON social.bookmarks (user_id, entry_id) WHERE entry_id IS NOT NULL;

CREATE TABLE social.shares (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    content_id bigint NOT NULL REFERENCES community.contents (id) ON DELETE CASCADE,
    user_id    bigint REFERENCES identity.users (id) ON DELETE SET NULL,
    channel    text NOT NULL CHECK (channel IN ('link', 'whatsapp', 'telegram', 'facebook', 'x', 'email')),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX shares_content ON social.shares (content_id);
