-- Saying that a row of linguistic analysis was checked, or is wrong. A source says what it was checked against.

-- name: ReviewRoot :execrows
UPDATE morphology.roots SET review_status = sqlc.arg(status)::text, source_id = sqlc.narg(source_id),
    verified_by = sqlc.arg(reviewer)::bigint, verified_at = now()
WHERE id = sqlc.arg(id)::bigint;

-- name: ReviewPattern :execrows
UPDATE morphology.patterns SET review_status = sqlc.arg(status)::text, source_id = sqlc.narg(source_id),
    verified_by = sqlc.arg(reviewer)::bigint, verified_at = now()
WHERE id = sqlc.arg(id)::bigint;

-- name: ReviewEntryMorphology :execrows
UPDATE morphology.entry_morphology SET review_status = sqlc.arg(status)::text, source_id = sqlc.narg(source_id),
    verified_by = sqlc.arg(reviewer)::bigint, verified_at = now()
WHERE entry_id = sqlc.arg(id)::bigint;

-- name: ReviewConjugation :execrows
UPDATE morphology.conjugations SET review_status = sqlc.arg(status)::text, source_id = sqlc.narg(source_id),
    verified_by = sqlc.arg(reviewer)::bigint, verified_at = now()
WHERE id = sqlc.arg(id)::bigint;

-- name: ReviewRule :execrows
UPDATE grammar.rules SET review_status = sqlc.arg(status)::text, source_id = sqlc.narg(source_id),
    verified_by = sqlc.arg(reviewer)::bigint, verified_at = now()
WHERE id = sqlc.arg(id)::bigint;

-- name: ReviewAnalysis :execrows
UPDATE grammar.analyses SET review_status = sqlc.arg(status)::text, source_id = sqlc.narg(source_id),
    verified_by = sqlc.arg(reviewer)::bigint, verified_at = now()
WHERE id = sqlc.arg(id)::bigint;

-- name: ReviewRelation :execrows
UPDATE semantics.relations SET review_status = sqlc.arg(status)::text, source_id = sqlc.narg(source_id),
    verified_by = sqlc.arg(reviewer)::bigint, verified_at = now()
WHERE id = sqlc.arg(id)::bigint;

-- name: ReviewExample :execrows
UPDATE corpus.examples SET review_status = sqlc.arg(status)::text, source_id = sqlc.narg(source_id),
    verified_by = sqlc.arg(reviewer)::bigint, verified_at = now()
WHERE id = sqlc.arg(id)::bigint;
