-- There are two kinds of account: admin and user (stored as 'learner'). Accounts that were 'teacher' become users. No
-- verification permission is given to them; that is decided apart. Rows in access.roles, access.role_permissions and
-- access.user_roles are kept as history: a 'teacher' grant no longer counts (see the UserPermissions query).
INSERT INTO moderation.audit_log (actor_id, action, subject_type, subject_id, details)
SELECT 0, 'account.role_changed', 'user', id, '{"from": "teacher", "to": "learner", "by": "migration 024"}'
FROM identity.users WHERE role = 'teacher';

UPDATE identity.users SET role = 'learner', updated_at = now() WHERE role = 'teacher';
