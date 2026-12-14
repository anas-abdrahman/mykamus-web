-- How the dictionary is corrected. An admin edits an entry as a revision: a draft, then reviewed, then published,
-- each publication numbered (version) so the Android app can ask for what changed. A visitor reports a mistake; a
-- signed-in user suggests a correction, others vote, and only an admin decides. Votes never publish.

CREATE TABLE knowledge.revisions (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entry_id     bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    content      jsonb NOT NULL CHECK (jsonb_typeof(content) = 'object'),
    note         text,
    status       text NOT NULL CHECK (status IN ('draft', 'reviewed', 'published')),
    version      bigint UNIQUE,
    author_id    bigint NOT NULL REFERENCES identity.users (id),
    reviewer_id  bigint REFERENCES identity.users (id),
    publisher_id bigint REFERENCES identity.users (id),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    CHECK (version IS NULL OR status = 'published')
);
CREATE INDEX revisions_entry ON knowledge.revisions (entry_id);
-- An entry has at most one revision being worked on.
CREATE UNIQUE INDEX revisions_one_open ON knowledge.revisions (entry_id) WHERE status <> 'published';

-- "Something is wrong with this word", from the web or the app.
CREATE TABLE knowledge.reports (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entry_id    bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    message     text NOT NULL CHECK (char_length(message) BETWEEN 1 AND 500),
    resolved_at timestamptz,
    resolved_by bigint REFERENCES identity.users (id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reports_entry ON knowledge.reports (entry_id);
CREATE INDEX reports_open ON knowledge.reports (created_at) WHERE resolved_at IS NULL;

-- What the AI assistant suggested to an admin, kept to count its use and to show what it said.
CREATE TABLE assistant.suggestions (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entry_id      bigint REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    arabic        text NOT NULL,
    model         text NOT NULL,
    content       jsonb NOT NULL,
    input_tokens  integer NOT NULL DEFAULT 0 CHECK (input_tokens >= 0),
    output_tokens integer NOT NULL DEFAULT 0 CHECK (output_tokens >= 0),
    requested_by  bigint REFERENCES identity.users (id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX suggestions_entry ON assistant.suggestions (entry_id);
CREATE INDEX suggestions_created ON assistant.suggestions (created_at);

-- A correction a user suggests: the entry as they would have it (content) and as it was (previous).
CREATE TABLE community.corrections (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entry_id   bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    author_id  bigint NOT NULL REFERENCES identity.users (id),
    content    jsonb NOT NULL CHECK (jsonb_typeof(content) = 'object'),
    previous   jsonb NOT NULL CHECK (jsonb_typeof(previous) = 'object'),
    note       text NOT NULL DEFAULT '' CHECK (char_length(note) <= 500),
    status     text NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'approved', 'rejected', 'outdated', 'undone')),
    decided_by bigint REFERENCES identity.users (id),
    decided_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    hidden     boolean NOT NULL DEFAULT false
);
CREATE INDEX corrections_listing ON community.corrections (status, id DESC);
CREATE INDEX corrections_author ON community.corrections (author_id, status);
-- A user has at most one suggestion waiting for each entry.
CREATE UNIQUE INDEX corrections_one_pending ON community.corrections (entry_id, author_id) WHERE status = 'pending';

-- A vote ranks what waits for an admin; it never publishes.
CREATE TABLE community.correction_votes (
    correction_id bigint NOT NULL REFERENCES community.corrections (id) ON DELETE CASCADE,
    user_id       bigint NOT NULL REFERENCES identity.users (id),
    weight        smallint NOT NULL CHECK (weight IN (-2, -1, 1, 2)),
    created_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (correction_id, user_id)
);

CREATE TABLE community.correction_reports (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    correction_id bigint NOT NULL REFERENCES community.corrections (id) ON DELETE CASCADE,
    reporter_id   bigint NOT NULL REFERENCES identity.users (id),
    reason        text NOT NULL CHECK (reason IN ('spam', 'abuse', 'wrong', 'copyright', 'other')),
    details       text NOT NULL DEFAULT '' CHECK (char_length(details) <= 500),
    status        text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (correction_id, reporter_id)
);
CREATE INDEX correction_reports_open ON community.correction_reports (correction_id) WHERE status = 'open';

-- An entry an admin closed to suggestions.
CREATE TABLE community.locked_entries (
    entry_id   bigint PRIMARY KEY REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    locked_by  bigint NOT NULL REFERENCES identity.users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);
