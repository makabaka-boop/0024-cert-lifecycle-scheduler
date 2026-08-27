package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

type renewalPlanConflictStore struct {
	*memStore
}

func (m *renewalPlanConflictStore) CreateRenewalPlan(context.Context, *domain.RenewalPlan) error {
	return repository.ErrConflict
}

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

func TestGetRenewalPlanPreservesCreateConflict(t *testing.T) {
	m := newMemStore()
	now := time.Now().UTC()
	m.domains["d1"] = &domain.Domain{
		ID:        "d1",
		Name:      "example.com",
		OwnerTeam: "team",
		CreatedAt: now,
		UpdatedAt: now,
	}
	seedCert(t, m, "cert-conflict", domain.CertActive, now.Add(5*24*time.Hour))

	store := &renewalPlanConflictStore{memStore: m}
	svc := New(store, validationForTest(), auditForTest(m), 30)

	plan, err := svc.GetRenewalPlan(context.Background(), "cert-conflict")
	if plan != nil {
		t.Fatalf("expected no renewal plan when creation conflicts, got %+v", plan)
	}
	if !errors.Is(err, repository.ErrConflict) {
		t.Fatalf("expected renewal plan creation conflict to be preserved, got %v", err)
	}
	if errors.Is(err, ErrInvalidState) {
		t.Fatalf("expected conflict not to be classified as invalid state, got %v", err)
	}
}
