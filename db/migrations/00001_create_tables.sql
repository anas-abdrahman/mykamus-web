-- +goose Up
CREATE TABLE users (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name          text NOT NULL,
    email         text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    role          text NOT NULL CHECK (role IN ('admin', 'teacher')),
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE sessions (
    token  text PRIMARY KEY,
    data   bytea NOT NULL,
    expiry timestamptz NOT NULL
);
CREATE INDEX sessions_expiry_idx ON sessions (expiry);

-- The dictionary. Ids are those of the shipped dictionary, so bookmarks in the apps keep pointing at their words.
CREATE TABLE entries (
    id            bigint PRIMARY KEY,
    arabic        text NOT NULL,
    -- The spelling without diacritics that came with the shipped dictionary, used to find a word.
    arabic_search text NOT NULL,
    form          text NOT NULL,
    malay         text NOT NULL,
    english       text NOT NULL,
    hidden        boolean NOT NULL DEFAULT false,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now()
);

-- Every change to an entry: the drafts on their way to visitors, and the history of what was published.
CREATE TABLE entry_revisions (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entry_id     bigint NOT NULL REFERENCES entries (id) ON DELETE CASCADE,
    arabic       text NOT NULL,
    form         text NOT NULL,
    malay        text NOT NULL,
    english      text NOT NULL,
    hidden       boolean NOT NULL DEFAULT false,
    note         text,
    status       text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'reviewed', 'published')),
    -- Counts up with every publication; apps ask for what came after the version they have. The copy kept of how an
    -- entry was before its first change has none.
    version      bigint UNIQUE,
    author_id    bigint NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
    reviewer_id  bigint REFERENCES users (id) ON DELETE RESTRICT,
    publisher_id bigint REFERENCES users (id) ON DELETE RESTRICT,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX entry_revisions_entry_idx ON entry_revisions (entry_id);
-- An entry has at most one correction that is not published yet.
CREATE UNIQUE INDEX entry_revisions_one_open_idx ON entry_revisions (entry_id) WHERE status <> 'published';

-- +goose Down
DROP TABLE entry_revisions, entries, sessions, users;
