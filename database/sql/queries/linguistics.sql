-- name: CreatePattern :one
INSERT INTO morphology.patterns (pattern, kind, verb_form, description) VALUES ($1, $2, $3, $4) RETURNING id;

-- name: SetEntryPattern :exec
INSERT INTO morphology.entry_morphology (entry_id, pattern_id, verb_form) VALUES ($1, $2, $3)
ON CONFLICT (entry_id) DO UPDATE SET pattern_id = excluded.pattern_id, verb_form = excluded.verb_form;

-- name: ListEntriesOfRoot :many
SELECT m.entry_id FROM morphology.entry_morphology m
JOIN morphology.roots r ON r.id = m.root_id
WHERE r.letters = $1 ORDER BY m.entry_id;

-- name: SetConjugation :exec
INSERT INTO morphology.conjugations (entry_id, tense, voice, mood, person, gender, number, text)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
ON CONFLICT (entry_id, tense, voice, mood, person, gender, number) DO UPDATE SET text = excluded.text;

-- name: ListConjugations :many
SELECT * FROM morphology.conjugations WHERE entry_id = $1 ORDER BY tense, voice, mood, person, gender, number;

-- name: CreateTopic :one
INSERT INTO grammar.topics (parent_id, discipline, code, title_ar, title_ms, title_en)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING id;

-- name: CreateRule :one
INSERT INTO grammar.rules (topic_id, language_code, position, title, body) VALUES ($1, $2, $3, $4, $5) RETURNING id;

-- name: ListRules :many
SELECT * FROM grammar.rules WHERE topic_id = $1 AND language_code = $2 ORDER BY position, id;

-- name: LinkEntryRule :exec
INSERT INTO grammar.entry_rules (entry_id, rule_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: CreateAnalysis :one
INSERT INTO grammar.analyses (sentence) VALUES ($1) RETURNING id;

-- name: AddAnalysisToken :exec
INSERT INTO grammar.analysis_tokens (analysis_id, position, token, irab, explanation, entry_id, rule_id)
VALUES ($1, $2, $3, $4, $5, $6, $7);

-- name: ListAnalysisTokens :many
SELECT * FROM grammar.analysis_tokens WHERE analysis_id = $1 ORDER BY position;

-- name: CreateRelation :exec
INSERT INTO semantics.relations (from_entry_id, to_entry_id, type_code, note) VALUES ($1, $2, $3, $4)
ON CONFLICT (from_entry_id, to_entry_id, type_code) DO NOTHING;

-- name: ListRelations :many
-- A symmetric relation is stored once and read from both ends.
SELECT r.type_code, CASE WHEN r.from_entry_id = sqlc.arg(entry_id)::bigint THEN r.to_entry_id ELSE r.from_entry_id END::bigint AS other_id
FROM semantics.relations r
JOIN language.relation_types t ON t.code = r.type_code
WHERE r.from_entry_id = sqlc.arg(entry_id)::bigint OR (t.is_symmetric AND r.to_entry_id = sqlc.arg(entry_id)::bigint)
ORDER BY r.type_code, 2;

-- name: CreateDomain :one
INSERT INTO semantics.domains (parent_id, code, name_ms, name_en, name_ar) VALUES ($1, $2, $3, $4, $5) RETURNING id;

-- name: AddEntryDomain :exec
INSERT INTO semantics.entry_domains (entry_id, domain_id) VALUES ($1, $2) ON CONFLICT DO NOTHING;

-- name: ListDomainEntries :many
SELECT entry_id FROM semantics.entry_domains WHERE domain_id = $1 ORDER BY entry_id;

-- name: CreateEmbeddingModel :one
INSERT INTO assistant.embedding_models (provider, name, dimensions) VALUES ($1, $2, $3) RETURNING id;

-- name: SetEmbedding :exec
INSERT INTO assistant.embeddings (model_id, entry_id, content, content_hash, embedding)
VALUES (sqlc.arg(model_id), sqlc.arg(entry_id), sqlc.arg(content), sqlc.arg(content_hash),
        ARRAY(SELECT v::real FROM jsonb_array_elements_text(sqlc.arg(embedding)::jsonb) AS v))
ON CONFLICT (model_id, entry_id, sense_id)
DO UPDATE SET content = excluded.content, content_hash = excluded.content_hash, embedding = excluded.embedding;

-- name: NearestEntries :many
-- An exact scan: fine for tests and small sets. Add a pgvector index before searching the whole dictionary this way.
SELECT e.entry_id,
       assistant.cosine_similarity(e.embedding, ARRAY(SELECT v::real FROM jsonb_array_elements_text(sqlc.arg(embedding)::jsonb) AS v))::double precision AS similarity
FROM assistant.embeddings e
WHERE e.model_id = sqlc.arg(model_id)
ORDER BY 2 DESC, 1
LIMIT sqlc.arg(most);
