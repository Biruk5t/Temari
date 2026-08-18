-- 003_rls_verification_probe.sql
--
-- Purpose: a minimal, disposable table used ONLY to prove tenant isolation works
-- before any real business table (students, invoices, etc.) is built on top of the
-- same pattern. This is the CI check described in Technical Documentation §14.2:
-- "Login as school A, attempt to query school B's data - must return empty or 403."
--
-- This is NOT the students/invoices schema (that's Phase 3 / Phase 5 per the
-- Strategic Implementation Plan). It lives in its own schema so it's obviously
-- scaffolding and easy to drop later without touching real module schemas.

CREATE SCHEMA IF NOT EXISTS _rls_verification;

CREATE TABLE _rls_verification.probe (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id   UUID NOT NULL,
    note        TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

ALTER TABLE _rls_verification.probe ENABLE ROW LEVEL SECURITY;

-- Matches the exact policy pattern used throughout Technical Documentation §7.1/§12.3:
-- NULLIF(...) so that a missing/unset session variable resolves to no rows (fail closed),
-- not an error and not "all rows".
CREATE POLICY school_isolation ON _rls_verification.probe
    FOR ALL
    TO app_user
    USING (school_id = NULLIF(current_setting('app.current_school_id', true), '')::UUID);

GRANT USAGE ON SCHEMA _rls_verification TO app_user;
GRANT SELECT, INSERT, UPDATE, DELETE ON _rls_verification.probe TO app_user;
