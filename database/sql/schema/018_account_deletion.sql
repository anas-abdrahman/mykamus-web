-- A deleted account keeps its row, emptied of everything that says who it was, so that what others rely on (answers,
-- reviews, reports, the audit log) keeps an author. See modules/community/access for what is erased.
ALTER TABLE identity.users ADD COLUMN anonymised_at timestamptz;
