-- Someone qualified vouches for a piece of community content as it now reads. Editing the text withdraws it.
CREATE TABLE knowledge.verifications (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    content_id  bigint NOT NULL REFERENCES community.contents (id),
    verified_by bigint NOT NULL REFERENCES identity.users (id),
    note        text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now(),
    revoked_at  timestamptz
);
CREATE UNIQUE INDEX verifications_active ON knowledge.verifications (content_id, verified_by) WHERE revoked_at IS NULL;

CREATE OR REPLACE FUNCTION knowledge.check_verification() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM community.contents WHERE id = NEW.content_id AND author_id = NEW.verified_by) THEN
        RAISE EXCEPTION 'nobody verifies their own text' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END
$$;
CREATE TRIGGER verifications_checked BEFORE INSERT ON knowledge.verifications
    FOR EACH ROW EXECUTE FUNCTION knowledge.check_verification();

-- A member's offer to improve the reference knowledge. It changes nothing until an editor accepts it; dictionary
-- entries still change only through knowledge.revisions.
CREATE TABLE knowledge.proposals (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id     uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    kind          text NOT NULL CHECK (kind IN ('correction', 'example', 'translation', 'source', 'article')),
    entry_id      bigint REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    content_id    bigint REFERENCES community.contents (id),
    proposed_by   bigint NOT NULL REFERENCES identity.users (id),
    language_code text NOT NULL REFERENCES language.languages (code),
    body          text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 5000),
    status        text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'rejected')),
    reviewed_by   bigint REFERENCES identity.users (id),
    review_note   text NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now(),
    reviewed_at   timestamptz,
    CHECK (reviewed_by <> proposed_by),
    CHECK ((status = 'pending') = (reviewed_by IS NULL))
);
CREATE INDEX proposals_pending ON knowledge.proposals (created_at) WHERE status = 'pending';

-- Reference articles: a copy of community content taken when an editor accepted it. Later edits of the original do
-- not reach it.
CREATE TABLE knowledge.articles (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id     uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    content_id    bigint NOT NULL REFERENCES community.contents (id),
    version       integer NOT NULL CHECK (version > 0),
    language_code text NOT NULL REFERENCES language.languages (code),
    topic         text NOT NULL,
    title         text NOT NULL,
    body          text NOT NULL,
    author_id     bigint NOT NULL REFERENCES identity.users (id),
    published_by  bigint NOT NULL REFERENCES identity.users (id),
    -- The accepted proposal it came from: there is no other way in.
    proposal_id   bigint NOT NULL REFERENCES knowledge.proposals (id),
    status        text NOT NULL DEFAULT 'published' CHECK (status IN ('published', 'withdrawn')),
    withdrawn_by  bigint REFERENCES identity.users (id),
    withdrawn_at  timestamptz,
    withdrawn_reason text NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (content_id, version),
    CHECK (published_by <> author_id),
    CHECK ((status = 'withdrawn') = (withdrawn_by IS NOT NULL AND withdrawn_at IS NOT NULL))
);

CREATE OR REPLACE FUNCTION knowledge.check_article() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM knowledge.proposals
            WHERE id = NEW.proposal_id AND status = 'accepted' AND content_id = NEW.content_id) THEN
        RAISE EXCEPTION 'reference knowledge needs an accepted proposal' USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END
$$;
CREATE TRIGGER articles_checked BEFORE INSERT ON knowledge.articles
    FOR EACH ROW EXECUTE FUNCTION knowledge.check_article();

CREATE TABLE reputation.events (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    kind        text NOT NULL
        CHECK (kind IN ('upvoted', 'downvoted', 'accepted', 'verified', 'proposal_accepted')),
    points      smallint NOT NULL,
    -- Who caused it, and about what; one person counts once for one thing.
    actor_id    bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    content_id  bigint REFERENCES community.contents (id),
    proposal_id bigint REFERENCES knowledge.proposals (id) ON DELETE CASCADE,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (user_id, kind, actor_id, content_id, proposal_id)
);
CREATE INDEX events_user ON reputation.events (user_id);

-- Badges are achievements (progress.achievements), the same list learning awards are in.
INSERT INTO progress.achievements (code, points) VALUES
    ('first_question', 0), ('first_answer', 0), ('accepted_answer', 0), ('verified_contributor', 0)
ON CONFLICT (code) DO NOTHING;
INSERT INTO progress.achievement_texts (achievement_id, language_code, name, description)
SELECT a.id, t.language_code, t.name, t.description
FROM (VALUES
    ('first_question', 'en', 'First question', 'Asked the community a question.'),
    ('first_question', 'ms', 'Soalan pertama', 'Bertanya kepada komuniti.'),
    ('first_answer', 'en', 'First answer', 'Answered someone.'),
    ('first_answer', 'ms', 'Jawapan pertama', 'Menjawab soalan orang lain.'),
    ('accepted_answer', 'en', 'Helpful answer', 'An answer was accepted.'),
    ('accepted_answer', 'ms', 'Jawapan membantu', 'Jawapan diterima.'),
    ('verified_contributor', 'en', 'Verified contributor', 'Wrote something an expert vouched for.'),
    ('verified_contributor', 'ms', 'Penyumbang disahkan', 'Menulis sesuatu yang disahkan pakar.')
) AS t (code, language_code, name, description)
JOIN progress.achievements a ON a.code = t.code
ON CONFLICT DO NOTHING;
