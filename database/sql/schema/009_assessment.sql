-- Questions stand on their own and are placed in quizzes and listening exercises, so each can be reused.
CREATE TABLE assessment.questions (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id     uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    type          text NOT NULL CHECK (type IN ('multiple_choice', 'multiple_select', 'true_false', 'fill_blank',
                                                'matching', 'ordering', 'translation', 'short_answer')),
    language_code text NOT NULL REFERENCES reference.languages (code),
    level_code    text REFERENCES reference.proficiency_levels (code),
    prompt        text NOT NULL,
    explanation   text NOT NULL DEFAULT '',
    media_id      bigint REFERENCES media.assets (id) ON DELETE SET NULL,
    entry_id      bigint REFERENCES lexicon.entries (id) ON DELETE SET NULL,
    rule_id       bigint REFERENCES grammar.rules (id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX questions_level ON assessment.questions (language_code, level_code, type);

-- Choices of a choice question, pairs of a matching one, or pieces of an ordering one.
CREATE TABLE assessment.question_options (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    question_id bigint NOT NULL REFERENCES assessment.questions (id) ON DELETE CASCADE,
    -- The order shown; for an ordering question, the right order.
    position    smallint NOT NULL CHECK (position >= 0),
    text        text NOT NULL,
    match_text  text,
    is_correct  boolean NOT NULL DEFAULT false,
    UNIQUE (question_id, position)
);

-- Answers that count as right when typed: for blanks, translations and short answers.
CREATE TABLE assessment.accepted_answers (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    question_id bigint NOT NULL REFERENCES assessment.questions (id) ON DELETE CASCADE,
    blank       smallint NOT NULL DEFAULT 0 CHECK (blank >= 0),
    text        text NOT NULL CHECK (text <> ''),
    UNIQUE (question_id, blank, text)
);

CREATE TABLE assessment.quizzes (
    id                 bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id          uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    level_code         text REFERENCES reference.proficiency_levels (code),
    pass_percent       smallint NOT NULL DEFAULT 60 CHECK (pass_percent BETWEEN 0 AND 100),
    time_limit_seconds integer CHECK (time_limit_seconds > 0),
    status             text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    created_at         timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE assessment.quiz_texts (
    quiz_id       bigint NOT NULL REFERENCES assessment.quizzes (id) ON DELETE CASCADE,
    language_code text NOT NULL REFERENCES reference.languages (code),
    title         text NOT NULL,
    instructions  text NOT NULL DEFAULT '',
    PRIMARY KEY (quiz_id, language_code)
);

CREATE TABLE assessment.quiz_questions (
    quiz_id     bigint NOT NULL REFERENCES assessment.quizzes (id) ON DELETE CASCADE,
    question_id bigint NOT NULL REFERENCES assessment.questions (id),
    position    smallint NOT NULL CHECK (position >= 0),
    points      numeric(6, 2) NOT NULL DEFAULT 1 CHECK (points > 0),
    PRIMARY KEY (quiz_id, question_id),
    UNIQUE (quiz_id, position)
);
CREATE INDEX quiz_questions_question ON assessment.quiz_questions (question_id);

-- Every try is kept, so scores can be compared over time.
CREATE TABLE assessment.attempts (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id    uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    quiz_id      bigint NOT NULL REFERENCES assessment.quizzes (id),
    user_id      bigint NOT NULL REFERENCES auth.users (id) ON DELETE CASCADE,
    -- submitted: waiting for a person (or AI) to mark typed answers; graded: the score is final.
    status       text NOT NULL DEFAULT 'in_progress' CHECK (status IN ('in_progress', 'submitted', 'graded')),
    score        numeric(8, 2) CHECK (score >= 0),
    max_score    numeric(8, 2) CHECK (max_score >= 0),
    started_at   timestamptz NOT NULL DEFAULT now(),
    submitted_at timestamptz,
    UNIQUE (id, quiz_id),
    CHECK (score IS NULL OR score <= max_score)
);
CREATE INDEX attempts_user ON assessment.attempts (user_id, quiz_id, started_at);

CREATE TABLE assessment.answers (
    id             bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    attempt_id     bigint NOT NULL,
    quiz_id        bigint NOT NULL,
    question_id    bigint NOT NULL,
    -- The shape depends on the question type (chosen ids, typed text, pairs), hence JSONB.
    response       jsonb NOT NULL,
    points         numeric(6, 2) CHECK (points >= 0),
    marked_by      text CHECK (marked_by IN ('auto', 'teacher', 'ai')),
    feedback       text NOT NULL DEFAULT '',
    UNIQUE (attempt_id, question_id),
    FOREIGN KEY (attempt_id, quiz_id) REFERENCES assessment.attempts (id, quiz_id) ON DELETE CASCADE,
    -- A question can only be answered in an attempt of a quiz that asks it.
    FOREIGN KEY (quiz_id, question_id) REFERENCES assessment.quiz_questions (quiz_id, question_id),
    CHECK ((points IS NULL) = (marked_by IS NULL))
);

CREATE VIEW assessment.results AS
    SELECT a.user_id, a.quiz_id,
           count(*) AS attempts,
           max(round(100 * a.score / nullif(a.max_score, 0), 2)) AS best_percent,
           bool_or(100 * a.score >= q.pass_percent * a.max_score AND a.max_score > 0) AS passed,
           max(a.submitted_at) AS last_submitted_at
    FROM assessment.attempts a
    JOIN assessment.quizzes q ON q.id = a.quiz_id
    WHERE a.status = 'graded'
    GROUP BY a.user_id, a.quiz_id;

-- What a lesson shows, block by block. Kept here because a block may be a quiz.
CREATE TABLE learning.lesson_blocks (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    lesson_id     bigint NOT NULL REFERENCES learning.lessons (id) ON DELETE CASCADE,
    position      smallint NOT NULL CHECK (position >= 0),
    kind          text NOT NULL CHECK (kind IN ('text', 'audio', 'image', 'video', 'word', 'example', 'grammar', 'quiz')),
    -- Empty for blocks that read the same in every language.
    language_code text REFERENCES reference.languages (code),
    body          text NOT NULL DEFAULT '',
    media_id      bigint REFERENCES media.assets (id),
    entry_id      bigint REFERENCES lexicon.entries (id),
    example_id    bigint REFERENCES corpus.examples (id),
    rule_id       bigint REFERENCES grammar.rules (id),
    quiz_id       bigint REFERENCES assessment.quizzes (id),
    UNIQUE (lesson_id, position),
    CHECK (CASE kind
        WHEN 'text' THEN body <> ''
        WHEN 'word' THEN entry_id IS NOT NULL
        WHEN 'example' THEN example_id IS NOT NULL
        WHEN 'grammar' THEN rule_id IS NOT NULL
        WHEN 'quiz' THEN quiz_id IS NOT NULL
        ELSE media_id IS NOT NULL
    END)
);
