-- 004_app_user_role.sql
--
-- IMPORTANT: PostgreSQL RLS policies do not apply to table owners or superusers
-- by default. The Go monolith must NEVER connect as the migration/owner role in
-- production - it connects as this low-privilege role, which is the role every
-- RLS policy in this system is written "TO app_user" for.
--
-- Local/dev password only. Production secrets are injected via environment
-- variables at deploy time (Technical Documentation §12.6), never committed.

DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_catalog.pg_roles WHERE rolname = 'app_user') THEN
        CREATE ROLE app_user LOGIN PASSWORD 'dev_only_change_me';
    END IF;
END
$$;

GRANT USAGE ON SCHEMA iam, academic, finance, ledger, notifications TO app_user;

-- Broad grants for now (Phase 1, single app_user for the whole monolith).
-- Tech Doc §5.4 describes an eventual per-module DB user; deferred until modules
-- are actually extracted in Phase 2 (see docs/adrs/0001-single-app-user-phase1.md).
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA
    iam, academic, finance, ledger, notifications TO app_user;

ALTER DEFAULT PRIVILEGES IN SCHEMA iam, academic, finance, ledger, notifications
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO app_user;
