-- 002_iam_schools.sql
-- The tenant root. Every RLS-protected table in every schema carries a school_id
-- that (eventually, via FK or app-level constraint) traces back to iam.schools.
-- Matches the ERD in Technical Documentation §6.1.

CREATE TABLE iam.schools (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        VARCHAR NOT NULL,
    code        VARCHAR UNIQUE NOT NULL,
    type        VARCHAR,
    address     VARCHAR,
    phone       VARCHAR,
    email       VARCHAR,
    is_active   BOOLEAN NOT NULL DEFAULT true,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

COMMENT ON TABLE iam.schools IS
    'Tenant root table. school_id in every other schema references this table (logically; '
    'cross-schema FKs are avoided by convention per module-owns-its-schema design, Tech Doc §5.4).';
