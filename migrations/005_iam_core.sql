-- 005_iam_core.sql
-- Core IAM tables per Technical Documentation §6.1 ERD.
--
-- Notes on tenant scoping (deliberate, matches the ERD exactly):
--   - iam.users, iam.user_roles carry school_id -> RLS-protected.
--   - iam.roles, iam.permissions, iam.role_permissions do NOT carry
--     school_id in the ERD - they are a system-wide catalog (e.g. "teacher"
--     is the same role definition everywhere). What's school-specific is
--     WHICH users have WHICH roles at WHICH school (iam.user_roles).
--   - iam.refresh_tokens is scoped by user_id, not school_id directly, per
--     the ERD; access is enforced at the application layer (a refresh
--     request must present a token that hashes to a row owned by the
--     authenticated user_id).

CREATE TABLE iam.roles (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR NOT NULL,
    code        VARCHAR UNIQUE NOT NULL,   -- e.g. 'admin', 'bursar', 'teacher', 'parent'
    description TEXT,
    is_system   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE iam.permissions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    module      VARCHAR NOT NULL,   -- e.g. 'attendance', 'grades', 'finance'
    action      VARCHAR NOT NULL,   -- e.g. 'write', 'read'
    resource    VARCHAR,
    description TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (module, action, resource)
);

CREATE TABLE iam.role_permissions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    role_id       UUID NOT NULL REFERENCES iam.roles(id) ON DELETE CASCADE,
    permission_id UUID NOT NULL REFERENCES iam.permissions(id) ON DELETE CASCADE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (role_id, permission_id)
);

CREATE TABLE iam.users (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id     UUID NOT NULL REFERENCES iam.schools(id),
    first_name    VARCHAR NOT NULL,
    last_name     VARCHAR NOT NULL,
    email         VARCHAR,
    phone         VARCHAR NOT NULL,
    password_hash VARCHAR NOT NULL,
    status        VARCHAR NOT NULL DEFAULT 'active', -- active, suspended, invited
    last_login_at TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (school_id, phone)
);

ALTER TABLE iam.users ENABLE ROW LEVEL SECURITY;
CREATE POLICY school_isolation ON iam.users
    FOR ALL
    TO app_user
    USING (school_id = NULLIF(current_setting('app.current_school_id', true), '')::UUID);

CREATE TABLE iam.user_roles (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES iam.users(id) ON DELETE CASCADE,
    role_id     UUID NOT NULL REFERENCES iam.roles(id),
    school_id   UUID NOT NULL REFERENCES iam.schools(id),
    is_active   BOOLEAN NOT NULL DEFAULT true,
    assigned_by UUID REFERENCES iam.users(id),
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, role_id, school_id)
);

ALTER TABLE iam.user_roles ENABLE ROW LEVEL SECURITY;
CREATE POLICY school_isolation ON iam.user_roles
    FOR ALL
    TO app_user
    USING (school_id = NULLIF(current_setting('app.current_school_id', true), '')::UUID);

-- Refresh tokens: only the HASH is stored, never the raw token (Technical
-- Documentation §6.1: "Short-lived access tokens (24h) with a refresh token
-- (7d) stored server-side"). No school_id column per the ERD - ownership is
-- via user_id; the login/refresh flow always knows school_id from the JWT
-- claims already, so this table doesn't need its own copy.
CREATE TABLE iam.refresh_tokens (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id     UUID NOT NULL REFERENCES iam.users(id) ON DELETE CASCADE,
    token_hash  VARCHAR UNIQUE NOT NULL,
    expires_at  TIMESTAMPTZ NOT NULL,
    revoked_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    ip_address  VARCHAR,
    user_agent  VARCHAR
);

CREATE INDEX idx_refresh_tokens_user_id ON iam.refresh_tokens(user_id);
