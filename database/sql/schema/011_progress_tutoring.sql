-- What each learner has done, apart from the content itself.
CREATE TABLE progress.enrollments (
    user_id      bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    course_id    bigint NOT NULL REFERENCES learning.courses (id) ON DELETE CASCADE,
    enrolled_at  timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    PRIMARY KEY (user_id, course_id)
);

CREATE TABLE progress.lesson_progress (
    user_id      bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    lesson_id    bigint NOT NULL REFERENCES learning.lessons (id) ON DELETE CASCADE,
    percent      smallint NOT NULL DEFAULT 0 CHECK (percent BETWEEN 0 AND 100),
    started_at   timestamptz NOT NULL DEFAULT now(),
    completed_at timestamptz,
    updated_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, lesson_id)
);

-- Spaced repetition of one word for one learner.
CREATE TABLE progress.review_states (
    user_id       bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    entry_id      bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    ease          real NOT NULL DEFAULT 2.5 CHECK (ease >= 1.3),
    interval_days integer NOT NULL DEFAULT 0 CHECK (interval_days >= 0),
    repetitions   integer NOT NULL DEFAULT 0 CHECK (repetitions >= 0),
    due_on        date NOT NULL,
    updated_at    timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, entry_id)
);
CREATE INDEX review_states_due ON progress.review_states (user_id, due_on);

-- One row per learner per day studied; streaks are counted from these.
CREATE TABLE progress.study_days (
    user_id bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    day     date NOT NULL,
    seconds integer NOT NULL DEFAULT 0 CHECK (seconds >= 0),
    points  integer NOT NULL DEFAULT 0 CHECK (points >= 0),
    PRIMARY KEY (user_id, day)
);

-- The history of performance: what was done and how well.
CREATE TABLE progress.activities (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id     bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    kind        text NOT NULL CHECK (kind IN ('lesson', 'quiz', 'speaking', 'listening', 'writing', 'review', 'tutor')),
    subject_id  bigint NOT NULL,
    percent     numeric(5, 2) CHECK (percent BETWEEN 0 AND 100),
    points      integer NOT NULL DEFAULT 0 CHECK (points >= 0),
    seconds     integer NOT NULL DEFAULT 0 CHECK (seconds >= 0),
    occurred_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX activities_user ON progress.activities (user_id, occurred_at);

CREATE TABLE progress.achievements (
    id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code   text NOT NULL UNIQUE,
    points integer NOT NULL DEFAULT 0 CHECK (points >= 0)
);

CREATE TABLE progress.achievement_texts (
    achievement_id bigint NOT NULL REFERENCES progress.achievements (id) ON DELETE CASCADE,
    language_code  text NOT NULL REFERENCES language.languages (code),
    name           text NOT NULL,
    description    text NOT NULL DEFAULT '',
    PRIMARY KEY (achievement_id, language_code)
);

CREATE TABLE progress.user_achievements (
    user_id        bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    achievement_id bigint NOT NULL REFERENCES progress.achievements (id) ON DELETE CASCADE,
    earned_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, achievement_id)
);

CREATE TABLE progress.study_plans (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id       bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    path_id       bigint REFERENCES learning.paths (id) ON DELETE SET NULL,
    target_level  text REFERENCES language.proficiency_levels (code),
    daily_minutes smallint NOT NULL CHECK (daily_minutes BETWEEN 1 AND 600),
    ends_on       date,
    is_active     boolean NOT NULL DEFAULT true,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX study_plans_one_active ON progress.study_plans (user_id) WHERE is_active;

-- Conversations with an AI tutoring. Nothing said here is treated as checked knowledge.
CREATE TABLE tutoring.sessions (
    id                        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id                 uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    user_id                   bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    target_language_code      text NOT NULL REFERENCES language.languages (code),
    explanation_language_code text NOT NULL REFERENCES language.languages (code),
    level_code                text REFERENCES language.proficiency_levels (code),
    topic                     text NOT NULL DEFAULT '',
    started_at                timestamptz NOT NULL DEFAULT now(),
    ended_at                  timestamptz
);
CREATE INDEX tutoring_sessions_user ON tutoring.sessions (user_id, started_at);

CREATE TABLE tutoring.messages (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    session_id bigint NOT NULL REFERENCES tutoring.sessions (id) ON DELETE CASCADE,
    position   integer NOT NULL CHECK (position >= 0),
    role       text NOT NULL CHECK (role IN ('learner', 'tutor')),
    content    text NOT NULL,
    audio_id   bigint REFERENCES media.assets (id) ON DELETE SET NULL,
    model      text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (session_id, position)
);

-- Dictionary entries and grammar rules an explanation rests on.
CREATE TABLE tutoring.message_references (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    message_id bigint NOT NULL REFERENCES tutoring.messages (id) ON DELETE CASCADE,
    entry_id   bigint REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    rule_id    bigint REFERENCES grammar.rules (id) ON DELETE CASCADE,
    CHECK (num_nonnulls(entry_id, rule_id) = 1)
);
CREATE INDEX message_references_message ON tutoring.message_references (message_id);

-- What the learner thought of an answer.
CREATE TABLE tutoring.feedback (
    message_id bigint NOT NULL REFERENCES tutoring.messages (id) ON DELETE CASCADE,
    user_id    bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    helpful    boolean NOT NULL,
    comment    text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (message_id, user_id)
);

CREATE TABLE tutoring.evaluations (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    session_id  bigint NOT NULL REFERENCES tutoring.sessions (id) ON DELETE CASCADE,
    source      text NOT NULL CHECK (source IN ('teacher', 'ai')),
    score       numeric(5, 2) CHECK (score BETWEEN 0 AND 100),
    summary     text NOT NULL,
    model       text NOT NULL DEFAULT '',
    verified_by bigint REFERENCES identity.users (id) ON DELETE SET NULL,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX tutoring_evaluations_session ON tutoring.evaluations (session_id);
