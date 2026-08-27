package service

import (
	"context"
	"time"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/domain"
	"certlifecycle/internal/validation"
)

// ImportInput is the payload for importing an existing certificate from PEM.
type ImportInput struct {
	DomainID string `json:"domain_id"`
	CertPEM  string `json:"cert_pem"`
}

// ImportCertificate parses a PEM certificate and archives it, creating a
// synthetic request so the archive remains relational and auditable.
func (s *Service) ImportCertificate(ctx context.Context, in ImportInput, operator, requestID string) (*domain.Certificate, error) {
	if in.DomainID == "" || in.CertPEM == "" {
		return nil, ErrInvalidInput
	}
	if _, err := s.store.GetDomainByID(ctx, in.DomainID); err != nil {
		return nil, err
	}
	parsed, err := validation.ParseCertificatePEM(in.CertPEM)
	if err != nil {
		return nil, ErrInvalidInput
	}
	now := time.Now().UTC()
	req := &domain.CertificateRequest{
		ID:           audit.NewID(),
		DomainID:     in.DomainID,
		CommonName:   parsed.Subject,
		SAN:          parsed.SAN,
		ValidityDays: 0,
		CSRPEM:       "",
		Status:       domain.RequestIssued,
		RequestedBy:  operator,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	notBefore := time.Unix(parsed.NotBefore, 0).UTC()
	notAfter := time.Unix(parsed.NotAfter, 0).UTC()
	status := domain.CertIssued
	if now.After(notAfter) {
		status = domain.CertExpired
	} else if !now.Before(notBefore) {
		status = domain.CertActive
	}
	cert := &domain.Certificate{
		ID:             audit.NewID(),
		RequestID:      req.ID,
		DomainID:       in.DomainID,
		SerialNumber:   parsed.SerialNumber,
		FingerprintSHA: parsed.FingerprintSHA,
		Subject:        parsed.Subject,
		SAN:            parsed.SAN,
		IssuerCN:       parsed.IssuerCN,
		NotBefore:      notBefore,
		NotAfter:       notAfter,
		Status:         status,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.store.CreateCertificateFromImport(ctx, cert, req); err != nil {
		return nil, err
	}
	_ = s.store.AppendEvent(ctx, &domain.LifecycleEvent{
		ID:            audit.NewID(),
		CertificateID: cert.ID,
		FromStatus:    status,
		ToStatus:      status,
		EventType:     domain.EventIssued,
		Reason:        "imported",
		Actor:         operator,
		OccurredAt:    now,
	})
	_ = s.auditor.Record(ctx, "certificate", cert.ID, "imported", operator, requestID, nil, audit.ToMap(cert))
	return cert, nil
}
