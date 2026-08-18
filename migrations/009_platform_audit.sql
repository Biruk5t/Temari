-- 009_platform_audit.sql
--
-- Backs internal/platform/audit - the conventional structured audit log
-- recommended in docs/ARCHITECTURE_V4_REPLAN.md §5 as a replacement for the
-- hash-chained Integrity Ledger (internal/ledger), now that Finance is
-- manual-only and there is no automated financial mutation stream for a
-- hash chain to protect.
--
-- IMPORTANT: this is still PENDING FOUNDER SIGN-OFF per §5 / the "Summary of
-- decisions needing your explicit sign-off" list in the re-plan. Building it
-- now is low-risk either way - the re-plan itself says the hash-chain design
-- "costs nothing to keep on the shelf" if the decision comes back the other
-- way, and internal/ledger is left untouched (not deleted, not migrated
-- away from) precisely so that choice is still open. Flag this table to the
-- founder before treating it as the permanent audit story.
--
-- Same "who did what, to what, when" shape as §5 describes. No hash-chain /
-- tamper-evidence machinery - written synchronously in the same transaction
-- as the mutation (or action) it records, same transactional-safety
-- property, without the per-school advisory locks / anchoring jobs /
-- verification tripwire the hash-chain design would have needed.

CREATE TABLE platform.audit_log (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    school_id     UUID NOT NULL REFERENCES iam.schools(id),
    actor_user_id UUID REFERENCES iam.users(id),   -- NULL when the actor isn't known/authenticated yet (e.g. a failed login)
    action        VARCHAR NOT NULL,                -- e.g. 'auth.login.success', 'auth.login.failed'
    entity_type   VARCHAR,                         -- e.g. 'user' - nullable, some actions aren't about a single entity
    entity_id     VARCHAR,
    before_state  JSONB,                           -- nullable - only meaningful for mutations, not events like login
    after_state   JSONB,
    ip_address    VARCHAR,
    user_agent    VARCHAR,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE platform.audit_log IS
    'Append-only by application convention (no UPDATE/DELETE grants issued '
    'beyond what ALTER DEFAULT PRIVILEGES already broadly grants app_user '
    'in this phase - see migration 003''s note on that being revisited when '
    'modules get least-privilege DB roles). Nothing in this schema should '
    'ever update or delete an existing audit_log row.';

CREATE INDEX idx_audit_log_school_created ON platform.audit_log(school_id, created_at DESC);
CREATE INDEX idx_audit_log_school_actor ON platform.audit_log(school_id, actor_user_id);
CREATE INDEX idx_audit_log_school_action ON platform.audit_log(school_id, action);

ALTER TABLE platform.audit_log ENABLE ROW LEVEL SECURITY;

CREATE POLICY school_isolation ON platform.audit_log
    FOR ALL
    TO app_user
    USING (school_id = NULLIF(current_setting('app.current_school_id', true), '')::UUID);

GRANT SELECT, INSERT, UPDATE, DELETE ON platform.audit_log TO app_user;
