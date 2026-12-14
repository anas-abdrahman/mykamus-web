-- Reports about what members wrote. Reports about dictionary entries, which need no account, stay in knowledge.reports.
CREATE TABLE moderation.reports (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    content_id  bigint NOT NULL REFERENCES community.contents (id),
    reporter_id bigint NOT NULL REFERENCES identity.users (id),
    -- What the text said when it was reported, whatever happens to it afterwards.
    snapshot    text NOT NULL,
    reason      text NOT NULL CHECK (reason IN ('spam', 'abuse', 'wrong', 'copyright', 'other')),
    details     text NOT NULL DEFAULT '' CHECK (char_length(details) <= 1000),
    status      text NOT NULL DEFAULT 'open' CHECK (status IN ('open', 'actioned', 'dismissed')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    closed_at   timestamptz
);
CREATE UNIQUE INDEX reports_one_open ON moderation.reports (content_id, reporter_id) WHERE status = 'open';
CREATE INDEX reports_queue ON moderation.reports (created_at) WHERE status = 'open';

-- A moderator reaches a text they could not otherwise read only while there is something to decide about it.
CREATE OR REPLACE FUNCTION moderation.may_review(content bigint) RETURNS boolean LANGUAGE sql STABLE AS $$
    SELECT EXISTS (SELECT 1 FROM moderation.reports r WHERE r.content_id = content AND r.status = 'open')
        OR EXISTS (SELECT 1 FROM community.contents c WHERE c.id = content AND c.status = 'removed')
$$;

-- A suspended account can read, and nothing else, until the time given.
CREATE TABLE moderation.suspensions (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    reason     text NOT NULL,
    until      timestamptz NOT NULL,
    created_by bigint NOT NULL REFERENCES identity.users (id),
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX suspensions_user ON moderation.suspensions (user_id, until);

-- Every act that changes what others see or may do. Rows are only ever added; no foreign keys, so the record outlives
-- what it is about.
CREATE TABLE moderation.audit_log (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    actor_id     bigint NOT NULL,
    action       text NOT NULL,
    subject_type text NOT NULL,
    subject_id   bigint NOT NULL,
    details      jsonb NOT NULL DEFAULT '{}',
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_log_subject ON moderation.audit_log (subject_type, subject_id);

CREATE OR REPLACE FUNCTION moderation.keep_audit_log() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'the audit log is append-only' USING ERRCODE = 'restrict_violation';
END
$$;
CREATE TRIGGER audit_log_append_only BEFORE UPDATE OR DELETE ON moderation.audit_log
    FOR EACH ROW EXECUTE FUNCTION moderation.keep_audit_log();

CREATE TABLE notifications.notifications (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    kind       text NOT NULL CHECK (kind IN
        ('answer', 'comment', 'mention', 'follow', 'accepted', 'verified', 'proposal_reviewed', 'achievement')),
    actor_id   bigint REFERENCES identity.users (id) ON DELETE CASCADE,
    content_id bigint REFERENCES community.contents (id) ON DELETE CASCADE,
    read_at    timestamptz,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX notifications_user ON notifications.notifications (user_id, id DESC);

-- How often each piece of content was opened, by day. Nothing about who opened it.
CREATE TABLE analytics.content_views (
    content_id bigint NOT NULL REFERENCES community.contents (id) ON DELETE CASCADE,
    day        date NOT NULL,
    views      integer NOT NULL DEFAULT 1 CHECK (views > 0),
    PRIMARY KEY (content_id, day)
);
