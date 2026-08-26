package service

import (
	"context"
	"time"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/domain"
)

// RevokeInput is the payload for revoking a certificate.
type RevokeInput struct {
	Reason   string `json:"reason"`
	Operator string `json:"operator"`
}

// RevokeCertificate marks an ACTIVE/EXPIRING certificate as REVOKED.
func (s *Service) RevokeCertificate(ctx context.Context, certID string, in RevokeInput, requestID string) (*domain.Certificate, error) {
	if in.Operator == "" {
		return nil, ErrInvalidInput
	}
	reason := domain.RevokeReason(in.Reason)
	if !reason.IsValid() {
		return nil, ErrInvalidInput
	}
	cert, err := s.store.GetCertificateByID(ctx, certID)
	if err != nil {
		return nil, err
	}
	if cert.Status.Terminal() {
		return nil, ErrInvalidState
	}
	if !domain.CanTransitionCert(cert.Status, domain.CertRevoked) {
		return nil, ErrInvalidState
	}
	now := time.Now().UTC()
	fromStatus := cert.Status
	cert.Status = domain.CertRevoked
	cert.RevokeReason = in.Reason
	cert.RevokedAt = &now
	cert.UpdatedAt = now
	if err := s.store.RevokeCertificate(ctx, cert); err != nil {
		return nil, err
	}
	_ = s.store.AppendEvent(ctx, &domain.LifecycleEvent{
		ID:            audit.NewID(),
		CertificateID: cert.ID,
		FromStatus:    fromStatus,
		ToStatus:      domain.CertRevoked,
		EventType:     domain.EventRevoked,
		Reason:        in.Reason,
		Actor:         in.Operator,
		OccurredAt:    now,
	})
	_ = s.auditor.Record(ctx, "certificate", cert.ID, "revoked", in.Operator, requestID,
		audit.ToMap(map[string]string{"status": string(fromStatus)}),
		audit.ToMap(map[string]string{"status": string(domain.CertRevoked), "reason": in.Reason}))
	return cert, nil
}
