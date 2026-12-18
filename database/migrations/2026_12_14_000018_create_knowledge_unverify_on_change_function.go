package migrations

import "context"

func createKnowledgeUnverifyOnChangeFunction(ctx context.Context) error {
	if err := createSchema(ctx, "knowledge"); err != nil {
		return err
	}

	return runStatements(ctx,
		`CREATE FUNCTION knowledge.unverify_on_change() RETURNS trigger
    LANGUAGE plpgsql AS $$
DECLARE
    review text[] := ARRAY['review_status', 'verified_by', 'verified_at', 'normalized'];
BEGIN
    IF to_jsonb(NEW) - review IS DISTINCT FROM to_jsonb(OLD) - review THEN
        NEW.review_status := 'unverified';
        NEW.verified_by := NULL;
        NEW.verified_at := NULL;
    END IF;
    RETURN NEW;
END
$$`,
	)
}
