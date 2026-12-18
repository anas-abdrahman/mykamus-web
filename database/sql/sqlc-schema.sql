-- For sqlc only: the schema the migrations in database/migrations build, written by pg_dump. Nothing runs this file.
-- After adding a migration, run migrate on an empty database and write this again:
--   pg_dump --schema-only --no-owner --no-privileges --no-comments <database> > database/sql/sqlc-schema.sql

--
-- PostgreSQL database dump
--


SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET transaction_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

--
-- Name: access; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA access;


--
-- Name: assistant; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA assistant;


--
-- Name: community; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA community;


--
-- Name: corpus; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA corpus;


--
-- Name: identity; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA identity;


--
-- Name: knowledge; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA knowledge;


--
-- Name: language; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA language;


--
-- Name: learning; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA learning;


--
-- Name: lexicon; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA lexicon;


--
-- Name: moderation; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA moderation;


--
-- Name: morphology; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA morphology;


--
-- Name: progress; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA progress;


--
-- Name: search; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA search;


--
-- Name: semantics; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA semantics;


--
-- Name: translation; Type: SCHEMA; Schema: -; Owner: -
--

CREATE SCHEMA translation;


--
-- Name: pg_trgm; Type: EXTENSION; Schema: -; Owner: -
--

CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;


--
-- Name: unverify_example(); Type: FUNCTION; Schema: corpus; Owner: -
--

CREATE FUNCTION corpus.unverify_example() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    UPDATE corpus.examples SET review_status = 'unverified', verified_by = NULL, verified_at = NULL
    WHERE id IN (NEW.example_id, OLD.example_id) AND review_status <> 'unverified';
    RETURN NULL;
END
$$;


--
-- Name: unverify_on_change(); Type: FUNCTION; Schema: knowledge; Owner: -
--

CREATE FUNCTION knowledge.unverify_on_change() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    -- "normalized" is generated from the text, so it is not yet filled in here and says nothing of its own.
    review text[] := ARRAY['review_status', 'verified_by', 'verified_at', 'normalized'];
BEGIN
    IF to_jsonb(NEW) - review IS DISTINCT FROM to_jsonb(OLD) - review THEN
        NEW.review_status := 'unverified';
        NEW.verified_by := NULL;
        NEW.verified_at := NULL;
    END IF;
    RETURN NEW;
END
$$;


--
-- Name: keep_entry(); Type: FUNCTION; Schema: lexicon; Owner: -
--

CREATE FUNCTION lexicon.keep_entry() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NOT OLD.hidden OR EXISTS (SELECT 1 FROM knowledge.revisions WHERE entry_id = OLD.id) THEN
        RAISE EXCEPTION 'entry % is hidden, never erased', OLD.id USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN OLD;
END
$$;


--
-- Name: keep_audit_log(); Type: FUNCTION; Schema: moderation; Owner: -
--

CREATE FUNCTION moderation.keep_audit_log() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    RAISE EXCEPTION 'the audit log is append-only' USING ERRCODE = 'restrict_violation';
END
$$;


--
-- Name: normalize(text, text); Type: FUNCTION; Schema: search; Owner: -
--

