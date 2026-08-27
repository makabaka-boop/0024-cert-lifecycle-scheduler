package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"certlifecycle/internal/domain"
)

// ErrNotFound is returned when an entity is not found.
var ErrNotFound = errors.New("not found")

// ErrConflict is returned on state conflicts or concurrent updates.
var ErrConflict = fmt.Errorf("conflict: %w", ErrNotFound)

// Filter holds list query filters.
type Page struct {
	Page     int
	PageSize int
}

// Store is the persistence interface used by services.
type Store interface {
	// Domains
	CreateDomain(ctx context.Context, d *domain.Domain) error
	GetDomainByID(ctx context.Context, id string) (*domain.Domain, error)
	GetDomainByName(ctx context.Context, name string) (*domain.Domain, error)
	ListDomains(ctx context.Context, p Page) ([]*domain.Domain, error)

	// Requests
	CreateRequest(ctx context.Context, r *domain.CertificateRequest) error
	GetRequestByID(ctx context.Context, id string) (*domain.CertificateRequest, error)
	GetRequestByIdempotencyKey(ctx context.Context, key string) (*domain.CertificateRequest, error)
	UpdateRequestStatus(ctx context.Context, id string, status domain.RequestStatus, rejectReason string) error

	// Certificates
	CreateCertificate(ctx context.Context, c *domain.Certificate) error
	GetCertificateByID(ctx context.Context, id string) (*domain.Certificate, error)
	GetCertificateByRequestID(ctx context.Context, requestID string) (*domain.Certificate, error)
	ListCertificates(ctx context.Context, status domain.CertStatus, domainID string, p Page) ([]*domain.Certificate, error)
	ListExpiring(ctx context.Context, before time.Time, statuses []domain.CertStatus) ([]*domain.Certificate, error)
	UpdateCertificateStatus(ctx context.Context, id string, from, to domain.CertStatus) error
	RevokeCertificate(ctx context.Context, c *domain.Certificate) error

	// Events
	AppendEvent(ctx context.Context, e *domain.LifecycleEvent) error
	ListEvents(ctx context.Context, certID string, p Page) ([]*domain.LifecycleEvent, error)

	// Audit
	AppendAudit(ctx context.Context, a *domain.AuditLog) error

	// Renewal plans
	CreateRenewalPlan(ctx context.Context, rp *domain.RenewalPlan) error
	GetRenewalPlanByCertID(ctx context.Context, certID string) (*domain.RenewalPlan, error)
	ListPendingPlans(ctx context.Context) ([]*domain.RenewalPlan, error)
	UpdatePlanStatus(ctx context.Context, planID string, status domain.PlanStatus, remindedAt time.Time) error

	// Renewal policies
	CreatePolicy(ctx context.Context, p *domain.RenewalPolicy) error
	GetPolicy(ctx context.Context, id string) (*domain.RenewalPolicy, error)
	ListPolicies(ctx context.Context) ([]*domain.RenewalPolicy, error)
	UpdatePolicy(ctx context.Context, p *domain.RenewalPolicy) error
	DeletePolicy(ctx context.Context, id string) error

	// Jobs
	CreateJob(ctx context.Context, j *domain.Job) error
	ClaimJob(ctx context.Context, kind domain.JobKind, claimedBy string, lockUntil time.Time) (*domain.Job, error)
	CompleteJob(ctx context.Context, id string, errMsg string) error

	// Notifications
	CreateNotification(ctx context.Context, n *domain.Notification) error
	ListPendingNotifications(ctx context.Context, limit int) ([]*domain.Notification, error)
	UpdateNotification(ctx context.Context, n *domain.Notification) error

	// API keys
	CreateAPIKey(ctx context.Context, k *domain.APIKey) error
	GetAPIKeyByHash(ctx context.Context, hash string) (*domain.APIKey, error)
	HasAPIKeys(ctx context.Context) (bool, error)

	// Certificate import
	CreateCertificateFromImport(ctx context.Context, c *domain.Certificate, req *domain.CertificateRequest) error

	// Revoked certificate aggregation (CRL export)
	ListRevokedCertificates(ctx context.Context) ([]*domain.Certificate, error)

	// Audit replay
	ListAudit(ctx context.Context, q AuditQuery) ([]*domain.AuditLog, error)

	// Stats aggregation
	StatsByTeam(ctx context.Context) ([]TeamStat, error)
	StatsByStatus(ctx context.Context) ([]StatusStat, error)
	StatsByWindow(ctx context.Context) ([]WindowStat, error)

	// Transaction support for multi-step commits.
	WithTx(ctx context.Context, fn func(tx Tx) error) error
}

// AuditQuery filters audit-log replay by entity, action, time range and page.
type AuditQuery struct {
	EntityType string
	EntityID   string
	Action     string
	From       time.Time
	To         time.Time
	Page       Page
}

// TeamStat aggregates certificates per owning team.
type TeamStat struct {
	Team     string `json:"team"`
	Total    int    `json:"total"`
	Active   int    `json:"active"`
	Expiring int    `json:"expiring"`
	Revoked  int    `json:"revoked"`
	Expired  int    `json:"expired"`
}

// StatusStat aggregates certificate counts per status.
type StatusStat struct {
	Status string `json:"status"`
	Count  int    `json:"count"`
}

// WindowStat aggregates certificates per expiry window bucket.
type WindowStat struct {
	Window string `json:"window"`
	Count  int    `json:"count"`
}

// Tx is a transactional view of the store.
type Tx interface {
	Store
	Commit() error
	Rollback() error
}
