-- MyKamus. One PostgreSQL schema for each area the site uses; the web framework's own tables (sessions, cache, jobs)
-- stay in public. Every query names its schema.
--   language     languages, scripts, parts of speech and kinds of relation: reference data
--   identity     accounts
--   access       roles and what they allow
--   lexicon      the dictionary's entries, their written forms, and the words of each phrase
--   translation  the Malay and English meanings
--   semantics    relations between entries (synonym, antonym…)
--   morphology   the root of an entry
--   corpus       example sentences
--   knowledge    an entry's editions and the reports of mistakes
--   assistant    what the AI assistant suggested to an admin
--   community    profiles, sign-in identities, suggested corrections and their votes
--   learning     word lists
--   progress     a learner's practice
--   moderation   suspensions and the audit log
--   search       the text normalisation the generated search columns use
CREATE SCHEMA IF NOT EXISTS language;
CREATE SCHEMA IF NOT EXISTS identity;
CREATE SCHEMA IF NOT EXISTS access;
CREATE SCHEMA IF NOT EXISTS lexicon;
CREATE SCHEMA IF NOT EXISTS translation;
CREATE SCHEMA IF NOT EXISTS semantics;
CREATE SCHEMA IF NOT EXISTS morphology;
CREATE SCHEMA IF NOT EXISTS corpus;
CREATE SCHEMA IF NOT EXISTS knowledge;
CREATE SCHEMA IF NOT EXISTS assistant;
CREATE SCHEMA IF NOT EXISTS community;
CREATE SCHEMA IF NOT EXISTS learning;
CREATE SCHEMA IF NOT EXISTS progress;
CREATE SCHEMA IF NOT EXISTS moderation;
CREATE SCHEMA IF NOT EXISTS search;

-- Remembered by the database itself, so every tool that empties it (migrate:fresh, the test databases) sees all the
-- schemas.
DO $$
BEGIN
    EXECUTE format('ALTER DATABASE %I SET search_path = public, language, identity, access, lexicon, translation, '
        'semantics, morphology, corpus, knowledge, assistant, community, learning, progress, moderation, search',
        current_database());
END
$$;

CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;

-- Arabic without harakat and tatweel, with the letter forms people type interchangeably folded together.
-- dictionary.NormalizeArabic in Go does exactly the same.
CREATE FUNCTION search.normalize_arabic(value text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
    SELECT btrim(regexp_replace(
        translate(regexp_replace(value, '[ً-ٰٟـۖ-ۭ]', '', 'g'), 'أإآٱىئةؤ', 'ااااييهو'),
        '\s+', ' ', 'g'))
$$;

-- Latin text for comparing: lower case, no apostrophes, single spaces. Same as dictionary.NormalizeLatin in Go.
CREATE FUNCTION search.normalize_latin(value text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
    SELECT btrim(regexp_replace(translate(lower(value), '''`’‘´', ''), '\s+', ' ', 'g'))
$$;

-- Text of any language, normalised as its script is.
CREATE FUNCTION search."normalize"(value text, language_code text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
    SELECT CASE WHEN split_part(language_code, '-', 1) IN ('ar', 'fa', 'ur') THEN search.normalize_arabic(value)
                ELSE search.normalize_latin(value) END
$$;
