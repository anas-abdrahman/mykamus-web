-- What members need to keep the community decent: report a suggestion, block a person, agree to the terms first.
ALTER TABLE community.corrections ADD COLUMN hidden boolean NOT NULL DEFAULT false;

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

CREATE TABLE community.blocks (
    blocker_id bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    blocked_id bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (blocker_id, blocked_id),
    CHECK (blocker_id <> blocked_id)
);

CREATE TABLE community.terms_acceptances (
    user_id     bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    version     integer NOT NULL,
    accepted_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, version)
);
