package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/jackc/pgx/v5/stdlib"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/config"
	"certlifecycle/internal/httpapi"
	"certlifecycle/internal/repository/postgres"
	"certlifecycle/internal/scheduler"
	"certlifecycle/internal/service"
	"certlifecycle/internal/validation"
)

func main() {
	cfg := config.Load()

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open db: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("ping db: %v", err)
	}
	if err := runMigrations(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	repo := postgres.New(db)
	validator := validation.New()
	auditor := audit.New(repo)
	svc := service.New(repo, validator, auditor, cfg.DefaultLeadDays)
	server := httpapi.NewServer(svc)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	scanner := scheduler.New(repo, cfg.DefaultLeadDays)
	go scanner.Run(ctx, cfg.ScanInterval)

	notifier := scheduler.NewNotifier(repo)
	go notifier.Run(ctx, cfg.ScanInterval)

	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: httpapi.NewRouter(server)}
	go func() {
		log.Printf("listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server: %v", err)
		}
	}()

	<-ctx.Done()
	_ = srv.Shutdown(context.Background())
}

// runMigrations applies the initial schema. For the core version we embed the
// SQL inline; a full migration runner is deferred to the expansion phase.
func runMigrations(db *sql.DB) error {
	const schema = `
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
`
	_, err := db.Exec(schema)
	return err
}
