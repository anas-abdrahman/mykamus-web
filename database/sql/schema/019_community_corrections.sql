-- Corrections that members suggest and the community decides on. An approved one is published like any other
-- correction, so the apps receive it through /api/v1/changes.
CREATE TABLE community.corrections (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entry_id   bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    author_id  bigint NOT NULL REFERENCES identity.users (id),
    -- The entry as the member would have it, and as it was when they wrote that.
    content    jsonb NOT NULL CHECK (jsonb_typeof(content) = 'object'),
    previous   jsonb NOT NULL CHECK (jsonb_typeof(previous) = 'object'),
    note       text NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    -- outdated: the word changed before the suggestion was decided.
    status     text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected', 'outdated', 'undone')),
    -- Empty when the votes decided.
    decided_by bigint REFERENCES identity.users (id),
    decided_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX corrections_one_pending ON community.corrections (entry_id, author_id) WHERE status = 'pending';
CREATE INDEX corrections_listing ON community.corrections (status, id DESC);
CREATE INDEX corrections_author ON community.corrections (author_id, status);

-- One vote per member. The weight keeps what the vote counted for when it was cast: positive agrees.
CREATE TABLE community.correction_votes (
    correction_id bigint NOT NULL REFERENCES community.corrections (id) ON DELETE CASCADE,
    user_id       bigint NOT NULL REFERENCES identity.users (id),
    weight        smallint NOT NULL CHECK (weight IN (-2, -1, 1, 2)),
    created_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (correction_id, user_id)
);

-- Words that members may no longer suggest changes to.
CREATE TABLE community.locked_entries (
    entry_id   bigint PRIMARY KEY REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    locked_by  bigint NOT NULL REFERENCES identity.users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);
