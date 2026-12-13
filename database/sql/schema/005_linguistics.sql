CREATE TABLE morphology.roots (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    language_code text NOT NULL DEFAULT 'ar' REFERENCES reference.languages (code),
    letters       text NOT NULL CHECK (letters <> ''),
    meaning       text NOT NULL DEFAULT '',
    UNIQUE (language_code, letters)
);

-- A wazan, such as فَاعِل.
CREATE TABLE morphology.patterns (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    pattern     text NOT NULL,
    kind        text NOT NULL CHECK (kind IN ('noun', 'verb')),
    verb_form   smallint CHECK (verb_form BETWEEN 1 AND 15),
    description text NOT NULL DEFAULT '',
    UNIQUE (pattern, kind)
);

CREATE TABLE morphology.entry_morphology (
    entry_id   bigint PRIMARY KEY REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    root_id    bigint REFERENCES morphology.roots (id),
    pattern_id bigint REFERENCES morphology.patterns (id),
    verb_form  smallint CHECK (verb_form BETWEEN 1 AND 15)
);
CREATE INDEX entry_morphology_root ON morphology.entry_morphology (root_id);
CREATE INDEX entry_morphology_pattern ON morphology.entry_morphology (pattern_id);

CREATE TABLE morphology.conjugations (
    id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entry_id bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    tense    text NOT NULL CHECK (tense IN ('past', 'present', 'imperative')),
    voice    text NOT NULL DEFAULT 'active' CHECK (voice IN ('active', 'passive')),
    mood     text NOT NULL DEFAULT 'none' CHECK (mood IN ('none', 'indicative', 'subjunctive', 'jussive')),
    person   smallint NOT NULL CHECK (person BETWEEN 1 AND 3),
    gender   text NOT NULL CHECK (gender IN ('m', 'f', 'c')),
    number   text NOT NULL CHECK (number IN ('singular', 'dual', 'plural')),
    text     text NOT NULL CHECK (text <> ''),
    UNIQUE (entry_id, tense, voice, mood, person, gender, number)
);

-- Grammar topics form a tree: nahwu, sarf, balaghah and whatever comes later.
CREATE TABLE grammar.topics (
    id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    parent_id bigint REFERENCES grammar.topics (id) ON DELETE CASCADE,
    discipline text NOT NULL CHECK (discipline IN ('nahwu', 'sarf', 'balaghah', 'other')),
    code      text NOT NULL UNIQUE,
    title_ar  text NOT NULL,
    title_ms  text NOT NULL DEFAULT '',
    title_en  text NOT NULL DEFAULT '',
    CHECK (parent_id <> id)
);
CREATE INDEX topics_parent ON grammar.topics (parent_id);

CREATE TABLE grammar.rules (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    topic_id      bigint NOT NULL REFERENCES grammar.topics (id) ON DELETE CASCADE,
    language_code text NOT NULL REFERENCES reference.languages (code),
    position      smallint NOT NULL DEFAULT 0,
    title         text NOT NULL,
    body          text NOT NULL
);
CREATE INDEX rules_topic ON grammar.rules (topic_id, language_code, position);

CREATE TABLE grammar.entry_rules (
    entry_id bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    rule_id  bigint NOT NULL REFERENCES grammar.rules (id) ON DELETE CASCADE,
    PRIMARY KEY (entry_id, rule_id)
);
CREATE INDEX entry_rules_rule ON grammar.entry_rules (rule_id);

-- I'rab: a sentence and what each of its words is doing.
CREATE TABLE grammar.analyses (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    language_code text NOT NULL DEFAULT 'ar' REFERENCES reference.languages (code),
    sentence      text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE grammar.analysis_tokens (
    id          bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    analysis_id bigint NOT NULL REFERENCES grammar.analyses (id) ON DELETE CASCADE,
    position    smallint NOT NULL CHECK (position >= 0),
    token       text NOT NULL,
    irab        text NOT NULL,
    explanation text NOT NULL DEFAULT '',
    entry_id    bigint REFERENCES lexicon.entries (id) ON DELETE SET NULL,
    rule_id     bigint REFERENCES grammar.rules (id) ON DELETE SET NULL,
    UNIQUE (analysis_id, position)
);

CREATE TABLE corpus.examples (
    id       bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- An example may belong to a word, or stand on its own for a lesson or rule.
    entry_id bigint REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    sense_id bigint REFERENCES lexicon.senses (id) ON DELETE SET NULL,
    position smallint NOT NULL DEFAULT 0 CHECK (position >= 0),
    audio_id bigint REFERENCES media.assets (id) ON DELETE SET NULL,
    UNIQUE (entry_id, position)
);

CREATE TABLE corpus.example_texts (
    example_id    bigint NOT NULL REFERENCES corpus.examples (id) ON DELETE CASCADE,
    language_code text NOT NULL REFERENCES reference.languages (code),
    text          text NOT NULL CHECK (text <> ''),
    PRIMARY KEY (example_id, language_code)
);

CREATE TABLE semantics.relations (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    from_entry_id bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    to_entry_id   bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    type_code     text NOT NULL REFERENCES reference.relation_types (code),
    note          text NOT NULL DEFAULT '',
    created_at    timestamptz NOT NULL DEFAULT now(),
    UNIQUE (from_entry_id, to_entry_id, type_code),
    CHECK (from_entry_id <> to_entry_id)
);
CREATE INDEX relations_to ON semantics.relations (to_entry_id);

CREATE TABLE semantics.domains (
    id        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    parent_id bigint REFERENCES semantics.domains (id) ON DELETE CASCADE,
    code      text NOT NULL UNIQUE,
    name_ms   text NOT NULL,
    name_en   text NOT NULL,
    name_ar   text NOT NULL DEFAULT '',
    CHECK (parent_id <> id)
);

CREATE TABLE semantics.entry_domains (
    entry_id  bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    domain_id bigint NOT NULL REFERENCES semantics.domains (id) ON DELETE CASCADE,
    PRIMARY KEY (entry_id, domain_id)
);
CREATE INDEX entry_domains_domain ON semantics.entry_domains (domain_id);
