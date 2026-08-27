package service

import (
	"context"
	"testing"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// memStore is a minimal in-memory repository for service tests.
type memStore struct {
	domains       map[string]*domain.Domain
	reqs          map[string]*domain.CertificateRequest
	certs         map[string]*domain.Certificate
	events        map[string][]*domain.LifecycleEvent
	audits        []*domain.AuditLog
	plans         map[string]*domain.RenewalPlan
	policies      map[string]*domain.RenewalPolicy
	jobs          map[string]*domain.Job
	notifications map[string]*domain.Notification
	apiKeys       map[string]*domain.APIKey
}

func newMemStore() *memStore {
	return &memStore{
		domains:       map[string]*domain.Domain{},
		reqs:          map[string]*domain.CertificateRequest{},
		certs:         map[string]*domain.Certificate{},
		events:        map[string][]*domain.LifecycleEvent{},
		plans:         map[string]*domain.RenewalPlan{},
		policies:      map[string]*domain.RenewalPolicy{},
		jobs:          map[string]*domain.Job{},
		notifications: map[string]*domain.Notification{},
		apiKeys:       map[string]*domain.APIKey{},
	}
}

func (m *memStore) CreateDomain(ctx context.Context, d *domain.Domain) error {
	m.domains[d.ID] = d
	return nil
}
func (m *memStore) GetDomainByID(ctx context.Context, id string) (*domain.Domain, error) {
	if d, ok := m.domains[id]; ok {
		return d, nil
	}
	return nil, repository.ErrNotFound
}
func (m *memStore) GetDomainByName(ctx context.Context, name string) (*domain.Domain, error) {
	for _, d := range m.domains {
		if d.Name == name {
			return d, nil
		}
	}
	return nil, repository.ErrNotFound
}
func (m *memStore) ListDomains(ctx context.Context, p repository.Page) ([]*domain.Domain, error) {
	return nil, nil
}
func (m *memStore) CreateRequest(ctx context.Context, r *domain.CertificateRequest) error {
	m.reqs[r.ID] = r
	return nil
}
func (m *memStore) GetRequestByID(ctx context.Context, id string) (*domain.CertificateRequest, error) {
	if r, ok := m.reqs[id]; ok {
		return r, nil
	}
	return nil, repository.ErrNotFound
}
func (m *memStore) GetRequestByIdempotencyKey(ctx context.Context, key string) (*domain.CertificateRequest, error) {
	for _, r := range m.reqs {
		if r.IdempotencyKey == key {
			return r, nil
		}
	}
	return nil, repository.ErrNotFound
}
func (m *memStore) UpdateRequestStatus(ctx context.Context, id string, s domain.RequestStatus, rr string) error {
	if r, ok := m.reqs[id]; ok {
		r.Status = s
		r.RejectReason = rr
	}
	return nil
}
func (m *memStore) CreateCertificate(ctx context.Context, c *domain.Certificate) error {
	m.certs[c.ID] = c
	return nil
}
func (m *memStore) GetCertificateByID(ctx context.Context, id string) (*domain.Certificate, error) {
	if c, ok := m.certs[id]; ok {
		return c, nil
	}
	return nil, repository.ErrNotFound
}
func (m *memStore) GetCertificateByRequestID(ctx context.Context, requestID string) (*domain.Certificate, error) {
	for _, c := range m.certs {
		if c.RequestID == requestID {
			return c, nil
		}
	}
	return nil, repository.ErrNotFound
}
func (m *memStore) ListCertificates(ctx context.Context, s domain.CertStatus, did string, p repository.Page) ([]*domain.Certificate, error) {
	return nil, nil
}
func (m *memStore) ListExpiring(ctx context.Context, before time.Time, statuses []domain.CertStatus) ([]*domain.Certificate, error) {
	return nil, nil
}
func (m *memStore) UpdateCertificateStatus(ctx context.Context, id string, from, to domain.CertStatus) error {
	if c, ok := m.certs[id]; ok && c.Status == from {
		c.Status = to
		return nil
	}
	return repository.ErrConflict
}
func (m *memStore) RevokeCertificate(ctx context.Context, c *domain.Certificate) error {
	cur := m.certs[c.ID]
	cur.Status = c.Status
	cur.RevokeReason = c.RevokeReason
	cur.RevokedAt = c.RevokedAt
	return nil
}
func (m *memStore) AppendEvent(ctx context.Context, e *domain.LifecycleEvent) error {
	m.events[e.CertificateID] = append(m.events[e.CertificateID], e)
	return nil
}
func (m *memStore) ListEvents(ctx context.Context, certID string, p repository.Page) ([]*domain.LifecycleEvent, error) {
	return m.events[certID], nil
}
func (m *memStore) AppendAudit(ctx context.Context, a *domain.AuditLog) error {
	m.audits = append(m.audits, a)
	return nil
}
func (m *memStore) CreateRenewalPlan(ctx context.Context, rp *domain.RenewalPlan) error {
	m.plans[rp.CertificateID] = rp
	return nil
}
func (m *memStore) GetRenewalPlanByCertID(ctx context.Context, certID string) (*domain.RenewalPlan, error) {
	if rp, ok := m.plans[certID]; ok {
		return rp, nil
	}
	return nil, repository.ErrNotFound
}
func (m *memStore) WithTx(ctx context.Context, fn func(repository.Tx) error) error { return fn(m) }
func (m *memStore) Commit() error                                                  { return nil }
func (m *memStore) Rollback() error                                                { return nil }

// --- expansion additions ---

func (m *memStore) ListPendingPlans(ctx context.Context) ([]*domain.RenewalPlan, error) {
	return nil, nil
}
func (m *memStore) UpdatePlanStatus(ctx context.Context, planID string, status domain.PlanStatus, remindedAt time.Time) error {
	if _, ok := m.plans[planID]; ok {
		m.plans[planID].Status = status
		m.plans[planID].LastRemindedAt = &remindedAt
	}
	return nil
}
func (m *memStore) CreatePolicy(ctx context.Context, p *domain.RenewalPolicy) error {
	m.policies[p.ID] = p
	return nil
}
func (m *memStore) GetPolicy(ctx context.Context, id string) (*domain.RenewalPolicy, error) {
	if p, ok := m.policies[id]; ok {
		return p, nil
	}
	return nil, repository.ErrNotFound
}
func (m *memStore) ListPolicies(ctx context.Context) ([]*domain.RenewalPolicy, error) {
	var out []*domain.RenewalPolicy
	for _, p := range m.policies {
		out = append(out, p)
	}
	return out, nil
}
func (m *memStore) UpdatePolicy(ctx context.Context, p *domain.RenewalPolicy) error {
	if _, ok := m.policies[p.ID]; !ok {
		return repository.ErrNotFound
	}
	m.policies[p.ID] = p
	return nil
}
func (m *memStore) DeletePolicy(ctx context.Context, id string) error {
	if _, ok := m.policies[id]; !ok {
		return repository.ErrNotFound
	}
	delete(m.policies, id)
	return nil
}
func (m *memStore) CreateJob(ctx context.Context, j *domain.Job) error {
	m.jobs[j.ID] = j
	return nil
}
func (m *memStore) ClaimJob(ctx context.Context, kind domain.JobKind, claimedBy string, lockUntil time.Time) (*domain.Job, error) {
	j := &domain.Job{ID: "j", Kind: kind, Status: domain.JobRunning, ClaimedBy: claimedBy, LockUntil: lockUntil}
	m.jobs[j.ID] = j
	return j, nil
}
func (m *memStore) CompleteJob(ctx context.Context, id string, errMsg string) error { return nil }
func (m *memStore) CreateNotification(ctx context.Context, n *domain.Notification) error {
	m.notifications[n.ID] = n
	return nil
}
func (m *memStore) ListPendingNotifications(ctx context.Context, limit int) ([]*domain.Notification, error) {
	var out []*domain.Notification
	for _, n := range m.notifications {
		if n.Status == domain.NotificationPending {
			out = append(out, n)
		}
	}
	return out, nil
}
func (m *memStore) UpdateNotification(ctx context.Context, n *domain.Notification) error {
	m.notifications[n.ID] = n
	return nil
}
func (m *memStore) CreateAPIKey(ctx context.Context, k *domain.APIKey) error {
	m.apiKeys[k.ID] = k
	return nil
}
func (m *memStore) GetAPIKeyByHash(ctx context.Context, hash string) (*domain.APIKey, error) {
	for _, k := range m.apiKeys {
		if k.KeyHash == hash {
			return k, nil
		}
	}
	return nil, repository.ErrNotFound
}
func (m *memStore) HasAPIKeys(ctx context.Context) (bool, error) {
	return len(m.apiKeys) > 0, nil
}
func (m *memStore) CreateCertificateFromImport(ctx context.Context, c *domain.Certificate, req *domain.CertificateRequest) error {
	m.reqs[req.ID] = req
	m.certs[c.ID] = c
	return nil
}
func (m *memStore) ListRevokedCertificates(ctx context.Context) ([]*domain.Certificate, error) {
	var out []*domain.Certificate
	for _, c := range m.certs {
		if c.Status == domain.CertRevoked {
			out = append(out, c)
		}
	}
	return out, nil
}
func (m *memStore) ListAudit(ctx context.Context, q repository.AuditQuery) ([]*domain.AuditLog, error) {
	return m.audits, nil
}
func (m *memStore) StatsByTeam(ctx context.Context) ([]repository.TeamStat, error) {
	return []repository.TeamStat{}, nil
}
func (m *memStore) StatsByStatus(ctx context.Context) ([]repository.StatusStat, error) {
	return []repository.StatusStat{}, nil
}
func (m *memStore) StatsByWindow(ctx context.Context) ([]repository.WindowStat, error) {
	return []repository.WindowStat{}, nil
}

func testService(t *testing.T) (*Service, *memStore) {
	t.Helper()
	m := newMemStore()
	svc := New(m, validationForTest(), auditForTest(m), 30)
	// Seed a domain so requests can reference it.
	now := time.Now().UTC()
	m.domains["d1"] = &domain.Domain{ID: "d1", Name: "example.com", OwnerTeam: "team", CreatedAt: now, UpdatedAt: now}
	return svc, m
}
