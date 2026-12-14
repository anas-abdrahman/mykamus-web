-- What a learner knows of each word, kept in their browser and copied here only when they choose to sync while signed
-- in. The fields are those of the browser's record (resources/js/lib/study.ts): days are counted since 1970, and
-- answered_at is the time of the last answer in milliseconds, which decides which copy is newer.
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
