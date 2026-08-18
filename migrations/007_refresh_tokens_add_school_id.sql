-- 007_refresh_tokens_add_school_id.sql
--
-- DEVIATION from the literal ERD in Technical Documentation §6.1, which
-- shows iam.refresh_tokens without a school_id column. Documented here
-- rather than made silently, per the project's Decision Tracking rule.
--
-- Problem: the refresh flow presents only an opaque token (its hash maps
-- to a user_id in iam.refresh_tokens). To then look up that user in
-- iam.users, we need app.current_school_id already set - but iam.users is
-- RLS-protected BY school_id, and refresh_tokens (as originally drawn)
-- doesn't carry it. The app connects only as the non-superuser app_user
-- (ADR 0001) and must never bypass RLS to resolve this - that would defeat
-- the isolation guarantee for the one flow that most needs it (issuing new
-- credentials).
--
-- Fix: denormalize school_id onto refresh_tokens at issuance time, when
-- tenant context is already known from a successful login. The refresh
-- flow becomes: hash the presented token -> look up (user_id, school_id)
-- from refresh_tokens (no RLS needed here, no PII in this table beyond a
-- hash) -> open a NEW tenant-scoped transaction with that school_id ->
-- verify the user is still active in iam.users.
--
-- Alternative considered and rejected: querying iam.users via a
-- superuser/bypass-RLS connection for this one lookup. Rejected because it
-- introduces a second, weaker code path around the system's core security
-- guarantee, for the sake of matching a diagram exactly.

ALTER TABLE iam.refresh_tokens
    ADD COLUMN school_id UUID NOT NULL REFERENCES iam.schools(id);

CREATE INDEX idx_refresh_tokens_school_id ON iam.refresh_tokens(school_id);
