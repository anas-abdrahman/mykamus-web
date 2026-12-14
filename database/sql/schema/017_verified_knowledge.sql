-- Linguistic analysis says where it came from and whether a qualified person checked it. Rows are unverified until
-- someone does, and changing a checked row makes it unverified again.
CREATE OR REPLACE FUNCTION knowledge.unverify_on_change() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE
    -- "normalized" is generated from the text, so it is not yet filled in here and says nothing of its own.
    review text[] := ARRAY['review_status', 'verified_by', 'verified_at', 'source_id', 'normalized'];
BEGIN
    IF to_jsonb(NEW) - review IS DISTINCT FROM to_jsonb(OLD) - review THEN
        NEW.review_status := 'unverified';
        NEW.verified_by := NULL;
        NEW.verified_at := NULL;
    END IF;
    RETURN NEW;
END
$$;

ALTER TABLE morphology.roots
    ADD COLUMN origin text NOT NULL DEFAULT 'person' CHECK (origin IN ('person', 'import', 'ai')),
    ADD COLUMN review_status text NOT NULL DEFAULT 'unverified' CHECK (review_status IN ('unverified', 'verified', 'rejected')),
    ADD COLUMN source_id bigint REFERENCES sources.sources (id),
    ADD COLUMN verified_by bigint REFERENCES identity.users (id),
    ADD COLUMN verified_at timestamptz,
    ADD CHECK ((review_status = 'unverified') = (verified_by IS NULL)),
    ADD CHECK ((verified_by IS NULL) = (verified_at IS NULL));
CREATE TRIGGER unverified_on_change BEFORE UPDATE ON morphology.roots
    FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();
ALTER TABLE morphology.patterns
    ADD COLUMN origin text NOT NULL DEFAULT 'person' CHECK (origin IN ('person', 'import', 'ai')),
    ADD COLUMN review_status text NOT NULL DEFAULT 'unverified' CHECK (review_status IN ('unverified', 'verified', 'rejected')),
    ADD COLUMN source_id bigint REFERENCES sources.sources (id),
    ADD COLUMN verified_by bigint REFERENCES identity.users (id),
    ADD COLUMN verified_at timestamptz,
    ADD CHECK ((review_status = 'unverified') = (verified_by IS NULL)),
    ADD CHECK ((verified_by IS NULL) = (verified_at IS NULL));
CREATE TRIGGER unverified_on_change BEFORE UPDATE ON morphology.patterns
    FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();
ALTER TABLE morphology.entry_morphology
    ADD COLUMN origin text NOT NULL DEFAULT 'person' CHECK (origin IN ('person', 'import', 'ai')),
    ADD COLUMN review_status text NOT NULL DEFAULT 'unverified' CHECK (review_status IN ('unverified', 'verified', 'rejected')),
    ADD COLUMN source_id bigint REFERENCES sources.sources (id),
    ADD COLUMN verified_by bigint REFERENCES identity.users (id),
    ADD COLUMN verified_at timestamptz,
    ADD CHECK ((review_status = 'unverified') = (verified_by IS NULL)),
    ADD CHECK ((verified_by IS NULL) = (verified_at IS NULL));
CREATE TRIGGER unverified_on_change BEFORE UPDATE ON morphology.entry_morphology
    FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();
ALTER TABLE morphology.conjugations
    ADD COLUMN origin text NOT NULL DEFAULT 'person' CHECK (origin IN ('person', 'import', 'ai')),
    ADD COLUMN review_status text NOT NULL DEFAULT 'unverified' CHECK (review_status IN ('unverified', 'verified', 'rejected')),
    ADD COLUMN source_id bigint REFERENCES sources.sources (id),
    ADD COLUMN verified_by bigint REFERENCES identity.users (id),
    ADD COLUMN verified_at timestamptz,
    ADD CHECK ((review_status = 'unverified') = (verified_by IS NULL)),
    ADD CHECK ((verified_by IS NULL) = (verified_at IS NULL));
CREATE TRIGGER unverified_on_change BEFORE UPDATE ON morphology.conjugations
    FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();
ALTER TABLE grammar.rules
    ADD COLUMN origin text NOT NULL DEFAULT 'person' CHECK (origin IN ('person', 'import', 'ai')),
    ADD COLUMN review_status text NOT NULL DEFAULT 'unverified' CHECK (review_status IN ('unverified', 'verified', 'rejected')),
    ADD COLUMN source_id bigint REFERENCES sources.sources (id),
    ADD COLUMN verified_by bigint REFERENCES identity.users (id),
    ADD COLUMN verified_at timestamptz,
    ADD CHECK ((review_status = 'unverified') = (verified_by IS NULL)),
    ADD CHECK ((verified_by IS NULL) = (verified_at IS NULL));
CREATE TRIGGER unverified_on_change BEFORE UPDATE ON grammar.rules
    FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();
