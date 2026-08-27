-- 0001_initial.up.sql
CREATE TABLE IF NOT EXISTS domain (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL UNIQUE,
    owner_team  TEXT NOT NULL,
    description TEXT,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS certificate_request (
    id              TEXT PRIMARY KEY,
    domain_id       TEXT NOT NULL REFERENCES domain(id),
    common_name     TEXT NOT NULL,
    san             TEXT[],
    validity_days   INT  NOT NULL,
    csr_pem         TEXT NOT NULL,
    status          TEXT NOT NULL,
    reject_reason   TEXT,
    idempotency_key TEXT,
    requested_by    TEXT,
    created_at      TIMESTAMPTZ NOT NULL,
    updated_at      TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_certreq_idem ON certificate_request(idempotency_key);

CREATE TABLE IF NOT EXISTS certificate (
    id                TEXT PRIMARY KEY,
    request_id        TEXT NOT NULL UNIQUE REFERENCES certificate_request(id),
    domain_id         TEXT NOT NULL REFERENCES domain(id),
    serial_number     TEXT NOT NULL UNIQUE,
    fingerprint_sha256 TEXT NOT NULL,
    subject           TEXT NOT NULL,
    san               TEXT[],
    issuer_cn         TEXT NOT NULL,
    not_before        TIMESTAMPTZ NOT NULL,
    not_after         TIMESTAMPTZ NOT NULL,
    status            TEXT NOT NULL,
    revoke_reason     TEXT,
    revoked_at        TIMESTAMPTZ,
    created_at        TIMESTAMPTZ NOT NULL,
    updated_at        TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_cert_notafter_status ON certificate(not_after, status);

CREATE TABLE IF NOT EXISTS lifecycle_event (
    id             TEXT PRIMARY KEY,
    certificate_id TEXT NOT NULL REFERENCES certificate(id),
    from_status    TEXT NOT NULL,
    to_status      TEXT NOT NULL,
    event_type     TEXT NOT NULL,
    reason         TEXT,
    actor          TEXT,
    occurred_at    TIMESTAMPTZ NOT NULL,
    metadata       JSONB
);
CREATE INDEX IF NOT EXISTS idx_event_cert ON lifecycle_event(certificate_id, occurred_at);

CREATE TABLE IF NOT EXISTS audit_log (
    id          TEXT PRIMARY KEY,
    entity_type TEXT NOT NULL,
    entity_id   TEXT NOT NULL,
    action      TEXT NOT NULL,
    operator    TEXT,
    before      JSONB,
    after       JSONB,
    request_id  TEXT,
    created_at  TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_audit_entity ON audit_log(entity_type, entity_id, created_at);

CREATE TABLE IF NOT EXISTS renewal_plan (
    id               TEXT PRIMARY KEY,
    certificate_id   TEXT NOT NULL REFERENCES certificate(id),
    window_start     TIMESTAMPTZ NOT NULL,
    due_at           TIMESTAMPTZ NOT NULL,
    status           TEXT NOT NULL,
    strategy         TEXT NOT NULL,
    rotation_reason  TEXT,
    last_reminded_at TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL,
    updated_at       TIMESTAMPTZ NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_plan_cert ON renewal_plan(certificate_id);
