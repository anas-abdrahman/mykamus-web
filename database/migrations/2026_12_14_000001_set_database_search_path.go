package migrations

import "context"

func setDatabaseSearchPath(ctx context.Context) error {
	return runStatements(ctx,
		`DO $$
BEGIN
    EXECUTE format('ALTER DATABASE %I SET search_path = public, language, identity, access, lexicon, translation, '
        'semantics, morphology, corpus, knowledge, assistant, community, learning, progress, moderation, search',
        current_database());
END
$$`,
	)
}
