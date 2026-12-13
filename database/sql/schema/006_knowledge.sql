CREATE TABLE sources.sources (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind       text NOT NULL CHECK (kind IN ('book', 'article', 'website', 'dictionary', 'person')),
    title      text NOT NULL,
    author     text NOT NULL DEFAULT '',
    publisher  text NOT NULL DEFAULT '',
    year       smallint,
    isbn       text,
    url        text,
    license    text NOT NULL DEFAULT ''
);

CREATE TABLE sources.citations (
    id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    source_id bigint NOT NULL REFERENCES sources.sources (id),
    entry_id  bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    sense_id  bigint REFERENCES lexicon.senses (id) ON DELETE SET NULL,
    locator   text NOT NULL DEFAULT '',
    quote     text NOT NULL DEFAULT ''
);
CREATE INDEX citations_entry ON sources.citations (entry_id);
CREATE INDEX citations_source ON sources.citations (source_id);

CREATE TABLE sources.contributors (
    id      bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id bigint UNIQUE REFERENCES identity.users (id) ON DELETE SET NULL,
    name    text NOT NULL,
    bio     text NOT NULL DEFAULT ''
);

CREATE TABLE sources.entry_contributors (
    entry_id       bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    contributor_id bigint NOT NULL REFERENCES sources.contributors (id) ON DELETE CASCADE,
    role           text NOT NULL CHECK (role IN ('author', 'editor', 'reviewer', 'translator', 'narrator')),
    PRIMARY KEY (entry_id, contributor_id, role)
);

-- A change to an entry: a draft on its way to visitors, or part of the history of what was published. The content is a
-- snapshot of the whole entry as its editor wrote it, which is why it is JSONB.
CREATE TABLE knowledge.revisions (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entry_id     bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    content      jsonb NOT NULL CHECK (jsonb_typeof(content) = 'object'),
    note         text,
    status       text NOT NULL CHECK (status IN ('draft', 'reviewed', 'published')),
    -- Counts up with every publication; apps ask for what came after the version they have.
    version      bigint UNIQUE,
    author_id    bigint NOT NULL REFERENCES identity.users (id),
    reviewer_id  bigint REFERENCES identity.users (id),
    publisher_id bigint REFERENCES identity.users (id),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CHECK (version IS NULL OR status = 'published')
);
CREATE INDEX revisions_entry ON knowledge.revisions (entry_id);
CREATE UNIQUE INDEX revisions_one_open ON knowledge.revisions (entry_id) WHERE status <> 'published';

-- A visitor's note that something looks wrong. It holds nothing about the visitor.
CREATE TABLE knowledge.reports (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entry_id    bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    message     text NOT NULL CHECK (char_length(message) BETWEEN 1 AND 500),
    resolved_at timestamptz,
    resolved_by bigint REFERENCES identity.users (id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reports_open ON knowledge.reports (created_at) WHERE resolved_at IS NULL;
CREATE INDEX reports_entry ON knowledge.reports (entry_id);
