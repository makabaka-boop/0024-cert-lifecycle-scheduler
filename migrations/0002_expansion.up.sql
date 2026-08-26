-- 0002_expansion.up.sql
-- First business expansion: renewal policies, scheduler jobs, notifications,
-- audit replay indexes, and operator API keys.

CREATE TABLE IF NOT EXISTS renewal_policy (
    id            TEXT PRIMARY KEY,
    scope_type    TEXT NOT NULL,
    scope_value   TEXT NOT NULL,
    lead_days     INT  NOT NULL,
    strategy      TEXT NOT NULL,
    rotation_rule TEXT,
    created_at    TIMESTAMPTZ NOT NULL,
    updated_at    TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_policy_scope ON renewal_policy(scope_type, scope_value);

CREATE TABLE IF NOT EXISTS job (
    id          TEXT PRIMARY KEY,
    kind        TEXT NOT NULL,
    status      TEXT NOT NULL,
    claimed_by  TEXT NOT NULL,
    lock_until  TIMESTAMPTZ NOT NULL,
    last_run_at TIMESTAMPTZ,
    last_error  TEXT,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_job_kind_lock ON job(kind, lock_until);

CREATE TABLE IF NOT EXISTS notification (
    id             TEXT PRIMARY KEY,
    certificate_id TEXT NOT NULL REFERENCES certificate(id),
    plan_id        TEXT,
    channel        TEXT NOT NULL,
    recipient      TEXT NOT NULL,
    payload        TEXT NOT NULL,
    status         TEXT NOT NULL,
    attempts       INT  NOT NULL,
    last_error     TEXT,
    created_at     TIMESTAMPTZ NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_notification_status ON notification(status, updated_at);

CREATE TABLE IF NOT EXISTS api_key (
    id         TEXT PRIMARY KEY,
    name       TEXT NOT NULL,
    key_hash   TEXT NOT NULL UNIQUE,
    operator   TEXT NOT NULL,
    enabled    BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ NOT NULL
);
