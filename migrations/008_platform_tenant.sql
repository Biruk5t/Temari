-- 008_platform_tenant.sql
--
-- Backs internal/platform/tenant per docs/ARCHITECTURE_V4_REPLAN.md §7/§10:
-- "remaining: Tenant service (subscriptions/module-enablement tables)".
-- iam.schools stays the tenant identity record and is NOT touched here -
-- these tables extend it (Directive v4.0 language: "school = tenant that
-- also has a subscription/license/module-enablement record").
--
-- Lives in its own `platform` schema (matching the internal/platform/...
-- package layout from the re-plan) rather than `iam`, since ownership is
-- platform/tenant, not platform/identity - same module-owns-its-schema
-- convention as every other schema in this system (Technical Documentation
-- §7.1 / migration 001).

CREATE SCHEMA IF NOT EXISTS platform;

CREATE TABLE platform.subscriptions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id   UUID NOT NULL REFERENCES iam.schools(id),
    plan_code   VARCHAR NOT NULL,                    -- e.g. 'free', 'pilot', 'standard'
    status      VARCHAR NOT NULL DEFAULT 'trial',     -- trial, active, suspended, cancelled
    starts_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    ends_at     TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK (status IN ('trial', 'active', 'suspended', 'cancelled'))
);

COMMENT ON TABLE platform.subscriptions IS
    'A school can accumulate history here (renewals, plan changes) - "the '
    'current subscription" is resolved in application code as the newest '
    'row by starts_at, not enforced as a single-row-per-school constraint, '
    'since Super Admin Platform (not yet built) will need the history.';

CREATE INDEX idx_subscriptions_school_id ON platform.subscriptions(school_id);
CREATE INDEX idx_subscriptions_school_status ON platform.subscriptions(school_id, status);

ALTER TABLE platform.subscriptions ENABLE ROW LEVEL SECURITY;

-- Same fail-closed pattern as every other RLS policy in this system
-- (migrations 004/005): NULLIF(...) so an unset session variable resolves
-- to zero rows, never an error and never "all rows".
--
-- NOTE for the eventual Super Admin Platform (docs/ARCHITECTURE_V4_REPLAN.md
-- §10, phase 7): Super Admin needs to read/write subscriptions ACROSS
-- schools, which this per-tenant policy deliberately does not allow. That is
-- a real open question (a superuser-bypass connection has the same
-- rejected-tradeoff shape as migration 007's comment - a second, weaker code
-- path around the isolation guarantee) and is intentionally left unresolved
-- here rather than guessed at; flag for explicit design + sign-off when
-- Super Admin Platform is actually scheduled.
CREATE POLICY school_isolation ON platform.subscriptions
    FOR ALL
    TO app_user
    USING (school_id = NULLIF(current_setting('app.current_school_id', true), '')::UUID);

CREATE TABLE platform.tenant_modules (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id   UUID NOT NULL REFERENCES iam.schools(id),
    module_code VARCHAR NOT NULL,   -- e.g. 'academic', 'library', 'inventory'
    is_enabled  BOOLEAN NOT NULL DEFAULT true,
    enabled_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    enabled_by  UUID REFERENCES iam.users(id),
    UNIQUE (school_id, module_code)
);

CREATE INDEX idx_tenant_modules_school_id ON platform.tenant_modules(school_id);

ALTER TABLE platform.tenant_modules ENABLE ROW LEVEL SECURITY;

CREATE POLICY school_isolation ON platform.tenant_modules
    FOR ALL
    TO app_user
    USING (school_id = NULLIF(current_setting('app.current_school_id', true), '')::UUID);

GRANT USAGE ON SCHEMA platform TO app_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA platform TO app_user;
ALTER DEFAULT PRIVILEGES IN SCHEMA platform
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO app_user;

-- Deliberately NOT seeded here. No row in platform.subscriptions means "no
-- subscription record yet" for a school - internal/platform/tenant treats
-- that as non-fatal (IsModuleEnabled defaults open, GetActiveSubscription
-- returns ErrNotFound) precisely so this migration cannot silently lock out
-- every existing school in scripts/test_rls_isolation.sh or any school
-- created before Super Admin Platform exists to issue real subscriptions.
-- See internal/platform/tenant/service.go for the default-open rationale.
