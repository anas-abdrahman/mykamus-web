-- Everything that can be searched, in every language.
CREATE VIEW search.terms AS
    SELECT entry_id, language_code, kind, position, text, normalized FROM lexicon.forms
    UNION ALL
    SELECT entry_id, language_code, 'translation', position, text, normalized FROM translation.translations;

-- Entries matching a query, best first: the whole term, then its start, then anywhere in it. The trigram indexes
-- serve the LIKE.
CREATE OR REPLACE FUNCTION search.match_entries(query text, language text, most integer)
    RETURNS TABLE (entry_id bigint, tier integer, length integer)
    LANGUAGE sql STABLE AS $$
    WITH needle AS (
        SELECT search.normalize(query, language) AS value,
               replace(replace(replace(search.normalize(query, language), '\', '\\'), '%', '\%'), '_', '\_') AS pattern
    )
    SELECT t.entry_id,
           min(CASE WHEN t.normalized = needle.value THEN 0
                    WHEN t.normalized LIKE needle.pattern || '%' THEN 1
                    ELSE 2 END)::integer,
           min(char_length(t.normalized))::integer
    FROM needle, search.terms t
    WHERE needle.value <> '' AND t.language_code = language AND t.normalized LIKE '%' || needle.pattern || '%'
    GROUP BY t.entry_id
    ORDER BY 2, 3, 1
    LIMIT most
$$;

-- Embeddings are kept as plain arrays, which every PostgreSQL has. When the pgvector extension is installed, a later
-- migration can add a vector column and an approximate-nearest-neighbour index beside them.
CREATE TABLE assistant.embedding_models (
    id         bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    provider   text NOT NULL,
    name       text NOT NULL,
    dimensions integer NOT NULL CHECK (dimensions > 0),
    UNIQUE (provider, name)
);

CREATE TABLE assistant.embeddings (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    model_id     bigint NOT NULL REFERENCES assistant.embedding_models (id) ON DELETE CASCADE,
    entry_id     bigint NOT NULL REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    sense_id     bigint REFERENCES lexicon.senses (id) ON DELETE CASCADE,
    content      text NOT NULL,
    content_hash text NOT NULL,
    embedding    real[] NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now(),
    UNIQUE NULLS NOT DISTINCT (model_id, entry_id, sense_id)
);
CREATE INDEX embeddings_entry ON assistant.embeddings (entry_id);

CREATE OR REPLACE FUNCTION assistant.check_dimensions() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF cardinality(NEW.embedding) <> (SELECT dimensions FROM assistant.embedding_models WHERE id = NEW.model_id) THEN
        RAISE EXCEPTION 'embedding has % numbers, not what its model produces', cardinality(NEW.embedding)
            USING ERRCODE = 'check_violation';
    END IF;
    RETURN NEW;
END
$$;
CREATE TRIGGER embeddings_dimensions BEFORE INSERT OR UPDATE ON assistant.embeddings
    FOR EACH ROW EXECUTE FUNCTION assistant.check_dimensions();

CREATE OR REPLACE FUNCTION assistant.cosine_similarity(a real[], b real[]) RETURNS double precision
    LANGUAGE sql IMMUTABLE PARALLEL SAFE STRICT AS $$
    SELECT sum(x * y) / nullif(sqrt(sum(x * x)) * sqrt(sum(y * y)), 0)
    FROM unnest(a, b) AS pair(x, y)
$$;

-- What the assistant proposed to a member of staff. It is never part of the dictionary: a person copies what they
-- agree with into a draft, which is reviewed and published like any other correction.
CREATE TABLE assistant.suggestions (
    id            bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    entry_id      bigint REFERENCES lexicon.entries (id) ON DELETE CASCADE,
    arabic        text NOT NULL,
    model         text NOT NULL,
    content       jsonb NOT NULL,
    input_tokens  integer NOT NULL DEFAULT 0 CHECK (input_tokens >= 0),
    output_tokens integer NOT NULL DEFAULT 0 CHECK (output_tokens >= 0),
    requested_by  bigint REFERENCES identity.users (id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX suggestions_entry ON assistant.suggestions (entry_id);
CREATE INDEX suggestions_created ON assistant.suggestions (created_at);
