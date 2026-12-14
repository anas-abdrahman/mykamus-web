-- Which Google sign-in (as Firebase names it) belongs to which of our accounts.
CREATE TABLE community.identities (
    subject    text PRIMARY KEY,
    user_id    bigint NOT NULL UNIQUE REFERENCES identity.users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now()
);
