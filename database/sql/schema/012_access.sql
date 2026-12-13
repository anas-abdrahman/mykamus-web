-- One account may hold several roles. identity.users.role stays the main one (it decides who sees the admin pages);
-- these tables add to it.
INSERT INTO access.roles (code, name) VALUES ('expert', 'Expert'), ('editor', 'Editor'), ('moderator', 'Moderator')
ON CONFLICT DO NOTHING;

CREATE TABLE access.user_roles (
    user_id    bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    role_code  text NOT NULL REFERENCES access.roles (code),
    granted_by bigint REFERENCES identity.users (id) ON DELETE SET NULL,
    granted_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, role_code)
);

CREATE TABLE access.permissions (
    code        text PRIMARY KEY,
    description text NOT NULL
);
INSERT INTO access.permissions (code, description) VALUES
    ('content.create', 'Ask, answer, comment and publish'),
    ('group.create', 'Start a group or class'),
    ('course.publish', 'Make and publish courses'),
    ('knowledge.verify', 'Vouch for community content in a field of expertise'),
    ('knowledge.review', 'Accept proposals into the reference knowledge'),
    ('content.moderate', 'Handle reports, remove content and suspend accounts'),
    ('roles.manage', 'Give and take roles');

CREATE TABLE access.role_permissions (
    role_code       text NOT NULL REFERENCES access.roles (code) ON DELETE CASCADE,
    permission_code text NOT NULL REFERENCES access.permissions (code) ON DELETE CASCADE,
    PRIMARY KEY (role_code, permission_code)
);
INSERT INTO access.role_permissions (role_code, permission_code)
SELECT role_code, permission_code FROM (VALUES
    ('learner', 'content.create'), ('learner', 'group.create'),
    ('teacher', 'content.create'), ('teacher', 'group.create'), ('teacher', 'course.publish'),
    ('teacher', 'knowledge.verify'),
    ('expert', 'content.create'), ('expert', 'knowledge.verify'),
    ('editor', 'content.create'), ('editor', 'knowledge.verify'), ('editor', 'knowledge.review'),
    ('moderator', 'content.create'), ('moderator', 'content.moderate')
) AS given (role_code, permission_code);
INSERT INTO access.role_permissions (role_code, permission_code) SELECT 'admin', code FROM access.permissions;

-- The fields an account may vouch in. "general" covers them all.
CREATE TABLE access.user_expertise (
    user_id bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    topic   text NOT NULL CHECK (topic IN ('general', 'lexicon', 'morphology', 'grammar', 'balaghah', 'translation', 'learning')),
    PRIMARY KEY (user_id, topic)
);

-- Keys for apps and the community API. Only a hash is kept, so a copy of the database signs nobody in.
CREATE TABLE identity.api_tokens (
    id           bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      bigint NOT NULL REFERENCES identity.users (id) ON DELETE CASCADE,
    token_hash   text NOT NULL UNIQUE,
    last_used_at timestamptz,
    expires_at   timestamptz NOT NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX api_tokens_user ON identity.api_tokens (user_id);
