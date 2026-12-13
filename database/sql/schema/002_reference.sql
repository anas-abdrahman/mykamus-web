-- Reference data. Languages, scripts, dialects and transliteration systems are rows, so adding one needs no change to
-- the tables that use them.
CREATE TABLE reference.languages (
    code        text PRIMARY KEY CHECK (code ~ '^[a-z]{2,3}(-[A-Za-z0-9]+)*$'),
    name        text NOT NULL,
    native_name text NOT NULL,
    direction   text NOT NULL DEFAULT 'ltr' CHECK (direction IN ('ltr', 'rtl')),
    -- A dialect points at the language it belongs to.
    parent_code text REFERENCES reference.languages (code),
    is_active   boolean NOT NULL DEFAULT true
);

CREATE TABLE reference.scripts (
    code      text PRIMARY KEY CHECK (code ~ '^[A-Z][a-z]{3}$'),
    name      text NOT NULL,
    direction text NOT NULL DEFAULT 'ltr' CHECK (direction IN ('ltr', 'rtl'))
);

CREATE TABLE reference.language_scripts (
    language_code text NOT NULL REFERENCES reference.languages (code) ON DELETE CASCADE,
    script_code   text NOT NULL REFERENCES reference.scripts (code),
    is_default    boolean NOT NULL DEFAULT false,
    PRIMARY KEY (language_code, script_code)
);
CREATE UNIQUE INDEX language_scripts_one_default ON reference.language_scripts (language_code) WHERE is_default;

CREATE TABLE reference.transliteration_systems (
    code        text PRIMARY KEY,
    name        text NOT NULL,
    from_script text NOT NULL REFERENCES reference.scripts (code),
    to_script   text NOT NULL REFERENCES reference.scripts (code),
    description text NOT NULL DEFAULT ''
);

CREATE TABLE reference.parts_of_speech (
    code    text PRIMARY KEY,
    name_en text NOT NULL,
    name_ms text NOT NULL,
    name_ar text NOT NULL
);

CREATE TABLE reference.relation_types (
    code         text PRIMARY KEY,
    name         text NOT NULL,
    is_symmetric boolean NOT NULL
);

CREATE TABLE reference.proficiency_levels (
    code      text PRIMARY KEY,
    framework text NOT NULL,
    name      text NOT NULL,
    rank      smallint NOT NULL,
    UNIQUE (framework, rank)
);

INSERT INTO reference.languages (code, name, native_name, direction) VALUES
    ('ar', 'Arabic', 'العربية', 'rtl'), ('ms', 'Malay', 'Bahasa Melayu', 'ltr'), ('en', 'English', 'English', 'ltr')
ON CONFLICT DO NOTHING;
INSERT INTO reference.scripts (code, name, direction) VALUES ('Arab', 'Arabic', 'rtl'), ('Latn', 'Latin', 'ltr')
ON CONFLICT DO NOTHING;
INSERT INTO reference.language_scripts (language_code, script_code, is_default) VALUES
    ('ar', 'Arab', true), ('ms', 'Latn', true), ('ms', 'Arab', false), ('en', 'Latn', true)
ON CONFLICT DO NOTHING;
INSERT INTO reference.transliteration_systems (code, name, from_script, to_script) VALUES
    ('din-31635', 'DIN 31635', 'Arab', 'Latn'), ('ala-lc', 'ALA-LC', 'Arab', 'Latn')
ON CONFLICT DO NOTHING;
INSERT INTO reference.parts_of_speech (code, name_en, name_ms, name_ar) VALUES
    ('noun', 'Noun', 'Kata nama', 'اِسْم'), ('verb', 'Verb', 'Kata kerja', 'فِعْل'), ('particle', 'Particle', 'Huruf', 'حَرْف'),
    ('adjective', 'Adjective', 'Kata sifat', 'صِفَة'), ('phrase', 'Phrase', 'Ungkapan', 'عِبَارَة')
ON CONFLICT DO NOTHING;
INSERT INTO reference.relation_types (code, name, is_symmetric) VALUES
    ('synonym', 'Synonym', true), ('antonym', 'Antonym', true), ('related', 'Related', true),
    ('derived_from', 'Derived from', false), ('broader', 'Broader than', false), ('collocation', 'Used with', false)
ON CONFLICT DO NOTHING;
INSERT INTO reference.proficiency_levels (code, framework, name, rank) VALUES
    ('A1', 'cefr', 'Beginner', 1), ('A2', 'cefr', 'Elementary', 2), ('B1', 'cefr', 'Intermediate', 3),
    ('B2', 'cefr', 'Upper intermediate', 4), ('C1', 'cefr', 'Advanced', 5), ('C2', 'cefr', 'Proficient', 6)
ON CONFLICT DO NOTHING;
