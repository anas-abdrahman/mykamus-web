-- MyKamus 2.0. One PostgreSQL schema for each domain. Tables of the web framework (sessions, cache, jobs) stay in public.
CREATE SCHEMA IF NOT EXISTS reference;
CREATE SCHEMA IF NOT EXISTS auth;
CREATE SCHEMA IF NOT EXISTS media;
CREATE SCHEMA IF NOT EXISTS lexicon;
CREATE SCHEMA IF NOT EXISTS translation;
CREATE SCHEMA IF NOT EXISTS morphology;
CREATE SCHEMA IF NOT EXISTS grammar;
CREATE SCHEMA IF NOT EXISTS corpus;
CREATE SCHEMA IF NOT EXISTS semantics;
CREATE SCHEMA IF NOT EXISTS knowledge;
CREATE SCHEMA IF NOT EXISTS search;
CREATE SCHEMA IF NOT EXISTS ai;
CREATE SCHEMA IF NOT EXISTS learning;
CREATE SCHEMA IF NOT EXISTS assessment;
CREATE SCHEMA IF NOT EXISTS speaking;
CREATE SCHEMA IF NOT EXISTS listening;
CREATE SCHEMA IF NOT EXISTS writing;
CREATE SCHEMA IF NOT EXISTS progress;
CREATE SCHEMA IF NOT EXISTS tutoring;

-- Remembered by the database itself, so that every tool that empties it (migrate:fresh, the test databases) sees all
-- the schemas. The application's own SQL always names the schema.
DO $$
BEGIN
    EXECUTE format('ALTER DATABASE %I SET search_path = public, reference, auth, media, lexicon, translation, morphology, '
        'grammar, corpus, semantics, knowledge, search, ai, learning, assessment, speaking, listening, writing, progress, tutoring',
        current_database());
END
$$;

CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;

-- Arabic without harakat and tatweel, with the letter forms people type interchangeably folded together.
-- dictionary.NormalizeArabic in Go does exactly the same.
CREATE OR REPLACE FUNCTION search.normalize_arabic(value text) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT AS $$
    SELECT btrim(regexp_replace(
        translate(regexp_replace(value, '[ً-ٰٟـۖ-ۭ]', '', 'g'), 'أإآٱىئةؤ', 'ااااييهو'),
        '\s+', ' ', 'g'))
$$;

-- Latin text for comparing: lower case, no apostrophes, single spaces. Same as dictionary.NormalizeLatin in Go.
CREATE OR REPLACE FUNCTION search.normalize_latin(value text) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT AS $$
    SELECT btrim(regexp_replace(translate(lower(value), '''`’‘´', ''), '\s+', ' ', 'g'))
$$;

-- Text folded by the rules of its language. Dialects of Arabic (ar-EG and so on) follow Arabic.
CREATE OR REPLACE FUNCTION search.normalize(value text, language_code text) RETURNS text
    LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT AS $$
    SELECT CASE WHEN split_part(language_code, '-', 1) IN ('ar', 'fa', 'ur') THEN search.normalize_arabic(value)
                ELSE search.normalize_latin(value) END
$$;
