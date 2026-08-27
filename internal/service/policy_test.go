package service

import (
	"context"
	"testing"
	"time"

	"certlifecycle/internal/domain"
)

func TestCreatePolicyValidation(t *testing.T) {
	svc, _ := testService(t)
	ctx := context.Background()

	valid := PolicyInput{ScopeType: "default", LeadDays: 30, Strategy: "manual"}
	if _, err := svc.CreatePolicy(ctx, valid, "op", "rid"); err != nil {
		t.Fatalf("valid policy rejected: %v", err)
	}

	badScope := PolicyInput{ScopeType: "bogus", LeadDays: 30, Strategy: "manual"}
	if _, err := svc.CreatePolicy(ctx, badScope, "op", "rid"); err == nil {
		t.Error("expected error for invalid scope")
	}

	noValue := PolicyInput{ScopeType: "team", LeadDays: 30, Strategy: "manual"}
	if _, err := svc.CreatePolicy(ctx, noValue, "op", "rid"); err == nil {
		t.Error("expected error for team scope without value")
	}

	badDays := PolicyInput{ScopeType: "default", LeadDays: 0, Strategy: "manual"}
	if _, err := svc.CreatePolicy(ctx, badDays, "op", "rid"); err == nil {
		t.Error("expected error for non-positive lead days")
	}
}

func TestPolicyResolution(t *testing.T) {
	policies := []*domain.RenewalPolicy{
		{ScopeType: domain.ScopeDefault, LeadDays: 30, Strategy: "default"},
		{ScopeType: domain.ScopeTeam, ScopeValue: "infra", LeadDays: 15, Strategy: "team"},
		{ScopeType: domain.ScopeDomain, ScopeValue: "example.com", LeadDays: 7, Strategy: "domain"},
	}
	key := domain.PolicyKey{TeamName: "infra", DomainName: "example.com"}
	if got := domain.EffectiveLeadDays(policies, key, 30); got != 7 {
		t.Errorf("expected domain policy lead=7, got %d", got)
	}
	if got := domain.EffectiveStrategy(policies, key, "default"); got != "domain" {
		t.Errorf("expected domain strategy, got %s", got)
	}

	key2 := domain.PolicyKey{TeamName: "infra", DomainName: "other.com"}
	if got := domain.EffectiveLeadDays(policies, key2, 30); got != 15 {
		t.Errorf("expected team policy lead=15, got %d", got)
	}

	key3 := domain.PolicyKey{TeamName: "other", DomainName: "other.com"}
	noDefault := []*domain.RenewalPolicy{
		{ScopeType: domain.ScopeTeam, ScopeValue: "infra", LeadDays: 15, Strategy: "team"},
	}
	if got := domain.EffectiveLeadDays(noDefault, key3, 42); got != 42 {
		t.Errorf("expected fallback lead=42, got %d", got)
	}
}

func TestRevokeReasonEnum(t *testing.T) {
	if !domain.RevokeKeyCompromise.IsValid() {
		t.Error("key_compromise should be valid")
	}
	if domain.RevokeReason("compromised").IsValid() {
		t.Error("legacy reason should be invalid")
	}
	if domain.RevokeKeyCompromise.CRLCode() != 1 {
		t.Errorf("expected CRL code 1, got %d", domain.RevokeKeyCompromise.CRLCode())
	}
}

func TestCRLExport(t *testing.T) {
	svc, m := testService(t)
	seedCert(t, m, "cert1", domain.CertRevoked, time.Now().Add(10*24*time.Hour))
	m.certs["cert1"].RevokeReason = string(domain.RevokeSuperseded)
	m.certs["cert1"].SerialNumber = "12345"
	now := time.Now().UTC()
	m.certs["cert1"].RevokedAt = &now

	crl, err := svc.GetCRL(context.Background())
	if err != nil {
		t.Fatalf("get crl failed: %v", err)
	}
	if len(crl.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(crl.Entries))
	}
	if crl.Entries[0].SerialNumber != "12345" {
		t.Errorf("expected serial 12345, got %s", crl.Entries[0].SerialNumber)
	}
	if crl.Entries[0].ReasonCode != 4 {
		t.Errorf("expected reason code 4, got %d", crl.Entries[0].ReasonCode)
	}
}
