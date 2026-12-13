-- Course content. Texts that learners read are kept per language, lessons are shared between courses, and courses
-- between paths. Nothing here knows who studied what: that is in schema progress.
CREATE TABLE learning.lessons (
    id                   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id            uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    slug                 text NOT NULL UNIQUE,
    target_language_code text NOT NULL REFERENCES language.languages (code),
    level_code           text REFERENCES language.proficiency_levels (code),
    minutes              smallint CHECK (minutes > 0),
    status               text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE learning.lesson_texts (
    lesson_id     bigint NOT NULL REFERENCES learning.lessons (id) ON DELETE CASCADE,
    language_code text NOT NULL REFERENCES language.languages (code),
    title         text NOT NULL,
    summary       text NOT NULL DEFAULT '',
    PRIMARY KEY (lesson_id, language_code)
);

CREATE TABLE learning.objectives (
    id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    lesson_id bigint NOT NULL REFERENCES learning.lessons (id) ON DELETE CASCADE,
    position  smallint NOT NULL CHECK (position >= 0),
    UNIQUE (lesson_id, position)
);

CREATE TABLE learning.objective_texts (
    objective_id  bigint NOT NULL REFERENCES learning.objectives (id) ON DELETE CASCADE,
    language_code text NOT NULL REFERENCES language.languages (code),
    text          text NOT NULL,
    PRIMARY KEY (objective_id, language_code)
);

CREATE TABLE learning.courses (
    id                   bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id            uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    slug                 text NOT NULL UNIQUE,
    target_language_code text NOT NULL REFERENCES language.languages (code),
    level_code           text REFERENCES language.proficiency_levels (code),
    image_id             bigint REFERENCES media.assets (id) ON DELETE SET NULL,
    status               text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived')),
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now(),
    -- The teacher who made it; empty for courses of the site itself.
    owner_id             bigint REFERENCES identity.users (id) ON DELETE SET NULL
);

CREATE TABLE learning.course_texts (
    course_id     bigint NOT NULL REFERENCES learning.courses (id) ON DELETE CASCADE,
    language_code text NOT NULL REFERENCES language.languages (code),
    title         text NOT NULL,
    description   text NOT NULL DEFAULT '',
    PRIMARY KEY (course_id, language_code)
);

CREATE TABLE learning.course_lessons (
    course_id bigint NOT NULL REFERENCES learning.courses (id) ON DELETE CASCADE,
    lesson_id bigint NOT NULL REFERENCES learning.lessons (id),
    position  smallint NOT NULL CHECK (position >= 0),
    PRIMARY KEY (course_id, lesson_id),
    UNIQUE (course_id, position)
);
CREATE INDEX course_lessons_lesson ON learning.course_lessons (lesson_id);

CREATE TABLE learning.paths (
    id     bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    slug   text NOT NULL UNIQUE,
    status text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'archived'))
);

CREATE TABLE learning.path_texts (
    path_id       bigint NOT NULL REFERENCES learning.paths (id) ON DELETE CASCADE,
    language_code text NOT NULL REFERENCES language.languages (code),
    title         text NOT NULL,
    description   text NOT NULL DEFAULT '',
    PRIMARY KEY (path_id, language_code)
);

CREATE TABLE learning.path_courses (
    path_id   bigint NOT NULL REFERENCES learning.paths (id) ON DELETE CASCADE,
    course_id bigint NOT NULL REFERENCES learning.courses (id),
    position  smallint NOT NULL CHECK (position >= 0),
    PRIMARY KEY (path_id, course_id),
    UNIQUE (path_id, position)
);

-- Flashcard decks and word lists, made by a learner or by a teacher for a class.
CREATE TABLE learning.decks (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    public_id   uuid NOT NULL DEFAULT gen_random_uuid() UNIQUE,
    owner_id    bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    title       text NOT NULL,
    description text NOT NULL DEFAULT '',
    is_shared   boolean NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX decks_owner ON learning.decks (owner_id);

CREATE TABLE learning.deck_entries (
    deck_id  bigint NOT NULL REFERENCES learning.decks (id) ON DELETE CASCADE,
    entry_id bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    position integer NOT NULL CHECK (position >= 0),
    PRIMARY KEY (deck_id, entry_id)
);