ALTER TABLE grammar.analyses
    ADD COLUMN origin text NOT NULL DEFAULT 'person' CHECK (origin IN ('person', 'import', 'ai')),
    ADD COLUMN review_status text NOT NULL DEFAULT 'unverified' CHECK (review_status IN ('unverified', 'verified', 'rejected')),
    ADD COLUMN source_id bigint REFERENCES sources.sources (id),
    ADD COLUMN verified_by bigint REFERENCES identity.users (id),
    ADD COLUMN verified_at timestamptz,
    ADD CHECK ((review_status = 'unverified') = (verified_by IS NULL)),
    ADD CHECK ((verified_by IS NULL) = (verified_at IS NULL));
CREATE TRIGGER unverified_on_change BEFORE UPDATE ON grammar.analyses
    FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();
ALTER TABLE semantics.relations
    ADD COLUMN origin text NOT NULL DEFAULT 'person' CHECK (origin IN ('person', 'import', 'ai')),
    ADD COLUMN review_status text NOT NULL DEFAULT 'unverified' CHECK (review_status IN ('unverified', 'verified', 'rejected')),
    ADD COLUMN source_id bigint REFERENCES sources.sources (id),
    ADD COLUMN verified_by bigint REFERENCES identity.users (id),
    ADD COLUMN verified_at timestamptz,
    ADD CHECK ((review_status = 'unverified') = (verified_by IS NULL)),
    ADD CHECK ((verified_by IS NULL) = (verified_at IS NULL));
CREATE TRIGGER unverified_on_change BEFORE UPDATE ON semantics.relations
    FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();
ALTER TABLE corpus.examples
    ADD COLUMN origin text NOT NULL DEFAULT 'person' CHECK (origin IN ('person', 'import', 'ai')),
    ADD COLUMN review_status text NOT NULL DEFAULT 'unverified' CHECK (review_status IN ('unverified', 'verified', 'rejected')),
    ADD COLUMN source_id bigint REFERENCES sources.sources (id),
    ADD COLUMN verified_by bigint REFERENCES identity.users (id),
    ADD COLUMN verified_at timestamptz,
    ADD CHECK ((review_status = 'unverified') = (verified_by IS NULL)),
    ADD CHECK ((verified_by IS NULL) = (verified_at IS NULL));
CREATE TRIGGER unverified_on_change BEFORE UPDATE ON corpus.examples
    FOR EACH ROW EXECUTE FUNCTION knowledge.unverify_on_change();

-- The words of an analysis or an example live in rows of their own; changing those changes what was checked.
CREATE OR REPLACE FUNCTION grammar.unverify_analysis() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE grammar.analyses SET review_status = 'unverified', verified_by = NULL, verified_at = NULL
    WHERE id IN (NEW.analysis_id, OLD.analysis_id) AND review_status <> 'unverified';
    RETURN NULL;
END
$$;
CREATE TRIGGER analysis_unverified AFTER INSERT OR UPDATE OR DELETE ON grammar.analysis_tokens
    FOR EACH ROW EXECUTE FUNCTION grammar.unverify_analysis();

CREATE OR REPLACE FUNCTION corpus.unverify_example() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    UPDATE corpus.examples SET review_status = 'unverified', verified_by = NULL, verified_at = NULL
    WHERE id IN (NEW.example_id, OLD.example_id) AND review_status <> 'unverified';
    RETURN NULL;
END
$$;
CREATE TRIGGER example_unverified AFTER INSERT OR UPDATE OR DELETE ON corpus.example_texts
    FOR EACH ROW EXECUTE FUNCTION corpus.unverify_example();

-- A source can be cited by a dictionary entry, by something a member wrote, or by a reference article.
ALTER TABLE sources.citations
    ALTER COLUMN entry_id DROP NOT NULL,
    ADD COLUMN content_id bigint REFERENCES community.contents (id),
    ADD COLUMN article_id bigint REFERENCES knowledge.articles (id),
    ADD COLUMN added_by bigint REFERENCES identity.users (id),
    ADD CHECK (num_nonnulls(entry_id, content_id, article_id) = 1),
    ADD CHECK (sense_id IS NULL OR entry_id IS NOT NULL);
CREATE INDEX citations_content ON sources.citations (content_id) WHERE content_id IS NOT NULL;
CREATE INDEX citations_article ON sources.citations (article_id) WHERE article_id IS NOT NULL;

-- A word visitors can see, or one with a history, is never erased (it can be hidden). Erasing it would take its
-- revisions, reports and citations with it. Only a new word that was never published may go.
CREATE OR REPLACE FUNCTION lexicon.keep_entry() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NOT OLD.hidden OR EXISTS (SELECT 1 FROM knowledge.revisions WHERE entry_id = OLD.id) THEN
        RAISE EXCEPTION 'entry % is hidden, never erased', OLD.id USING ERRCODE = 'restrict_violation';
    END IF;
    RETURN OLD;
END
$$;
CREATE TRIGGER entries_kept BEFORE DELETE ON lexicon.entries
    FOR EACH ROW EXECUTE FUNCTION lexicon.keep_entry();
