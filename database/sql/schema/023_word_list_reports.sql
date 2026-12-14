-- Word lists a teacher shares by link: a visitor may report one, and staff may take it out of sight.
ALTER TABLE learning.decks ADD COLUMN hidden boolean NOT NULL DEFAULT false;

CREATE TABLE community.deck_reports (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    deck_id    bigint NOT NULL REFERENCES learning.decks (id) ON DELETE CASCADE,
    reason     text NOT NULL CHECK (reason IN ('spam', 'abuse', 'wrong', 'copyright', 'other')),
    status     text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'closed')),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX deck_reports_open ON community.deck_reports (deck_id) WHERE status = 'open';
