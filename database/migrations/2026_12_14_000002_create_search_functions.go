package migrations

import "context"

func createSearchFunctions(ctx context.Context) error {
	if err := createSchema(ctx, "search"); err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public`,
		`CREATE FUNCTION search.normalize_arabic(value text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
    SELECT btrim(regexp_replace(
        translate(regexp_replace(value, '[ً-ٰٟـۖ-ۭ]', '', 'g'), 'أإآٱىئةؤ', 'ااااييهو'),
        '\s+', ' ', 'g'))
$$`,
		`CREATE FUNCTION search.normalize_latin(value text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
    SELECT btrim(regexp_replace(translate(lower(value), '''`+"`"+`’‘´', ''), '\s+', ' ', 'g'))
$$`,
		`CREATE FUNCTION search."normalize"(value text, language_code text) RETURNS text
    LANGUAGE sql IMMUTABLE STRICT PARALLEL SAFE AS $$
    SELECT CASE WHEN split_part(language_code, '-', 1) IN ('ar', 'fa', 'ur') THEN search.normalize_arabic(value)
                ELSE search.normalize_latin(value) END
$$`,
	)
}
