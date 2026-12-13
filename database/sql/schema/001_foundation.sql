-- MyKamus 2.0. One PostgreSQL schema for each domain. Tables of the web framework (sessions, cache, jobs) stay in public.
CREATE SCHEMA IF NOT EXISTS language;
CREATE SCHEMA IF NOT EXISTS lexicon;
CREATE SCHEMA IF NOT EXISTS translation;
CREATE SCHEMA IF NOT EXISTS morphology;
CREATE SCHEMA IF NOT EXISTS grammar;
CREATE SCHEMA IF NOT EXISTS semantics;
CREATE SCHEMA IF NOT EXISTS corpus;
CREATE SCHEMA IF NOT EXISTS sources;
CREATE SCHEMA IF NOT EXISTS knowledge;
CREATE SCHEMA IF NOT EXISTS learning;
CREATE SCHEMA IF NOT EXISTS assessment;
CREATE SCHEMA IF NOT EXISTS speaking;
CREATE SCHEMA IF NOT EXISTS listening;
CREATE SCHEMA IF NOT EXISTS writing;
CREATE SCHEMA IF NOT EXISTS tutoring;
CREATE SCHEMA IF NOT EXISTS progress;
CREATE SCHEMA IF NOT EXISTS community;
CREATE SCHEMA IF NOT EXISTS discussion;
CREATE SCHEMA IF NOT EXISTS publishing;
CREATE SCHEMA IF NOT EXISTS social;
CREATE SCHEMA IF NOT EXISTS reputation;
CREATE SCHEMA IF NOT EXISTS moderation;
CREATE SCHEMA IF NOT EXISTS identity;
CREATE SCHEMA IF NOT EXISTS access;
CREATE SCHEMA IF NOT EXISTS media;
CREATE SCHEMA IF NOT EXISTS search;
CREATE SCHEMA IF NOT EXISTS assistant;
CREATE SCHEMA IF NOT EXISTS notifications;
CREATE SCHEMA IF NOT EXISTS analytics;

-- Remembered by the database itself, so that every tool that empties it (migrate:fresh, the test databases) sees all
-- the schemas. The application's own SQL always names the schema.
DO $$
BEGIN
    EXECUTE format('ALTER DATABASE %I SET search_path = public, language, lexicon, translation, morphology, '
        'grammar, semantics, corpus, sources, knowledge, learning, assessment, speaking, listening, writing, '
        'tutoring, progress, community, discussion, publishing, social, reputation, moderation, identity, '
        'access, media, search, assistant, notifications, analytics',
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
