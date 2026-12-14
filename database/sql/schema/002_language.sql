-- Reference data the dictionary points at.

CREATE TABLE language.languages (
    code        text PRIMARY KEY CHECK (code ~ '^[a-z]{2,3}(-[A-Za-z0-9]+)*$'),
    name        text NOT NULL,
    native_name text NOT NULL,
    direction   text NOT NULL DEFAULT 'ltr' CHECK (direction IN ('ltr', 'rtl')),
    parent_code text REFERENCES language.languages (code),
    is_active   boolean NOT NULL DEFAULT true
);

CREATE TABLE language.scripts (
    code      text PRIMARY KEY CHECK (code ~ '^[A-Z][a-z]{3}$'),
    name      text NOT NULL,
    direction text NOT NULL DEFAULT 'ltr' CHECK (direction IN ('ltr', 'rtl'))
);

CREATE TABLE language.parts_of_speech (
    code    text PRIMARY KEY,
    name_en text NOT NULL,
    name_ms text NOT NULL,
    name_ar text NOT NULL
);

CREATE TABLE language.relation_types (
    code         text PRIMARY KEY,
    name         text NOT NULL,
    is_symmetric boolean NOT NULL
);

INSERT INTO language.languages (code, name, native_name, direction) VALUES
    ('ar', 'Arabic', 'العربية', 'rtl'),
    ('ms', 'Malay', 'Bahasa Melayu', 'ltr'),
    ('en', 'English', 'English', 'ltr');

INSERT INTO language.scripts (code, name, direction) VALUES
    ('Arab', 'Arabic', 'rtl'),
    ('Latn', 'Latin', 'ltr');

INSERT INTO language.parts_of_speech (code, name_en, name_ms, name_ar) VALUES
    ('noun', 'Noun', 'Kata nama', 'اِسْم'),
    ('verb', 'Verb', 'Kata kerja', 'فِعْل'),
    ('particle', 'Particle', 'Huruf', 'حَرْف'),
    ('adjective', 'Adjective', 'Kata sifat', 'صِفَة'),
    ('phrase', 'Phrase', 'Ungkapan', 'عِبَارَة');

INSERT INTO language.relation_types (code, name, is_symmetric) VALUES
    ('synonym', 'Synonym', true),
    ('antonym', 'Antonym', true),
    ('related', 'Related', true),
    ('derived_from', 'Derived from', false),
    ('broader', 'Broader than', false),
    ('collocation', 'Used with', false),
    ('feminine_of', 'Feminine of', false),
    ('plural_of', 'Plural of', false);
