-- 001_init_schemas.sql
-- Creates one PostgreSQL schema per internal module, per Technical Documentation §7.1.
-- Each module will later connect with its own least-privilege DB role (see 004_module_roles.sql).

CREATE SCHEMA IF NOT EXISTS iam;
CREATE SCHEMA IF NOT EXISTS academic;
CREATE SCHEMA IF NOT EXISTS finance;
CREATE SCHEMA IF NOT EXISTS ledger;
CREATE SCHEMA IF NOT EXISTS notifications;

-- Required for gen_random_uuid() used throughout (ledger.entries, payment_events, etc.)
CREATE EXTENSION IF NOT EXISTS pgcrypto;
