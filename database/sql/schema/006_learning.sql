-- What a learner keeps: word lists to study and share, and their practice when they choose to keep it in their
-- account (it is kept in the browser otherwise).

CREATE TABLE learning.decks (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id   uuid NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    owner_id    bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    title       text NOT NULL,
    description text NOT NULL DEFAULT '',
    is_shared   boolean NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now(),
    -- Hidden by a moderator after a report.
    hidden      boolean NOT NULL DEFAULT false
);
CREATE INDEX decks_owner ON learning.decks (owner_id);

CREATE TABLE learning.deck_entries (
    deck_id  bigint NOT NULL REFERENCES learning.decks (id) ON DELETE CASCADE,
    entry_id bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    position integer NOT NULL CHECK (position >= 0),
    PRIMARY KEY (deck_id, entry_id)
);

CREATE TABLE community.deck_reports (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    deck_id    bigint NOT NULL REFERENCES learning.decks (id) ON DELETE CASCADE,
    reason     text NOT NULL CHECK (reason IN ('spam', 'abuse', 'wrong', 'copyright', 'other')),
    status     text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX deck_reports_open ON community.deck_reports (deck_id) WHERE status = 'open';

-- A learner's practice of one word in one skill, by the Leitner boxes (see lib/study.ts).
CREATE TABLE progress.study_records (
    user_id     bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    entry_id    bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    skill       text NOT NULL CHECK (skill IN ('meaning', 'spelling')),
    box         integer NOT NULL CHECK (box BETWEEN 0 AND 5),
    due_day     integer NOT NULL,
    recalls     integer NOT NULL CHECK (recalls >= 0),
    counted_day integer NOT NULL,
    answered_at bigint NOT NULL DEFAULT 0 CHECK (answered_at >= 0),
    PRIMARY KEY (user_id, entry_id, skill)
);
