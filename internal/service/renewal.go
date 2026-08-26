package service

import (
	"context"
	"time"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/domain"
)

// leadDaysFor resolves the effective lead window for a certificate using its
// domain's renewal policy, falling back to the service default.
func (s *Service) leadDaysFor(ctx context.Context, cert *domain.Certificate) int {
	policies, d, err := s.resolvePolicy(ctx, cert.DomainID)
	if err != nil {
		return s.leadDays
	}
	return domain.EffectiveLeadDays(policies, domain.PolicyKey{TeamName: d.OwnerTeam, DomainName: d.Name}, s.leadDays)
}

// strategyFor resolves the effective rotation strategy for a certificate.
func (s *Service) strategyFor(ctx context.Context, cert *domain.Certificate) string {
	policies, d, err := s.resolvePolicy(ctx, cert.DomainID)
	if err != nil {
		return "default"
	}
	return domain.EffectiveStrategy(policies, domain.PolicyKey{TeamName: d.OwnerTeam, DomainName: d.Name}, "default")
}

// GetRenewalPlan returns the renewal plan for a certificate, generating one if
// the certificate is within its (policy-driven) expiry window and has no plan.
func (s *Service) GetRenewalPlan(ctx context.Context, certID string) (*domain.RenewalPlan, error) {
	if existing, err := s.store.GetRenewalPlanByCertID(ctx, certID); err == nil {
		cert, err := s.store.GetCertificateByID(ctx, certID)
		if err != nil {
			return nil, err
		}
		if cert.Status.Terminal() {
			return nil, ErrInvalidState
		}
		return existing, nil
	}
	cert, err := s.store.GetCertificateByID(ctx, certID)
	if err != nil {
		return nil, err
	}
	if cert.Status.Terminal() {
		return nil, ErrInvalidState
	}
	lead := s.leadDaysFor(ctx, cert)
	now := time.Now().UTC()
	windowStart := domain.LeadWindowStart(cert.NotAfter, lead)
	if now.Before(windowStart) {
		return nil, ErrInvalidState
	}
	rp := &domain.RenewalPlan{
		ID:            audit.NewID(),
		CertificateID: cert.ID,
		WindowStart:   windowStart,
		DueAt:         cert.NotAfter,
		Status:        domain.PlanPending,
		Strategy:      s.strategyFor(ctx, cert),
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.store.CreateRenewalPlan(ctx, rp); err != nil {
		return nil, err
	}
	return rp, nil
}