CREATE FUNCTION search."normalize"(value text, language_code text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    AS $$
    SELECT CASE WHEN split_part(language_code, '-', 1) IN ('ar', 'fa', 'ur') THEN search.normalize_arabic(value)
                ELSE search.normalize_latin(value) END
$$;


--
-- Name: normalize_arabic(text); Type: FUNCTION; Schema: search; Owner: -
--

CREATE FUNCTION search.normalize_arabic(value text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    AS $$
    SELECT btrim(regexp_replace(
        translate(regexp_replace(value, '[ً-ٰٟـۖ-ۭ]', '', 'g'), 'أإآٱىئةؤ', 'ااااييهو'),
        '\s+', ' ', 'g'))
$$;


--
-- Name: normalize_latin(text); Type: FUNCTION; Schema: search; Owner: -
--

CREATE FUNCTION search.normalize_latin(value text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE
    AS $$
    SELECT btrim(regexp_replace(translate(lower(value), '''`’‘´', ''), '\s+', ' ', 'g'))
$$;


SET default_tablespace = '';

SET default_table_access_method = heap;

--
-- Name: permissions; Type: TABLE; Schema: access; Owner: -
--

CREATE TABLE access.permissions (
    code text NOT NULL,
    description text NOT NULL
);


--
-- Name: role_permissions; Type: TABLE; Schema: access; Owner: -
--

CREATE TABLE access.role_permissions (
    role_code text NOT NULL,
    permission_code text NOT NULL
);


--
-- Name: roles; Type: TABLE; Schema: access; Owner: -
--

CREATE TABLE access.roles (
    code text NOT NULL,
    name text NOT NULL
);


--
-- Name: user_roles; Type: TABLE; Schema: access; Owner: -
--

CREATE TABLE access.user_roles (
    user_id bigint NOT NULL,
    role_code text NOT NULL,
    granted_by bigint,
    granted_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: suggestions; Type: TABLE; Schema: assistant; Owner: -
--

CREATE TABLE assistant.suggestions (
    id bigint NOT NULL,
    entry_id bigint,
    arabic text NOT NULL,
    model text NOT NULL,
    content jsonb NOT NULL,
    input_tokens integer DEFAULT 0 NOT NULL,
    output_tokens integer DEFAULT 0 NOT NULL,
    requested_by bigint,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT suggestions_input_tokens_check CHECK ((input_tokens >= 0)),
    CONSTRAINT suggestions_output_tokens_check CHECK ((output_tokens >= 0))
);


--
-- Name: suggestions_id_seq; Type: SEQUENCE; Schema: assistant; Owner: -
--

CREATE SEQUENCE assistant.suggestions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: suggestions_id_seq; Type: SEQUENCE OWNED BY; Schema: assistant; Owner: -
--

ALTER SEQUENCE assistant.suggestions_id_seq OWNED BY assistant.suggestions.id;


--
-- Name: blocks; Type: TABLE; Schema: community; Owner: -
--

CREATE TABLE community.blocks (
    blocker_id bigint NOT NULL,
    blocked_id bigint NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT blocks_users_check CHECK ((blocker_id <> blocked_id))
);


--
-- Name: correction_reports; Type: TABLE; Schema: community; Owner: -
--

CREATE TABLE community.correction_reports (
    id bigint NOT NULL,
    correction_id bigint NOT NULL,
    reporter_id bigint NOT NULL,
    reason text NOT NULL,
    details text DEFAULT ''::text NOT NULL,
    status text DEFAULT 'open'::text NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT correction_reports_details_check CHECK ((char_length(details) <= 500)),
    CONSTRAINT correction_reports_reason_check CHECK ((reason = ANY (ARRAY['spam'::text, 'abuse'::text, 'wrong'::text, 'copyright'::text, 'other'::text]))),
    CONSTRAINT correction_reports_status_check CHECK ((status = ANY (ARRAY['open'::text, 'closed'::text])))
);


--
-- Name: correction_reports_id_seq; Type: SEQUENCE; Schema: community; Owner: -
--

CREATE SEQUENCE community.correction_reports_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: correction_reports_id_seq; Type: SEQUENCE OWNED BY; Schema: community; Owner: -
--

ALTER SEQUENCE community.correction_reports_id_seq OWNED BY community.correction_reports.id;


--
-- Name: correction_votes; Type: TABLE; Schema: community; Owner: -
--

CREATE TABLE community.correction_votes (
    correction_id bigint NOT NULL,
    user_id bigint NOT NULL,
    weight smallint NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT correction_votes_weight_check CHECK ((weight = ANY (ARRAY['-2'::integer, '-1'::integer, 1, 2])))
);


--
-- Name: corrections; Type: TABLE; Schema: community; Owner: -
--

CREATE TABLE community.corrections (
    id bigint NOT NULL,
    entry_id bigint NOT NULL,
    author_id bigint NOT NULL,
    content jsonb NOT NULL,
    previous jsonb NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    decided_by bigint,
    decided_at timestamp(6) without time zone,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    hidden boolean DEFAULT false NOT NULL,
    CONSTRAINT corrections_content_check CHECK ((jsonb_typeof(content) = 'object'::text)),
    CONSTRAINT corrections_note_check CHECK ((char_length(note) <= 500)),
    CONSTRAINT corrections_previous_check CHECK ((jsonb_typeof(previous) = 'object'::text)),
    CONSTRAINT corrections_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'approved'::text, 'rejected'::text, 'outdated'::text, 'undone'::text])))
);


--
-- Name: corrections_id_seq; Type: SEQUENCE; Schema: community; Owner: -
--

CREATE SEQUENCE community.corrections_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: corrections_id_seq; Type: SEQUENCE OWNED BY; Schema: community; Owner: -
--

ALTER SEQUENCE community.corrections_id_seq OWNED BY community.corrections.id;


--
-- Name: deck_reports; Type: TABLE; Schema: community; Owner: -
--

CREATE TABLE community.deck_reports (
    id bigint NOT NULL,
    deck_id bigint NOT NULL,
    reason text NOT NULL,
    status text DEFAULT 'open'::text NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT deck_reports_reason_check CHECK ((reason = ANY (ARRAY['spam'::text, 'abuse'::text, 'wrong'::text, 'copyright'::text, 'other'::text]))),
    CONSTRAINT deck_reports_status_check CHECK ((status = ANY (ARRAY['open'::text, 'closed'::text])))
);


--
-- Name: deck_reports_id_seq; Type: SEQUENCE; Schema: community; Owner: -
--

CREATE SEQUENCE community.deck_reports_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: deck_reports_id_seq; Type: SEQUENCE OWNED BY; Schema: community; Owner: -
--

ALTER SEQUENCE community.deck_reports_id_seq OWNED BY community.deck_reports.id;


--
-- Name: identities; Type: TABLE; Schema: community; Owner: -
--

CREATE TABLE community.identities (
    subject text NOT NULL,
    user_id bigint NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: locked_entries; Type: TABLE; Schema: community; Owner: -
--

CREATE TABLE community.locked_entries (
    entry_id bigint NOT NULL,
    locked_by bigint NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: profiles; Type: TABLE; Schema: community; Owner: -
--

CREATE TABLE community.profiles (
    user_id bigint NOT NULL,
    handle text NOT NULL,
    display_name text NOT NULL,
    bio text DEFAULT ''::text NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT profiles_handle_check CHECK ((handle ~ '^[a-z0-9_]{3,30}$'::text))
);


--
-- Name: terms_acceptances; Type: TABLE; Schema: community; Owner: -
--

CREATE TABLE community.terms_acceptances (
    user_id bigint NOT NULL,
    version integer NOT NULL,
    accepted_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: example_texts; Type: TABLE; Schema: corpus; Owner: -
--

CREATE TABLE corpus.example_texts (
    example_id bigint NOT NULL,
    language_code text NOT NULL,
    text text NOT NULL,
    CONSTRAINT example_texts_text_check CHECK ((text <> ''::text))
);


--
-- Name: examples; Type: TABLE; Schema: corpus; Owner: -
--

CREATE TABLE corpus.examples (
    id bigint NOT NULL,
    entry_id bigint,
    "position" smallint DEFAULT '0'::smallint NOT NULL,
    origin text DEFAULT 'person'::text NOT NULL,
    review_status text DEFAULT 'unverified'::text NOT NULL,
    verified_by bigint,
    verified_at timestamp(6) without time zone,
    CONSTRAINT examples_origin_check CHECK ((origin = ANY (ARRAY['person'::text, 'import'::text, 'ai'::text]))),
    CONSTRAINT examples_position_check CHECK (("position" >= 0)),
    CONSTRAINT examples_review_status_check CHECK ((review_status = ANY (ARRAY['unverified'::text, 'verified'::text, 'rejected'::text]))),
    CONSTRAINT examples_verified_at_check CHECK (((verified_by IS NULL) = (verified_at IS NULL))),
    CONSTRAINT examples_verified_by_check CHECK (((review_status = 'unverified'::text) = (verified_by IS NULL)))
);


--
-- Name: examples_id_seq; Type: SEQUENCE; Schema: corpus; Owner: -
--

CREATE SEQUENCE corpus.examples_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: examples_id_seq; Type: SEQUENCE OWNED BY; Schema: corpus; Owner: -
--

ALTER SEQUENCE corpus.examples_id_seq OWNED BY corpus.examples.id;


--
-- Name: users; Type: TABLE; Schema: identity; Owner: -
--

CREATE TABLE identity.users (
    id bigint NOT NULL,
    public_id uuid DEFAULT gen_random_uuid() NOT NULL,
    name text NOT NULL,
    email text NOT NULL,
    email_verified_at timestamp(6) without time zone,
    password text NOT NULL,
    role text NOT NULL,
    remember_token text,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    anonymised_at timestamp(6) without time zone
);


--
-- Name: users_id_seq; Type: SEQUENCE; Schema: identity; Owner: -
--

CREATE SEQUENCE identity.users_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: users_id_seq; Type: SEQUENCE OWNED BY; Schema: identity; Owner: -
--

ALTER SEQUENCE identity.users_id_seq OWNED BY identity.users.id;


--
-- Name: reports; Type: TABLE; Schema: knowledge; Owner: -
--

CREATE TABLE knowledge.reports (
    id bigint NOT NULL,
    entry_id bigint NOT NULL,
    message text NOT NULL,
    resolved_at timestamp(6) without time zone,
    resolved_by bigint,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT reports_message_check CHECK (((char_length(message) >= 1) AND (char_length(message) <= 500)))
);


--
-- Name: reports_id_seq; Type: SEQUENCE; Schema: knowledge; Owner: -
--

CREATE SEQUENCE knowledge.reports_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: reports_id_seq; Type: SEQUENCE OWNED BY; Schema: knowledge; Owner: -
--

ALTER SEQUENCE knowledge.reports_id_seq OWNED BY knowledge.reports.id;


--
-- Name: revisions; Type: TABLE; Schema: knowledge; Owner: -
--

CREATE TABLE knowledge.revisions (
    id bigint NOT NULL,
    entry_id bigint NOT NULL,
    content jsonb NOT NULL,
    note text,
    status text NOT NULL,
    version bigint,
    author_id bigint NOT NULL,
    reviewer_id bigint,
    publisher_id bigint,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT revisions_content_check CHECK ((jsonb_typeof(content) = 'object'::text)),
    CONSTRAINT revisions_status_check CHECK ((status = ANY (ARRAY['draft'::text, 'reviewed'::text, 'published'::text]))),
    CONSTRAINT revisions_version_check CHECK (((version IS NULL) OR (status = 'published'::text)))
);


--
-- Name: revisions_id_seq; Type: SEQUENCE; Schema: knowledge; Owner: -
--

CREATE SEQUENCE knowledge.revisions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: revisions_id_seq; Type: SEQUENCE OWNED BY; Schema: knowledge; Owner: -
--

ALTER SEQUENCE knowledge.revisions_id_seq OWNED BY knowledge.revisions.id;


--
-- Name: languages; Type: TABLE; Schema: language; Owner: -
--

CREATE TABLE language.languages (
    code text NOT NULL,
    name text NOT NULL,
    native_name text NOT NULL,
    direction text DEFAULT 'ltr'::text NOT NULL,
    parent_code text,
    is_active boolean DEFAULT true NOT NULL,
    CONSTRAINT languages_code_check CHECK ((code ~ '^[a-z]{2,3}(-[A-Za-z0-9]+)*$'::text)),
    CONSTRAINT languages_direction_check CHECK ((direction = ANY (ARRAY['ltr'::text, 'rtl'::text])))
);


--
-- Name: parts_of_speech; Type: TABLE; Schema: language; Owner: -
--

CREATE TABLE language.parts_of_speech (
    code text NOT NULL,
    name_en text NOT NULL,
    name_ms text NOT NULL,
    name_ar text NOT NULL
);


--
-- Name: relation_types; Type: TABLE; Schema: language; Owner: -
--

CREATE TABLE language.relation_types (
    code text NOT NULL,
    name text NOT NULL,
    is_symmetric boolean NOT NULL
);


--
-- Name: scripts; Type: TABLE; Schema: language; Owner: -
--

CREATE TABLE language.scripts (
    code text NOT NULL,
    name text NOT NULL,
    direction text DEFAULT 'ltr'::text NOT NULL,
    CONSTRAINT scripts_code_check CHECK ((code ~ '^[A-Z][a-z]{3}$'::text)),
    CONSTRAINT scripts_direction_check CHECK ((direction = ANY (ARRAY['ltr'::text, 'rtl'::text])))
);


--
-- Name: deck_entries; Type: TABLE; Schema: learning; Owner: -
--

CREATE TABLE learning.deck_entries (
    deck_id bigint NOT NULL,
    entry_id bigint NOT NULL,
    "position" integer NOT NULL,
    CONSTRAINT deck_entries_position_check CHECK (("position" >= 0))
);


--
-- Name: decks; Type: TABLE; Schema: learning; Owner: -
--

CREATE TABLE learning.decks (
    id bigint NOT NULL,
    public_id uuid DEFAULT gen_random_uuid() NOT NULL,
    owner_id bigint NOT NULL,
    title text NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    is_shared boolean DEFAULT false NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    hidden boolean DEFAULT false NOT NULL
);


--
-- Name: decks_id_seq; Type: SEQUENCE; Schema: learning; Owner: -
--

CREATE SEQUENCE learning.decks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: decks_id_seq; Type: SEQUENCE OWNED BY; Schema: learning; Owner: -
--

ALTER SEQUENCE learning.decks_id_seq OWNED BY learning.decks.id;


--
-- Name: entries; Type: TABLE; Schema: lexicon; Owner: -
--

CREATE TABLE lexicon.entries (
    id bigint NOT NULL,
    public_id uuid DEFAULT gen_random_uuid() NOT NULL,
    language_code text DEFAULT 'ar'::text NOT NULL,
    part_of_speech_code text,
    entry_kind text DEFAULT 'word'::text NOT NULL,
    entry_kind_origin text DEFAULT 'rule'::text NOT NULL,
    main_entry_id bigint,
    sense_position smallint,
    duplicate_of bigint,
    grouping_origin text DEFAULT 'rule'::text NOT NULL,
    hidden boolean DEFAULT false NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    updated_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    CONSTRAINT entries_entry_kind_check CHECK ((entry_kind = ANY (ARRAY['word'::text, 'phrase'::text]))),
    CONSTRAINT entries_entry_kind_origin_check CHECK ((entry_kind_origin = ANY (ARRAY['rule'::text, 'person'::text]))),
    CONSTRAINT entries_grouping_origin_check CHECK ((grouping_origin = ANY (ARRAY['rule'::text, 'person'::text]))),
    CONSTRAINT entries_sense_position_check CHECK ((sense_position >= 1))
);


--
-- Name: entries_id_seq; Type: SEQUENCE; Schema: lexicon; Owner: -
--

CREATE SEQUENCE lexicon.entries_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: entries_id_seq; Type: SEQUENCE OWNED BY; Schema: lexicon; Owner: -
--

ALTER SEQUENCE lexicon.entries_id_seq OWNED BY lexicon.entries.id;


--
-- Name: forms; Type: TABLE; Schema: lexicon; Owner: -
--

CREATE TABLE lexicon.forms (
    id bigint NOT NULL,
    entry_id bigint NOT NULL,
    language_code text NOT NULL,
    script_code text NOT NULL,
    kind text NOT NULL,
    "position" smallint DEFAULT '0'::smallint NOT NULL,
    text text NOT NULL,
    normalized text GENERATED ALWAYS AS (search."normalize"(text, language_code)) STORED,
    CONSTRAINT forms_kind_check CHECK ((kind = ANY (ARRAY['headword'::text, 'related'::text, 'plural'::text, 'variant'::text, 'spelling'::text]))),
    CONSTRAINT forms_position_check CHECK (("position" >= 0)),
    CONSTRAINT forms_text_check CHECK ((text <> ''::text))
);


--
-- Name: forms_id_seq; Type: SEQUENCE; Schema: lexicon; Owner: -
--

CREATE SEQUENCE lexicon.forms_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: forms_id_seq; Type: SEQUENCE OWNED BY; Schema: lexicon; Owner: -
--

ALTER SEQUENCE lexicon.forms_id_seq OWNED BY lexicon.forms.id;


--
-- Name: phrase_words; Type: TABLE; Schema: lexicon; Owner: -
--

CREATE TABLE lexicon.phrase_words (
    phrase_entry_id bigint NOT NULL,
    word_entry_id bigint NOT NULL,
    "position" smallint DEFAULT '0'::smallint NOT NULL,
    origin text DEFAULT 'rule'::text NOT NULL,
    review_status text DEFAULT 'unverified'::text NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    basis text DEFAULT 'spelling'::text NOT NULL,
    CONSTRAINT phrase_words_basis_check CHECK ((basis = ANY (ARRAY['meaning'::text, 'only'::text, 'spelling'::text]))),
    CONSTRAINT phrase_words_entries_check CHECK ((phrase_entry_id <> word_entry_id)),
    CONSTRAINT phrase_words_origin_check CHECK ((origin = ANY (ARRAY['rule'::text, 'person'::text]))),
    CONSTRAINT phrase_words_position_check CHECK (("position" >= 0)),
    CONSTRAINT phrase_words_review_status_check CHECK ((review_status = ANY (ARRAY['unverified'::text, 'verified'::text, 'rejected'::text])))
);


--
-- Name: audit_log; Type: TABLE; Schema: moderation; Owner: -
--

CREATE TABLE moderation.audit_log (
    id bigint NOT NULL,
    actor_id bigint NOT NULL,
    action text NOT NULL,
    subject_type text NOT NULL,
    subject_id bigint NOT NULL,
    details jsonb DEFAULT '{}'::jsonb NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: audit_log_id_seq; Type: SEQUENCE; Schema: moderation; Owner: -
--

CREATE SEQUENCE moderation.audit_log_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: audit_log_id_seq; Type: SEQUENCE OWNED BY; Schema: moderation; Owner: -
--

ALTER SEQUENCE moderation.audit_log_id_seq OWNED BY moderation.audit_log.id;


--
-- Name: suspensions; Type: TABLE; Schema: moderation; Owner: -
--

CREATE TABLE moderation.suspensions (
    id bigint NOT NULL,
    user_id bigint NOT NULL,
    reason text NOT NULL,
    until timestamp(6) without time zone NOT NULL,
    created_by bigint NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL
);


--
-- Name: suspensions_id_seq; Type: SEQUENCE; Schema: moderation; Owner: -
--

CREATE SEQUENCE moderation.suspensions_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: suspensions_id_seq; Type: SEQUENCE OWNED BY; Schema: moderation; Owner: -
--

ALTER SEQUENCE moderation.suspensions_id_seq OWNED BY moderation.suspensions.id;


--
-- Name: entry_morphology; Type: TABLE; Schema: morphology; Owner: -
--

CREATE TABLE morphology.entry_morphology (
    entry_id bigint NOT NULL,
    root_id bigint,
    verb_form smallint,
    origin text DEFAULT 'person'::text NOT NULL,
    review_status text DEFAULT 'unverified'::text NOT NULL,
    verified_by bigint,
    verified_at timestamp(6) without time zone,
    CONSTRAINT entry_morphology_origin_check CHECK ((origin = ANY (ARRAY['person'::text, 'import'::text, 'ai'::text]))),
    CONSTRAINT entry_morphology_review_status_check CHECK ((review_status = ANY (ARRAY['unverified'::text, 'verified'::text, 'rejected'::text]))),
    CONSTRAINT entry_morphology_verb_form_check CHECK (((verb_form >= 1) AND (verb_form <= 15))),
    CONSTRAINT entry_morphology_verified_at_check CHECK (((verified_by IS NULL) = (verified_at IS NULL))),
    CONSTRAINT entry_morphology_verified_by_check CHECK (((review_status = 'unverified'::text) = (verified_by IS NULL)))
);


--
-- Name: roots; Type: TABLE; Schema: morphology; Owner: -
--

CREATE TABLE morphology.roots (
    id bigint NOT NULL,
    language_code text DEFAULT 'ar'::text NOT NULL,
    letters text NOT NULL,
    meaning text DEFAULT ''::text NOT NULL,
    origin text DEFAULT 'person'::text NOT NULL,
    review_status text DEFAULT 'unverified'::text NOT NULL,
    verified_by bigint,
    verified_at timestamp(6) without time zone,
    CONSTRAINT roots_letters_check CHECK ((letters <> ''::text)),
    CONSTRAINT roots_origin_check CHECK ((origin = ANY (ARRAY['person'::text, 'import'::text, 'ai'::text]))),
    CONSTRAINT roots_review_status_check CHECK ((review_status = ANY (ARRAY['unverified'::text, 'verified'::text, 'rejected'::text]))),
    CONSTRAINT roots_verified_at_check CHECK (((verified_by IS NULL) = (verified_at IS NULL))),
    CONSTRAINT roots_verified_by_check CHECK (((review_status = 'unverified'::text) = (verified_by IS NULL)))
);


--
-- Name: roots_id_seq; Type: SEQUENCE; Schema: morphology; Owner: -
--

CREATE SEQUENCE morphology.roots_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: roots_id_seq; Type: SEQUENCE OWNED BY; Schema: morphology; Owner: -
--

ALTER SEQUENCE morphology.roots_id_seq OWNED BY morphology.roots.id;


--
-- Name: study_records; Type: TABLE; Schema: progress; Owner: -
--

CREATE TABLE progress.study_records (
    user_id bigint NOT NULL,
    entry_id bigint NOT NULL,
    skill text NOT NULL,
    box integer NOT NULL,
    due_day integer NOT NULL,
    recalls integer NOT NULL,
    counted_day integer NOT NULL,
    answered_at bigint DEFAULT '0'::bigint NOT NULL,
    CONSTRAINT study_records_answered_at_check CHECK ((answered_at >= 0)),
    CONSTRAINT study_records_box_check CHECK (((box >= 0) AND (box <= 5))),
    CONSTRAINT study_records_recalls_check CHECK ((recalls >= 0)),
    CONSTRAINT study_records_skill_check CHECK ((skill = ANY (ARRAY['meaning'::text, 'spelling'::text])))
);


--
-- Name: cache; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cache (
    key character varying(255) NOT NULL,
    value text NOT NULL,
    expiration timestamp(6) without time zone NOT NULL
);


--
-- Name: cache_locks; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.cache_locks (
    key character varying(255) NOT NULL,
    owner character varying(255) NOT NULL,
    expiration timestamp(6) without time zone NOT NULL
);


--
-- Name: failed_jobs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.failed_jobs (
    id bigint NOT NULL,
    job_id character varying(36) NOT NULL,
    connection character varying(255) NOT NULL,
    queue character varying(255) NOT NULL,
    payload text NOT NULL,
    error text NOT NULL,
    failed_at timestamp(6) without time zone NOT NULL
);


--
-- Name: failed_jobs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.failed_jobs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: failed_jobs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.failed_jobs_id_seq OWNED BY public.failed_jobs.id;


--
-- Name: job_batch_jobs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.job_batch_jobs (
    batch_id character varying(36) NOT NULL,
    job_id character varying(36) NOT NULL,
    status character varying(16) NOT NULL
);


--
-- Name: job_batches; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.job_batches (
    id character varying(36) NOT NULL,
    name character varying(255),
    total_jobs integer NOT NULL,
    pending_jobs integer NOT NULL,
    failed_jobs integer NOT NULL,
    options text NOT NULL,
    created_at timestamp(6) without time zone NOT NULL,
    cancelled_at timestamp(6) without time zone,
    finished_at timestamp(6) without time zone
);


--
-- Name: jobs; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.jobs (
    id bigint NOT NULL,
    queue character varying(255) NOT NULL,
    payload text NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    reserved_at timestamp(6) without time zone,
    available_at timestamp(6) without time zone NOT NULL,
    created_at timestamp(6) without time zone NOT NULL
);


--
-- Name: jobs_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.jobs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: jobs_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.jobs_id_seq OWNED BY public.jobs.id;


--
-- Name: migrations; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.migrations (
    id integer NOT NULL,
    migration character varying(255) NOT NULL,
    batch integer NOT NULL
);


--
-- Name: migrations_id_seq; Type: SEQUENCE; Schema: public; Owner: -
--

CREATE SEQUENCE public.migrations_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: migrations_id_seq; Type: SEQUENCE OWNED BY; Schema: public; Owner: -
--

ALTER SEQUENCE public.migrations_id_seq OWNED BY public.migrations.id;


--
-- Name: sessions; Type: TABLE; Schema: public; Owner: -
--

CREATE TABLE public.sessions (
    id character varying(255) NOT NULL,
    user_id bigint,
    ip_address character varying(45),
    user_agent text,
    payload text NOT NULL,
    last_activity timestamp(6) without time zone NOT NULL
);


--
-- Name: relations; Type: TABLE; Schema: semantics; Owner: -
--

CREATE TABLE semantics.relations (
    id bigint NOT NULL,
    from_entry_id bigint NOT NULL,
    to_entry_id bigint NOT NULL,
    type_code text NOT NULL,
    note text DEFAULT ''::text NOT NULL,
    created_at timestamp(6) without time zone DEFAULT CURRENT_TIMESTAMP NOT NULL,
    origin text DEFAULT 'person'::text NOT NULL,
    review_status text DEFAULT 'unverified'::text NOT NULL,
    verified_by bigint,
    verified_at timestamp(6) without time zone,
    CONSTRAINT relations_entries_check CHECK ((from_entry_id <> to_entry_id)),
    CONSTRAINT relations_origin_check CHECK ((origin = ANY (ARRAY['person'::text, 'import'::text, 'ai'::text]))),
    CONSTRAINT relations_review_status_check CHECK ((review_status = ANY (ARRAY['unverified'::text, 'verified'::text, 'rejected'::text]))),
    CONSTRAINT relations_verified_at_check CHECK (((verified_by IS NULL) = (verified_at IS NULL))),
    CONSTRAINT relations_verified_by_check CHECK (((review_status = 'unverified'::text) = (verified_by IS NULL)))
);


--
-- Name: relations_id_seq; Type: SEQUENCE; Schema: semantics; Owner: -
--

CREATE SEQUENCE semantics.relations_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: relations_id_seq; Type: SEQUENCE OWNED BY; Schema: semantics; Owner: -
--

ALTER SEQUENCE semantics.relations_id_seq OWNED BY semantics.relations.id;


--
-- Name: translations; Type: TABLE; Schema: translation; Owner: -
--

CREATE TABLE translation.translations (
    id bigint NOT NULL,
    entry_id bigint NOT NULL,
    language_code text NOT NULL,
    sense_group smallint DEFAULT '0'::smallint NOT NULL,
    "position" smallint NOT NULL,
    text text NOT NULL,
    normalized text GENERATED ALWAYS AS (search."normalize"(text, language_code)) STORED,
    CONSTRAINT translations_position_check CHECK (("position" >= 0)),
    CONSTRAINT translations_sense_group_check CHECK ((sense_group >= 0)),
    CONSTRAINT translations_text_check CHECK ((text <> ''::text))
);


--
-- Name: translations_id_seq; Type: SEQUENCE; Schema: translation; Owner: -
--

CREATE SEQUENCE translation.translations_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;


--
-- Name: translations_id_seq; Type: SEQUENCE OWNED BY; Schema: translation; Owner: -
--

ALTER SEQUENCE translation.translations_id_seq OWNED BY translation.translations.id;


--
-- Name: suggestions id; Type: DEFAULT; Schema: assistant; Owner: -
--

ALTER TABLE ONLY assistant.suggestions ALTER COLUMN id SET DEFAULT nextval('assistant.suggestions_id_seq'::regclass);


--
-- Name: correction_reports id; Type: DEFAULT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.correction_reports ALTER COLUMN id SET DEFAULT nextval('community.correction_reports_id_seq'::regclass);


--
-- Name: corrections id; Type: DEFAULT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.corrections ALTER COLUMN id SET DEFAULT nextval('community.corrections_id_seq'::regclass);


--
-- Name: deck_reports id; Type: DEFAULT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.deck_reports ALTER COLUMN id SET DEFAULT nextval('community.deck_reports_id_seq'::regclass);


--
-- Name: examples id; Type: DEFAULT; Schema: corpus; Owner: -
--

ALTER TABLE ONLY corpus.examples ALTER COLUMN id SET DEFAULT nextval('corpus.examples_id_seq'::regclass);


--
-- Name: users id; Type: DEFAULT; Schema: identity; Owner: -
--

ALTER TABLE ONLY identity.users ALTER COLUMN id SET DEFAULT nextval('identity.users_id_seq'::regclass);


--
-- Name: reports id; Type: DEFAULT; Schema: knowledge; Owner: -
--

ALTER TABLE ONLY knowledge.reports ALTER COLUMN id SET DEFAULT nextval('knowledge.reports_id_seq'::regclass);


--
-- Name: revisions id; Type: DEFAULT; Schema: knowledge; Owner: -
--

ALTER TABLE ONLY knowledge.revisions ALTER COLUMN id SET DEFAULT nextval('knowledge.revisions_id_seq'::regclass);


--
-- Name: decks id; Type: DEFAULT; Schema: learning; Owner: -
--

ALTER TABLE ONLY learning.decks ALTER COLUMN id SET DEFAULT nextval('learning.decks_id_seq'::regclass);


--
-- Name: entries id; Type: DEFAULT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.entries ALTER COLUMN id SET DEFAULT nextval('lexicon.entries_id_seq'::regclass);


--
-- Name: forms id; Type: DEFAULT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.forms ALTER COLUMN id SET DEFAULT nextval('lexicon.forms_id_seq'::regclass);


--
-- Name: audit_log id; Type: DEFAULT; Schema: moderation; Owner: -
--

ALTER TABLE ONLY moderation.audit_log ALTER COLUMN id SET DEFAULT nextval('moderation.audit_log_id_seq'::regclass);


--
-- Name: suspensions id; Type: DEFAULT; Schema: moderation; Owner: -
--

ALTER TABLE ONLY moderation.suspensions ALTER COLUMN id SET DEFAULT nextval('moderation.suspensions_id_seq'::regclass);


--
-- Name: roots id; Type: DEFAULT; Schema: morphology; Owner: -
--

ALTER TABLE ONLY morphology.roots ALTER COLUMN id SET DEFAULT nextval('morphology.roots_id_seq'::regclass);


--
-- Name: failed_jobs id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.failed_jobs ALTER COLUMN id SET DEFAULT nextval('public.failed_jobs_id_seq'::regclass);


--
-- Name: jobs id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jobs ALTER COLUMN id SET DEFAULT nextval('public.jobs_id_seq'::regclass);


--
-- Name: migrations id; Type: DEFAULT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.migrations ALTER COLUMN id SET DEFAULT nextval('public.migrations_id_seq'::regclass);


--
-- Name: relations id; Type: DEFAULT; Schema: semantics; Owner: -
--

ALTER TABLE ONLY semantics.relations ALTER COLUMN id SET DEFAULT nextval('semantics.relations_id_seq'::regclass);


--
-- Name: translations id; Type: DEFAULT; Schema: translation; Owner: -
--

ALTER TABLE ONLY translation.translations ALTER COLUMN id SET DEFAULT nextval('translation.translations_id_seq'::regclass);


--
-- Name: permissions permissions_pkey; Type: CONSTRAINT; Schema: access; Owner: -
--

ALTER TABLE ONLY access.permissions
    ADD CONSTRAINT permissions_pkey PRIMARY KEY (code);


--
-- Name: role_permissions role_permissions_pkey; Type: CONSTRAINT; Schema: access; Owner: -
--

ALTER TABLE ONLY access.role_permissions
    ADD CONSTRAINT role_permissions_pkey PRIMARY KEY (role_code, permission_code);


--
-- Name: roles roles_pkey; Type: CONSTRAINT; Schema: access; Owner: -
--

ALTER TABLE ONLY access.roles
    ADD CONSTRAINT roles_pkey PRIMARY KEY (code);


--
-- Name: user_roles user_roles_pkey; Type: CONSTRAINT; Schema: access; Owner: -
--

ALTER TABLE ONLY access.user_roles
    ADD CONSTRAINT user_roles_pkey PRIMARY KEY (user_id, role_code);


--
-- Name: suggestions suggestions_pkey; Type: CONSTRAINT; Schema: assistant; Owner: -
--

ALTER TABLE ONLY assistant.suggestions
    ADD CONSTRAINT suggestions_pkey PRIMARY KEY (id);


--
-- Name: blocks blocks_pkey; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.blocks
    ADD CONSTRAINT blocks_pkey PRIMARY KEY (blocker_id, blocked_id);


--
-- Name: correction_reports community_correction_reports_correction_id_reporter_id_unique; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.correction_reports
    ADD CONSTRAINT community_correction_reports_correction_id_reporter_id_unique UNIQUE (correction_id, reporter_id);


--
-- Name: identities community_identities_user_id_unique; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.identities
    ADD CONSTRAINT community_identities_user_id_unique UNIQUE (user_id);


--
-- Name: profiles community_profiles_handle_unique; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.profiles
    ADD CONSTRAINT community_profiles_handle_unique UNIQUE (handle);


--
-- Name: correction_reports correction_reports_pkey; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.correction_reports
    ADD CONSTRAINT correction_reports_pkey PRIMARY KEY (id);


--
-- Name: correction_votes correction_votes_pkey; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.correction_votes
    ADD CONSTRAINT correction_votes_pkey PRIMARY KEY (correction_id, user_id);


--
-- Name: corrections corrections_pkey; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.corrections
    ADD CONSTRAINT corrections_pkey PRIMARY KEY (id);


--
-- Name: deck_reports deck_reports_pkey; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.deck_reports
    ADD CONSTRAINT deck_reports_pkey PRIMARY KEY (id);


--
-- Name: identities identities_pkey; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.identities
    ADD CONSTRAINT identities_pkey PRIMARY KEY (subject);


--
-- Name: locked_entries locked_entries_pkey; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.locked_entries
    ADD CONSTRAINT locked_entries_pkey PRIMARY KEY (entry_id);


--
-- Name: profiles profiles_pkey; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.profiles
    ADD CONSTRAINT profiles_pkey PRIMARY KEY (user_id);


--
-- Name: terms_acceptances terms_acceptances_pkey; Type: CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.terms_acceptances
    ADD CONSTRAINT terms_acceptances_pkey PRIMARY KEY (user_id, version);


--
-- Name: examples corpus_examples_entry_id_position_unique; Type: CONSTRAINT; Schema: corpus; Owner: -
--

ALTER TABLE ONLY corpus.examples
    ADD CONSTRAINT corpus_examples_entry_id_position_unique UNIQUE (entry_id, "position");


--
-- Name: example_texts example_texts_pkey; Type: CONSTRAINT; Schema: corpus; Owner: -
--

ALTER TABLE ONLY corpus.example_texts
    ADD CONSTRAINT example_texts_pkey PRIMARY KEY (example_id, language_code);


--
-- Name: examples examples_pkey; Type: CONSTRAINT; Schema: corpus; Owner: -
--

ALTER TABLE ONLY corpus.examples
    ADD CONSTRAINT examples_pkey PRIMARY KEY (id);


--
-- Name: users identity_users_email_unique; Type: CONSTRAINT; Schema: identity; Owner: -
--

ALTER TABLE ONLY identity.users
    ADD CONSTRAINT identity_users_email_unique UNIQUE (email);


--
-- Name: users identity_users_public_id_unique; Type: CONSTRAINT; Schema: identity; Owner: -
--

ALTER TABLE ONLY identity.users
    ADD CONSTRAINT identity_users_public_id_unique UNIQUE (public_id);


--
-- Name: users users_pkey; Type: CONSTRAINT; Schema: identity; Owner: -
--

ALTER TABLE ONLY identity.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);


--
-- Name: revisions knowledge_revisions_version_unique; Type: CONSTRAINT; Schema: knowledge; Owner: -
--

ALTER TABLE ONLY knowledge.revisions
    ADD CONSTRAINT knowledge_revisions_version_unique UNIQUE (version);


--
-- Name: reports reports_pkey; Type: CONSTRAINT; Schema: knowledge; Owner: -
--

ALTER TABLE ONLY knowledge.reports
    ADD CONSTRAINT reports_pkey PRIMARY KEY (id);


--
-- Name: revisions revisions_pkey; Type: CONSTRAINT; Schema: knowledge; Owner: -
--

ALTER TABLE ONLY knowledge.revisions
    ADD CONSTRAINT revisions_pkey PRIMARY KEY (id);


--
-- Name: languages languages_pkey; Type: CONSTRAINT; Schema: language; Owner: -
--

ALTER TABLE ONLY language.languages
    ADD CONSTRAINT languages_pkey PRIMARY KEY (code);


--
-- Name: parts_of_speech parts_of_speech_pkey; Type: CONSTRAINT; Schema: language; Owner: -
--

ALTER TABLE ONLY language.parts_of_speech
    ADD CONSTRAINT parts_of_speech_pkey PRIMARY KEY (code);


--
-- Name: relation_types relation_types_pkey; Type: CONSTRAINT; Schema: language; Owner: -
--

ALTER TABLE ONLY language.relation_types
    ADD CONSTRAINT relation_types_pkey PRIMARY KEY (code);


--
-- Name: scripts scripts_pkey; Type: CONSTRAINT; Schema: language; Owner: -
--

ALTER TABLE ONLY language.scripts
    ADD CONSTRAINT scripts_pkey PRIMARY KEY (code);


--
-- Name: deck_entries deck_entries_pkey; Type: CONSTRAINT; Schema: learning; Owner: -
--

ALTER TABLE ONLY learning.deck_entries
    ADD CONSTRAINT deck_entries_pkey PRIMARY KEY (deck_id, entry_id);


--
-- Name: decks decks_pkey; Type: CONSTRAINT; Schema: learning; Owner: -
--

ALTER TABLE ONLY learning.decks
    ADD CONSTRAINT decks_pkey PRIMARY KEY (id);


--
-- Name: decks learning_decks_public_id_unique; Type: CONSTRAINT; Schema: learning; Owner: -
--

ALTER TABLE ONLY learning.decks
    ADD CONSTRAINT learning_decks_public_id_unique UNIQUE (public_id);


--
-- Name: entries entries_pkey; Type: CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.entries
    ADD CONSTRAINT entries_pkey PRIMARY KEY (id);


--
-- Name: forms forms_pkey; Type: CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.forms
    ADD CONSTRAINT forms_pkey PRIMARY KEY (id);


--
-- Name: entries lexicon_entries_public_id_unique; Type: CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.entries
    ADD CONSTRAINT lexicon_entries_public_id_unique UNIQUE (public_id);


--
-- Name: forms lexicon_forms_entry_id_kind_position_unique; Type: CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.forms
    ADD CONSTRAINT lexicon_forms_entry_id_kind_position_unique UNIQUE (entry_id, kind, "position");


--
-- Name: phrase_words phrase_words_pkey; Type: CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.phrase_words
    ADD CONSTRAINT phrase_words_pkey PRIMARY KEY (phrase_entry_id, word_entry_id);


--
-- Name: audit_log audit_log_pkey; Type: CONSTRAINT; Schema: moderation; Owner: -
--

ALTER TABLE ONLY moderation.audit_log
    ADD CONSTRAINT audit_log_pkey PRIMARY KEY (id);


--
-- Name: suspensions suspensions_pkey; Type: CONSTRAINT; Schema: moderation; Owner: -
--

ALTER TABLE ONLY moderation.suspensions
    ADD CONSTRAINT suspensions_pkey PRIMARY KEY (id);


--
-- Name: entry_morphology entry_morphology_pkey; Type: CONSTRAINT; Schema: morphology; Owner: -
--

ALTER TABLE ONLY morphology.entry_morphology
    ADD CONSTRAINT entry_morphology_pkey PRIMARY KEY (entry_id);


--
-- Name: roots morphology_roots_language_code_letters_unique; Type: CONSTRAINT; Schema: morphology; Owner: -
--

ALTER TABLE ONLY morphology.roots
    ADD CONSTRAINT morphology_roots_language_code_letters_unique UNIQUE (language_code, letters);


--
-- Name: roots roots_pkey; Type: CONSTRAINT; Schema: morphology; Owner: -
--

ALTER TABLE ONLY morphology.roots
    ADD CONSTRAINT roots_pkey PRIMARY KEY (id);


--
-- Name: study_records study_records_pkey; Type: CONSTRAINT; Schema: progress; Owner: -
--

ALTER TABLE ONLY progress.study_records
    ADD CONSTRAINT study_records_pkey PRIMARY KEY (user_id, entry_id, skill);


--
-- Name: cache_locks cache_locks_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cache_locks
    ADD CONSTRAINT cache_locks_pkey PRIMARY KEY (key);


--
-- Name: cache cache_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.cache
    ADD CONSTRAINT cache_pkey PRIMARY KEY (key);


--
-- Name: failed_jobs failed_jobs_job_id_unique; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.failed_jobs
    ADD CONSTRAINT failed_jobs_job_id_unique UNIQUE (job_id);


--
-- Name: failed_jobs failed_jobs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.failed_jobs
    ADD CONSTRAINT failed_jobs_pkey PRIMARY KEY (id);


--
-- Name: job_batch_jobs job_batch_jobs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.job_batch_jobs
    ADD CONSTRAINT job_batch_jobs_pkey PRIMARY KEY (batch_id, job_id);


--
-- Name: job_batches job_batches_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.job_batches
    ADD CONSTRAINT job_batches_pkey PRIMARY KEY (id);


--
-- Name: jobs jobs_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.jobs
    ADD CONSTRAINT jobs_pkey PRIMARY KEY (id);


--
-- Name: migrations migrations_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.migrations
    ADD CONSTRAINT migrations_pkey PRIMARY KEY (id);


--
-- Name: sessions sessions_pkey; Type: CONSTRAINT; Schema: public; Owner: -
--

ALTER TABLE ONLY public.sessions
    ADD CONSTRAINT sessions_pkey PRIMARY KEY (id);


--
-- Name: relations relations_pkey; Type: CONSTRAINT; Schema: semantics; Owner: -
--

ALTER TABLE ONLY semantics.relations
    ADD CONSTRAINT relations_pkey PRIMARY KEY (id);


--
-- Name: relations semantics_relations_from_entry_id_to_entry_id_type_code_unique; Type: CONSTRAINT; Schema: semantics; Owner: -
--

ALTER TABLE ONLY semantics.relations
    ADD CONSTRAINT semantics_relations_from_entry_id_to_entry_id_type_code_unique UNIQUE (from_entry_id, to_entry_id, type_code);


--
-- Name: translations translation_translations_entry_id_language_code_position_unique; Type: CONSTRAINT; Schema: translation; Owner: -
--

ALTER TABLE ONLY translation.translations
    ADD CONSTRAINT translation_translations_entry_id_language_code_position_unique UNIQUE (entry_id, language_code, "position");


--
-- Name: translations translations_pkey; Type: CONSTRAINT; Schema: translation; Owner: -
--

ALTER TABLE ONLY translation.translations
    ADD CONSTRAINT translations_pkey PRIMARY KEY (id);


--
-- Name: suggestions_created; Type: INDEX; Schema: assistant; Owner: -
--

CREATE INDEX suggestions_created ON assistant.suggestions USING btree (created_at);


--
-- Name: suggestions_entry; Type: INDEX; Schema: assistant; Owner: -
--

CREATE INDEX suggestions_entry ON assistant.suggestions USING btree (entry_id);


--
-- Name: correction_reports_open; Type: INDEX; Schema: community; Owner: -
--

CREATE INDEX correction_reports_open ON community.correction_reports USING btree (correction_id) WHERE (status = 'open'::text);


--
-- Name: corrections_author; Type: INDEX; Schema: community; Owner: -
--

CREATE INDEX corrections_author ON community.corrections USING btree (author_id, status);


--
-- Name: corrections_listing; Type: INDEX; Schema: community; Owner: -
--

CREATE INDEX corrections_listing ON community.corrections USING btree (status, id);


--
-- Name: corrections_one_pending; Type: INDEX; Schema: community; Owner: -
--

CREATE UNIQUE INDEX corrections_one_pending ON community.corrections USING btree (entry_id, author_id) WHERE (status = 'pending'::text);


--
-- Name: deck_reports_open; Type: INDEX; Schema: community; Owner: -
--

CREATE INDEX deck_reports_open ON community.deck_reports USING btree (deck_id) WHERE (status = 'open'::text);


--
-- Name: reports_entry; Type: INDEX; Schema: knowledge; Owner: -
--

CREATE INDEX reports_entry ON knowledge.reports USING btree (entry_id);


--
-- Name: reports_open; Type: INDEX; Schema: knowledge; Owner: -
--

CREATE INDEX reports_open ON knowledge.reports USING btree (created_at) WHERE (resolved_at IS NULL);


--
-- Name: revisions_entry; Type: INDEX; Schema: knowledge; Owner: -
--

CREATE INDEX revisions_entry ON knowledge.revisions USING btree (entry_id);


--
-- Name: revisions_one_open; Type: INDEX; Schema: knowledge; Owner: -
--

CREATE UNIQUE INDEX revisions_one_open ON knowledge.revisions USING btree (entry_id) WHERE (status <> 'published'::text);


--
-- Name: decks_owner; Type: INDEX; Schema: learning; Owner: -
--

CREATE INDEX decks_owner ON learning.decks USING btree (owner_id);


--
-- Name: entries_main_entry; Type: INDEX; Schema: lexicon; Owner: -
--

CREATE INDEX entries_main_entry ON lexicon.entries USING btree (main_entry_id) WHERE (main_entry_id IS NOT NULL);


--
-- Name: forms_normalized; Type: INDEX; Schema: lexicon; Owner: -
--

CREATE INDEX forms_normalized ON lexicon.forms USING btree (language_code, normalized);


--
-- Name: forms_normalized_trgm; Type: INDEX; Schema: lexicon; Owner: -
--

CREATE INDEX forms_normalized_trgm ON lexicon.forms USING gin (normalized public.gin_trgm_ops);


--
-- Name: phrase_words_word; Type: INDEX; Schema: lexicon; Owner: -
--

CREATE INDEX phrase_words_word ON lexicon.phrase_words USING btree (word_entry_id);


--
-- Name: audit_log_subject; Type: INDEX; Schema: moderation; Owner: -
--

CREATE INDEX audit_log_subject ON moderation.audit_log USING btree (subject_type, subject_id);


--
-- Name: suspensions_user; Type: INDEX; Schema: moderation; Owner: -
--

CREATE INDEX suspensions_user ON moderation.suspensions USING btree (user_id, until);


--
-- Name: entry_morphology_root; Type: INDEX; Schema: morphology; Owner: -
--

CREATE INDEX entry_morphology_root ON morphology.entry_morphology USING btree (root_id);


--
-- Name: cache_expiration_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX cache_expiration_index ON public.cache USING btree (expiration);


--
-- Name: cache_locks_expiration_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX cache_locks_expiration_index ON public.cache_locks USING btree (expiration);


--
-- Name: failed_jobs_connection_queue_failed_at_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX failed_jobs_connection_queue_failed_at_index ON public.failed_jobs USING btree (connection, queue, failed_at);


--
-- Name: jobs_queue_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX jobs_queue_id_index ON public.jobs USING btree (queue, id);


--
-- Name: sessions_last_activity_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX sessions_last_activity_index ON public.sessions USING btree (last_activity);


--
-- Name: sessions_user_id_index; Type: INDEX; Schema: public; Owner: -
--

CREATE INDEX sessions_user_id_index ON public.sessions USING btree (user_id);


--
-- Name: relations_to; Type: INDEX; Schema: semantics; Owner: -
--

CREATE INDEX relations_to ON semantics.relations USING btree (to_entry_id);


--
-- Name: translations_normalized; Type: INDEX; Schema: translation; Owner: -
--

CREATE INDEX translations_normalized ON translation.translations USING btree (language_code, normalized);


--
-- Name: translations_normalized_trgm; Type: INDEX; Schema: translation; Owner: -
--

CREATE INDEX translations_normalized_trgm ON translation.translations USING gin (normalized public.gin_trgm_ops);


--
-- Name: example_texts example_unverified; Type: TRIGGER; Schema: corpus; Owner: -
--

CREATE TRIGGER example_unverified AFTER INSERT OR DELETE OR UPDATE ON corpus.example_texts FOR EACH ROW EXECUTE FUNCTION corpus.unverify_example();


--
-- Name: examples unverified_on_change; Type: TRIGGER; Schema: corpus; Owner: -
--

CREATE TRIGGER unverified_on_change BEFORE UPDATE ON corpus.examples FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();


--
-- Name: entries entries_kept; Type: TRIGGER; Schema: lexicon; Owner: -
--

CREATE TRIGGER entries_kept BEFORE DELETE ON lexicon.entries FOR EACH ROW EXECUTE FUNCTION lexicon.keep_entry();


--
-- Name: audit_log audit_log_append_only; Type: TRIGGER; Schema: moderation; Owner: -
--

CREATE TRIGGER audit_log_append_only BEFORE DELETE OR UPDATE ON moderation.audit_log FOR EACH ROW EXECUTE FUNCTION moderation.keep_audit_log();


--
-- Name: entry_morphology unverified_on_change; Type: TRIGGER; Schema: morphology; Owner: -
--

CREATE TRIGGER unverified_on_change BEFORE UPDATE ON morphology.entry_morphology FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();


--
-- Name: roots unverified_on_change; Type: TRIGGER; Schema: morphology; Owner: -
--

CREATE TRIGGER unverified_on_change BEFORE UPDATE ON morphology.roots FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();


--
-- Name: relations unverified_on_change; Type: TRIGGER; Schema: semantics; Owner: -
--

CREATE TRIGGER unverified_on_change BEFORE UPDATE ON semantics.relations FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();


--
-- Name: role_permissions access_role_permissions_permission_code_foreign; Type: FK CONSTRAINT; Schema: access; Owner: -
--

ALTER TABLE ONLY access.role_permissions
    ADD CONSTRAINT access_role_permissions_permission_code_foreign FOREIGN KEY (permission_code) REFERENCES access.permissions(code) ON DELETE CASCADE;


--
-- Name: role_permissions access_role_permissions_role_code_foreign; Type: FK CONSTRAINT; Schema: access; Owner: -
--

ALTER TABLE ONLY access.role_permissions
    ADD CONSTRAINT access_role_permissions_role_code_foreign FOREIGN KEY (role_code) REFERENCES access.roles(code) ON DELETE CASCADE;


--
-- Name: user_roles access_user_roles_granted_by_foreign; Type: FK CONSTRAINT; Schema: access; Owner: -
--

ALTER TABLE ONLY access.user_roles
    ADD CONSTRAINT access_user_roles_granted_by_foreign FOREIGN KEY (granted_by) REFERENCES identity.users(id) ON DELETE SET NULL;


--
-- Name: user_roles access_user_roles_role_code_foreign; Type: FK CONSTRAINT; Schema: access; Owner: -
--

ALTER TABLE ONLY access.user_roles
    ADD CONSTRAINT access_user_roles_role_code_foreign FOREIGN KEY (role_code) REFERENCES access.roles(code);


--
-- Name: user_roles access_user_roles_user_id_foreign; Type: FK CONSTRAINT; Schema: access; Owner: -
--

ALTER TABLE ONLY access.user_roles
    ADD CONSTRAINT access_user_roles_user_id_foreign FOREIGN KEY (user_id) REFERENCES identity.users(id) ON DELETE CASCADE;


--
-- Name: suggestions assistant_suggestions_entry_id_foreign; Type: FK CONSTRAINT; Schema: assistant; Owner: -
--

ALTER TABLE ONLY assistant.suggestions
    ADD CONSTRAINT assistant_suggestions_entry_id_foreign FOREIGN KEY (entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: suggestions assistant_suggestions_requested_by_foreign; Type: FK CONSTRAINT; Schema: assistant; Owner: -
--

ALTER TABLE ONLY assistant.suggestions
    ADD CONSTRAINT assistant_suggestions_requested_by_foreign FOREIGN KEY (requested_by) REFERENCES identity.users(id) ON DELETE SET NULL;


--
-- Name: blocks community_blocks_blocked_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.blocks
    ADD CONSTRAINT community_blocks_blocked_id_foreign FOREIGN KEY (blocked_id) REFERENCES identity.users(id) ON DELETE CASCADE;


--
-- Name: blocks community_blocks_blocker_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.blocks
    ADD CONSTRAINT community_blocks_blocker_id_foreign FOREIGN KEY (blocker_id) REFERENCES identity.users(id) ON DELETE CASCADE;


--
-- Name: correction_reports community_correction_reports_correction_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.correction_reports
    ADD CONSTRAINT community_correction_reports_correction_id_foreign FOREIGN KEY (correction_id) REFERENCES community.corrections(id) ON DELETE CASCADE;


--
-- Name: correction_reports community_correction_reports_reporter_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.correction_reports
    ADD CONSTRAINT community_correction_reports_reporter_id_foreign FOREIGN KEY (reporter_id) REFERENCES identity.users(id);


--
-- Name: correction_votes community_correction_votes_correction_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.correction_votes
    ADD CONSTRAINT community_correction_votes_correction_id_foreign FOREIGN KEY (correction_id) REFERENCES community.corrections(id) ON DELETE CASCADE;


--
-- Name: correction_votes community_correction_votes_user_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.correction_votes
    ADD CONSTRAINT community_correction_votes_user_id_foreign FOREIGN KEY (user_id) REFERENCES identity.users(id);


--
-- Name: corrections community_corrections_author_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.corrections
    ADD CONSTRAINT community_corrections_author_id_foreign FOREIGN KEY (author_id) REFERENCES identity.users(id);


--
-- Name: corrections community_corrections_decided_by_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.corrections
    ADD CONSTRAINT community_corrections_decided_by_foreign FOREIGN KEY (decided_by) REFERENCES identity.users(id);


--
-- Name: corrections community_corrections_entry_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.corrections
    ADD CONSTRAINT community_corrections_entry_id_foreign FOREIGN KEY (entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: deck_reports community_deck_reports_deck_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.deck_reports
    ADD CONSTRAINT community_deck_reports_deck_id_foreign FOREIGN KEY (deck_id) REFERENCES learning.decks(id) ON DELETE CASCADE;


--
-- Name: identities community_identities_user_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.identities
    ADD CONSTRAINT community_identities_user_id_foreign FOREIGN KEY (user_id) REFERENCES identity.users(id) ON DELETE CASCADE;


--
-- Name: locked_entries community_locked_entries_entry_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.locked_entries
    ADD CONSTRAINT community_locked_entries_entry_id_foreign FOREIGN KEY (entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: locked_entries community_locked_entries_locked_by_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.locked_entries
    ADD CONSTRAINT community_locked_entries_locked_by_foreign FOREIGN KEY (locked_by) REFERENCES identity.users(id);


--
-- Name: profiles community_profiles_user_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.profiles
    ADD CONSTRAINT community_profiles_user_id_foreign FOREIGN KEY (user_id) REFERENCES identity.users(id) ON DELETE CASCADE;


--
-- Name: terms_acceptances community_terms_acceptances_user_id_foreign; Type: FK CONSTRAINT; Schema: community; Owner: -
--

ALTER TABLE ONLY community.terms_acceptances
    ADD CONSTRAINT community_terms_acceptances_user_id_foreign FOREIGN KEY (user_id) REFERENCES identity.users(id) ON DELETE CASCADE;


--
-- Name: example_texts corpus_example_texts_example_id_foreign; Type: FK CONSTRAINT; Schema: corpus; Owner: -
--

ALTER TABLE ONLY corpus.example_texts
    ADD CONSTRAINT corpus_example_texts_example_id_foreign FOREIGN KEY (example_id) REFERENCES corpus.examples(id) ON DELETE CASCADE;


--
-- Name: example_texts corpus_example_texts_language_code_foreign; Type: FK CONSTRAINT; Schema: corpus; Owner: -
--

ALTER TABLE ONLY corpus.example_texts
    ADD CONSTRAINT corpus_example_texts_language_code_foreign FOREIGN KEY (language_code) REFERENCES language.languages(code);


--
-- Name: examples corpus_examples_entry_id_foreign; Type: FK CONSTRAINT; Schema: corpus; Owner: -
--

ALTER TABLE ONLY corpus.examples
    ADD CONSTRAINT corpus_examples_entry_id_foreign FOREIGN KEY (entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: examples corpus_examples_verified_by_foreign; Type: FK CONSTRAINT; Schema: corpus; Owner: -
--

ALTER TABLE ONLY corpus.examples
    ADD CONSTRAINT corpus_examples_verified_by_foreign FOREIGN KEY (verified_by) REFERENCES identity.users(id);


--
-- Name: users identity_users_role_foreign; Type: FK CONSTRAINT; Schema: identity; Owner: -
--

ALTER TABLE ONLY identity.users
    ADD CONSTRAINT identity_users_role_foreign FOREIGN KEY (role) REFERENCES access.roles(code);


--
-- Name: reports knowledge_reports_entry_id_foreign; Type: FK CONSTRAINT; Schema: knowledge; Owner: -
--

ALTER TABLE ONLY knowledge.reports
    ADD CONSTRAINT knowledge_reports_entry_id_foreign FOREIGN KEY (entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: reports knowledge_reports_resolved_by_foreign; Type: FK CONSTRAINT; Schema: knowledge; Owner: -
--

ALTER TABLE ONLY knowledge.reports
    ADD CONSTRAINT knowledge_reports_resolved_by_foreign FOREIGN KEY (resolved_by) REFERENCES identity.users(id) ON DELETE SET NULL;


--
-- Name: revisions knowledge_revisions_author_id_foreign; Type: FK CONSTRAINT; Schema: knowledge; Owner: -
--

ALTER TABLE ONLY knowledge.revisions
    ADD CONSTRAINT knowledge_revisions_author_id_foreign FOREIGN KEY (author_id) REFERENCES identity.users(id);


--
-- Name: revisions knowledge_revisions_entry_id_foreign; Type: FK CONSTRAINT; Schema: knowledge; Owner: -
--

ALTER TABLE ONLY knowledge.revisions
    ADD CONSTRAINT knowledge_revisions_entry_id_foreign FOREIGN KEY (entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: revisions knowledge_revisions_publisher_id_foreign; Type: FK CONSTRAINT; Schema: knowledge; Owner: -
--

ALTER TABLE ONLY knowledge.revisions
    ADD CONSTRAINT knowledge_revisions_publisher_id_foreign FOREIGN KEY (publisher_id) REFERENCES identity.users(id);


--
-- Name: revisions knowledge_revisions_reviewer_id_foreign; Type: FK CONSTRAINT; Schema: knowledge; Owner: -
--

ALTER TABLE ONLY knowledge.revisions
    ADD CONSTRAINT knowledge_revisions_reviewer_id_foreign FOREIGN KEY (reviewer_id) REFERENCES identity.users(id);


--
-- Name: languages language_languages_parent_code_foreign; Type: FK CONSTRAINT; Schema: language; Owner: -
--

ALTER TABLE ONLY language.languages
    ADD CONSTRAINT language_languages_parent_code_foreign FOREIGN KEY (parent_code) REFERENCES language.languages(code);


--
-- Name: deck_entries learning_deck_entries_deck_id_foreign; Type: FK CONSTRAINT; Schema: learning; Owner: -
--

ALTER TABLE ONLY learning.deck_entries
    ADD CONSTRAINT learning_deck_entries_deck_id_foreign FOREIGN KEY (deck_id) REFERENCES learning.decks(id) ON DELETE CASCADE;


--
-- Name: deck_entries learning_deck_entries_entry_id_foreign; Type: FK CONSTRAINT; Schema: learning; Owner: -
--

ALTER TABLE ONLY learning.deck_entries
    ADD CONSTRAINT learning_deck_entries_entry_id_foreign FOREIGN KEY (entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: decks learning_decks_owner_id_foreign; Type: FK CONSTRAINT; Schema: learning; Owner: -
--

ALTER TABLE ONLY learning.decks
    ADD CONSTRAINT learning_decks_owner_id_foreign FOREIGN KEY (owner_id) REFERENCES identity.users(id) ON DELETE CASCADE;


--
-- Name: entries lexicon_entries_duplicate_of_foreign; Type: FK CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.entries
    ADD CONSTRAINT lexicon_entries_duplicate_of_foreign FOREIGN KEY (duplicate_of) REFERENCES lexicon.entries(id) ON DELETE SET NULL;


--
-- Name: entries lexicon_entries_language_code_foreign; Type: FK CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.entries
    ADD CONSTRAINT lexicon_entries_language_code_foreign FOREIGN KEY (language_code) REFERENCES language.languages(code);


--
-- Name: entries lexicon_entries_main_entry_id_foreign; Type: FK CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.entries
    ADD CONSTRAINT lexicon_entries_main_entry_id_foreign FOREIGN KEY (main_entry_id) REFERENCES lexicon.entries(id) ON DELETE SET NULL;


--
-- Name: entries lexicon_entries_part_of_speech_code_foreign; Type: FK CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.entries
    ADD CONSTRAINT lexicon_entries_part_of_speech_code_foreign FOREIGN KEY (part_of_speech_code) REFERENCES language.parts_of_speech(code);


--
-- Name: forms lexicon_forms_entry_id_foreign; Type: FK CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.forms
    ADD CONSTRAINT lexicon_forms_entry_id_foreign FOREIGN KEY (entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: forms lexicon_forms_language_code_foreign; Type: FK CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.forms
    ADD CONSTRAINT lexicon_forms_language_code_foreign FOREIGN KEY (language_code) REFERENCES language.languages(code);


--
-- Name: forms lexicon_forms_script_code_foreign; Type: FK CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.forms
    ADD CONSTRAINT lexicon_forms_script_code_foreign FOREIGN KEY (script_code) REFERENCES language.scripts(code);


--
-- Name: phrase_words lexicon_phrase_words_phrase_entry_id_foreign; Type: FK CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.phrase_words
    ADD CONSTRAINT lexicon_phrase_words_phrase_entry_id_foreign FOREIGN KEY (phrase_entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: phrase_words lexicon_phrase_words_word_entry_id_foreign; Type: FK CONSTRAINT; Schema: lexicon; Owner: -
--

ALTER TABLE ONLY lexicon.phrase_words
    ADD CONSTRAINT lexicon_phrase_words_word_entry_id_foreign FOREIGN KEY (word_entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: suspensions moderation_suspensions_created_by_foreign; Type: FK CONSTRAINT; Schema: moderation; Owner: -
--

ALTER TABLE ONLY moderation.suspensions
    ADD CONSTRAINT moderation_suspensions_created_by_foreign FOREIGN KEY (created_by) REFERENCES identity.users(id);


--
-- Name: suspensions moderation_suspensions_user_id_foreign; Type: FK CONSTRAINT; Schema: moderation; Owner: -
--

ALTER TABLE ONLY moderation.suspensions
    ADD CONSTRAINT moderation_suspensions_user_id_foreign FOREIGN KEY (user_id) REFERENCES identity.users(id) ON DELETE CASCADE;


--
-- Name: entry_morphology morphology_entry_morphology_entry_id_foreign; Type: FK CONSTRAINT; Schema: morphology; Owner: -
--

ALTER TABLE ONLY morphology.entry_morphology
    ADD CONSTRAINT morphology_entry_morphology_entry_id_foreign FOREIGN KEY (entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: entry_morphology morphology_entry_morphology_root_id_foreign; Type: FK CONSTRAINT; Schema: morphology; Owner: -
--

ALTER TABLE ONLY morphology.entry_morphology
    ADD CONSTRAINT morphology_entry_morphology_root_id_foreign FOREIGN KEY (root_id) REFERENCES morphology.roots(id);


--
-- Name: entry_morphology morphology_entry_morphology_verified_by_foreign; Type: FK CONSTRAINT; Schema: morphology; Owner: -
--

ALTER TABLE ONLY morphology.entry_morphology
    ADD CONSTRAINT morphology_entry_morphology_verified_by_foreign FOREIGN KEY (verified_by) REFERENCES identity.users(id);


--
-- Name: roots morphology_roots_language_code_foreign; Type: FK CONSTRAINT; Schema: morphology; Owner: -
--

ALTER TABLE ONLY morphology.roots
    ADD CONSTRAINT morphology_roots_language_code_foreign FOREIGN KEY (language_code) REFERENCES language.languages(code);


--
-- Name: roots morphology_roots_verified_by_foreign; Type: FK CONSTRAINT; Schema: morphology; Owner: -
--

ALTER TABLE ONLY morphology.roots
    ADD CONSTRAINT morphology_roots_verified_by_foreign FOREIGN KEY (verified_by) REFERENCES identity.users(id);


--
-- Name: study_records progress_study_records_entry_id_foreign; Type: FK CONSTRAINT; Schema: progress; Owner: -
--

ALTER TABLE ONLY progress.study_records
    ADD CONSTRAINT progress_study_records_entry_id_foreign FOREIGN KEY (entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: study_records progress_study_records_user_id_foreign; Type: FK CONSTRAINT; Schema: progress; Owner: -
--

ALTER TABLE ONLY progress.study_records
    ADD CONSTRAINT progress_study_records_user_id_foreign FOREIGN KEY (user_id) REFERENCES identity.users(id) ON DELETE CASCADE;


--
-- Name: relations semantics_relations_from_entry_id_foreign; Type: FK CONSTRAINT; Schema: semantics; Owner: -
--

ALTER TABLE ONLY semantics.relations
    ADD CONSTRAINT semantics_relations_from_entry_id_foreign FOREIGN KEY (from_entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: relations semantics_relations_to_entry_id_foreign; Type: FK CONSTRAINT; Schema: semantics; Owner: -
--

ALTER TABLE ONLY semantics.relations
    ADD CONSTRAINT semantics_relations_to_entry_id_foreign FOREIGN KEY (to_entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: relations semantics_relations_type_code_foreign; Type: FK CONSTRAINT; Schema: semantics; Owner: -
--

ALTER TABLE ONLY semantics.relations
    ADD CONSTRAINT semantics_relations_type_code_foreign FOREIGN KEY (type_code) REFERENCES language.relation_types(code);


--
-- Name: relations semantics_relations_verified_by_foreign; Type: FK CONSTRAINT; Schema: semantics; Owner: -
--

ALTER TABLE ONLY semantics.relations
    ADD CONSTRAINT semantics_relations_verified_by_foreign FOREIGN KEY (verified_by) REFERENCES identity.users(id);


--
-- Name: translations translation_translations_entry_id_foreign; Type: FK CONSTRAINT; Schema: translation; Owner: -
--

ALTER TABLE ONLY translation.translations
    ADD CONSTRAINT translation_translations_entry_id_foreign FOREIGN KEY (entry_id) REFERENCES lexicon.entries(id) ON DELETE CASCADE;


--
-- Name: translations translation_translations_language_code_foreign; Type: FK CONSTRAINT; Schema: translation; Owner: -
--

ALTER TABLE ONLY translation.translations
    ADD CONSTRAINT translation_translations_language_code_foreign FOREIGN KEY (language_code) REFERENCES language.languages(code);


--
-- PostgreSQL database dump complete
--

