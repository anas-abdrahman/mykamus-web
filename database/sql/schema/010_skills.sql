-- Speaking, listening and writing. A judgement of a learner's work says who made it; one made by AI or a program stays
-- unverified until a person confirms it (verified_by).

CREATE TABLE speaking.exercises (
    id                 bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    kind               text NOT NULL CHECK (kind IN ('pronunciation', 'repeat', 'read_aloud', 'respond')),
    language_code      text NOT NULL REFERENCES language.languages (code),
    level_code         text REFERENCES language.proficiency_levels (code),
    prompt             text NOT NULL,
    expected_text      text NOT NULL DEFAULT '',
    reference_audio_id bigint REFERENCES media.assets (id) ON DELETE SET NULL,
    entry_id           bigint REFERENCES lexicon.entries (id) ON DELETE SET NULL,
    created_at         timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE speaking.recordings (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    audio_id   bigint NOT NULL REFERENCES media.assets (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (id, user_id)
);

CREATE TABLE speaking.attempts (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    exercise_id  bigint NOT NULL REFERENCES speaking.exercises (id),
    user_id      bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    recording_id bigint NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    -- A learner can only hand in their own recording.
    FOREIGN KEY (recording_id, user_id) REFERENCES speaking.recordings (id, user_id) ON DELETE CASCADE
);
CREATE INDEX speaking_attempts_user ON speaking.attempts (user_id, exercise_id, created_at);

CREATE TABLE speaking.evaluations (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    attempt_id   bigint NOT NULL REFERENCES speaking.attempts (id) ON DELETE CASCADE,
    source       text NOT NULL CHECK (source IN ('teacher', 'ai', 'engine')),
    overall      numeric(5, 2) NOT NULL CHECK (overall BETWEEN 0 AND 100),
    accuracy     numeric(5, 2) CHECK (accuracy BETWEEN 0 AND 100),
    fluency      numeric(5, 2) CHECK (fluency BETWEEN 0 AND 100),
    completeness numeric(5, 2) CHECK (completeness BETWEEN 0 AND 100),
    feedback     text NOT NULL DEFAULT '',
    model        text NOT NULL DEFAULT '',
    verified_by  bigint REFERENCES identity.users (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX speaking_evaluations_attempt ON speaking.evaluations (attempt_id);

CREATE TABLE listening.tracks (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    audio_id      bigint NOT NULL REFERENCES media.assets (id),
    language_code text NOT NULL REFERENCES language.languages (code),
    level_code    text REFERENCES language.proficiency_levels (code),
    title         text NOT NULL,
    transcript    text NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE listening.exercises (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    track_id   bigint NOT NULL REFERENCES listening.tracks (id) ON DELETE CASCADE,
    title      text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

-- Comprehension questions are the same reusable questions that quizzes use.
CREATE TABLE listening.exercise_questions (
    exercise_id bigint NOT NULL REFERENCES listening.exercises (id) ON DELETE CASCADE,
    question_id bigint NOT NULL REFERENCES assessment.questions (id),
    position    smallint NOT NULL CHECK (position >= 0),
    PRIMARY KEY (exercise_id, question_id),
    UNIQUE (exercise_id, position)
);

CREATE TABLE listening.progress (
    user_id      bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    track_id     bigint NOT NULL REFERENCES listening.tracks (id) ON DELETE CASCADE,
    position_ms  integer NOT NULL DEFAULT 0 CHECK (position_ms >= 0),
    plays        integer NOT NULL DEFAULT 1 CHECK (plays >= 0),
    completed_at timestamptz,
    updated_at   timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, track_id)
);

CREATE TABLE writing.exercises (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    language_code text NOT NULL REFERENCES language.languages (code),
    level_code    text REFERENCES language.proficiency_levels (code),
    prompt        text NOT NULL,
    min_words     integer CHECK (min_words > 0),
    max_words     integer CHECK (max_words > 0),
    created_at    timestamptz NOT NULL DEFAULT now(),
    CHECK (min_words <= max_words)
);

-- Each rewrite is a new version; earlier ones are kept.
CREATE TABLE writing.submissions (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    exercise_id bigint NOT NULL REFERENCES writing.exercises (id),
    user_id     bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    version     integer NOT NULL CHECK (version > 0),
    body        text NOT NULL CHECK (body <> ''),
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (exercise_id, user_id, version)
);
CREATE INDEX submissions_user ON writing.submissions (user_id);

-- A correction of one stretch of a submission, by character positions.
CREATE TABLE writing.corrections (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    submission_id bigint NOT NULL REFERENCES writing.submissions (id) ON DELETE CASCADE,
    source        text NOT NULL CHECK (source IN ('teacher', 'ai', 'engine')),
    start_at      integer NOT NULL CHECK (start_at >= 0),
    end_at        integer NOT NULL,
    replacement   text NOT NULL,
    explanation   text NOT NULL DEFAULT '',
    rule_id       bigint REFERENCES grammar.rules (id) ON DELETE SET NULL,
    verified_by   bigint REFERENCES identity.users (id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    CHECK (end_at >= start_at)
);
CREATE INDEX corrections_submission ON writing.corrections (submission_id);

CREATE TABLE writing.evaluations (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    submission_id bigint NOT NULL REFERENCES writing.submissions (id) ON DELETE CASCADE,
    source        text NOT NULL CHECK (source IN ('teacher', 'ai', 'engine')),
    score         numeric(5, 2) NOT NULL CHECK (score BETWEEN 0 AND 100),
    feedback      text NOT NULL DEFAULT '',
    model         text NOT NULL DEFAULT '',
    verified_by   bigint REFERENCES identity.users (id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX writing_evaluations_submission ON writing.evaluations (submission_id);
