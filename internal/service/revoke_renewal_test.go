package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"certlifecycle/internal/domain"
)

func seedCert(t *testing.T, m *memStore, id string, status domain.CertStatus, notAfter time.Time) *domain.Certificate {
	t.Helper()
	now := time.Now().UTC()
	c := &domain.Certificate{
		ID:        id,
		RequestID: "req-" + id,
		DomainID:  "d1",
		NotBefore: now.Add(-24 * time.Hour),
		NotAfter:  notAfter,
		Status:    status,
		CreatedAt: now,
		UpdatedAt: now,
	}
	m.certs[id] = c
	return c
}

func TestRevokeTerminalAndReasonRequired(t *testing.T) {
	svc, m := testService(t)
	seedCert(t, m, "cert1", domain.CertActive, time.Now().Add(10*24*time.Hour))

	// Missing reason or operator -> invalid input.
	if _, err := svc.RevokeCertificate(context.Background(), "cert1", RevokeInput{Reason: "", Operator: "op"}, ""); err == nil {
		t.Error("expected error for missing reason")
	}
	if _, err := svc.RevokeCertificate(context.Background(), "cert1", RevokeInput{Reason: "compromised", Operator: ""}, ""); err == nil {
		t.Error("expected error for missing operator")
	}

	// Valid revoke.
	got, err := svc.RevokeCertificate(context.Background(), "cert1", RevokeInput{Reason: "key_compromise", Operator: "op"}, "rid")
	if err != nil {
		t.Fatalf("revoke failed: %v", err)
	}
	if got.Status != domain.CertRevoked {
		t.Errorf("expected REVOKED, got %s", got.Status)
	}

	// Repeat revoke -> invalid state.
	if _, err := svc.RevokeCertificate(context.Background(), "cert1", RevokeInput{Reason: "key_compromise", Operator: "op"}, "rid"); err == nil {
		t.Error("expected invalid state on repeated revoke")
	}
}

func TestRevokeExpiredRejected(t *testing.T) {
	svc, m := testService(t)
	seedCert(t, m, "cert1", domain.CertExpired, time.Now().Add(-24*time.Hour))
	if _, err := svc.RevokeCertificate(context.Background(), "cert1", RevokeInput{Reason: "key_compromise", Operator: "op"}, ""); err == nil {
		t.Error("expected invalid state for expired certificate")
	}
}

func TestGetRenewalPlanWithinWindow(t *testing.T) {
	svc, m := testService(t)
	// not_after 5 days out -> within 30-day lead window.
	seedCert(t, m, "cert1", domain.CertActive, time.Now().Add(5*24*time.Hour))

	rp, err := svc.GetRenewalPlan(context.Background(), "cert1")
	if err != nil {
		t.Fatalf("get renewal plan failed: %v", err)
	}
	if rp.Status != domain.PlanPending {
		t.Errorf("expected pending plan, got %s", rp.Status)
	}

	// Idempotent: second call returns the same plan.
	rp2, err := svc.GetRenewalPlan(context.Background(), "cert1")
	if err != nil {
		t.Fatalf("second get failed: %v", err)
	}
	if rp2.ID != rp.ID {
		t.Error("expected same plan on repeated call")
	}
}

func TestGetRenewalPlanOutsideWindow(t *testing.T) {
	svc, m := testService(t)
	// not_after 60 days out -> outside 30-day lead window.
	seedCert(t, m, "cert1", domain.CertActive, time.Now().Add(60*24*time.Hour))

	if _, err := svc.GetRenewalPlan(context.Background(), "cert1"); err == nil {
		t.Error("expected invalid state for certificate outside window")
	}
}

func TestGetRenewalPlanDoesNotReusePreviousDomainsLeadWindow(t *testing.T) {
	svc, m := testService(t)
	ctx := context.Background()

	domainA := m.domains["d1"]
	if domainA == nil {
		t.Fatal("test fixture is missing domain d1")
	}
	domainA.Name = "renewal-a.example"
	domainA.OwnerTeam = "team-a"

	domainB := *domainA
	domainB.ID = "d2"
	domainB.Name = "renewal-b.example"
	domainB.OwnerTeam = "team-b"
	m.domains[domainB.ID] = &domainB

	if _, err := svc.CreatePolicy(ctx, PolicyInput{
		ScopeType: "domain",
		ScopeValue: domainA.Name,
		LeadDays:  90,
		Strategy:  "manual",
	}, "operator", "request-policy-a"); err != nil {
		t.Fatalf("create domain A renewal policy: %v", err)
	}

	expiresA := time.Now().UTC().Add(60 * 24 * time.Hour)
	certA := seedCert(t, m, "cert-a", domain.CertActive, expiresA)
	planA, err := svc.GetRenewalPlan(ctx, certA.ID)
	if err != nil {
		t.Fatalf("domain A query returned plan=%v err=%v, want a PENDING plan", planA, err)
	}
	if planA.Status != domain.PlanPending {
		t.Errorf("domain A query returned status=%s plan=%+v, want %s", planA.Status, planA, domain.PlanPending)
	}
	wantWindowA := domain.LeadWindowStart(certA.NotAfter, 90)
	if !planA.WindowStart.Equal(wantWindowA) {
		t.Errorf("domain A query returned window_start=%s, want 90-day window_start=%s", planA.WindowStart, wantWindowA)
	}

	expiresB := time.Now().UTC().Add(60 * 24 * time.Hour)
	certB := seedCert(t, m, "cert-b", domain.CertActive, expiresB)
	certB.DomainID = domainB.ID
	planB, err := svc.GetRenewalPlan(ctx, certB.ID)
	if !errors.Is(err, ErrInvalidState) {
		t.Errorf("domain B query returned plan=%+v err=%v, want ErrInvalidState under the default 30-day window", planB, err)
	}

	persistedB, persistedErr := m.GetRenewalPlanByCertID(ctx, certB.ID)
	if persistedErr == nil {
		t.Errorf("domain B unexpectedly persisted renewal plan=%+v after query returned plan=%+v err=%v", persistedB, planB, err)
	}
}
