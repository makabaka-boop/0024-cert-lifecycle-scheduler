package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// SubmitRequestInput is the payload for a certificate issuance request.
type SubmitRequestInput struct {
	DomainID       string   `json:"domain_id"`
	CommonName     string   `json:"common_name"`
	SAN            []string `json:"san"`
	ValidityDays   int      `json:"validity_days"`
	CSRPEM         string   `json:"csr_pem"`
	IdempotencyKey string   `json:"idempotency_key"`
	RequestedBy    string   `json:"requested_by"`
}

// SubmitRequest validates and creates a certificate request, then issues it.
func (s *Service) SubmitRequest(ctx context.Context, in SubmitRequestInput, operator, requestID string) (*domain.Certificate, error) {
	fail := func(reason string, before map[string]any) error {
		_ = s.auditor.Record(ctx, "certificate_request", "", "validate_failed", operator, requestID, before, nil)
		return fmt.Errorf("%s: %w", reason, ErrInvalidInput)
	}

	// Idempotency: same key returns conflict (already consumed).
	if in.IdempotencyKey != "" {
		if _, err := s.store.GetRequestByIdempotencyKey(ctx, in.IdempotencyKey); err == nil {
			return nil, ErrConflict
		} else if !errors.Is(err, repository.ErrNotFound) {
			return nil, err
		}
	}

	if _, err := s.store.GetDomainByID(ctx, in.DomainID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			_ = s.auditor.Record(ctx, "certificate_request", in.DomainID, "validate_failed", operator, requestID, audit.ToMap(in), nil)
			return nil, ErrNotFound
		}
		return nil, err
	}
	if err := s.validator.ValidateDomain(in.CommonName); err != nil {
		return nil, fail("invalid common_name", audit.ToMap(in))
	}
	if err := s.validator.ValidateSAN(in.SAN); err != nil {
		return nil, fail("invalid san", audit.ToMap(in))
	}
	if err := s.validator.ValidateValidity(in.ValidityDays); err != nil {
		return nil, fail("validity out of range", audit.ToMap(in))
	}
	if in.CSRPEM == "" {
		return nil, fail("csr_pem required", audit.ToMap(in))
	}

	now := time.Now().UTC()
	req := &domain.CertificateRequest{
		ID:             audit.NewID(),
		DomainID:       in.DomainID,
		CommonName:     in.CommonName,
		SAN:            in.SAN,
		ValidityDays:   in.ValidityDays,
		CSRPEM:         in.CSRPEM,
		Status:         domain.RequestPending,
		IdempotencyKey: in.IdempotencyKey,
		RequestedBy:    in.RequestedBy,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.store.CreateRequest(ctx, req); err != nil {
		return nil, err
	}

	// Mark validated then issue.
	if err := s.store.UpdateRequestStatus(ctx, req.ID, domain.RequestValidated, ""); err != nil {
		return nil, err
	}

	notBefore := now
	notAfter := domain.ComputeNotAfter(notBefore, in.ValidityDays)
	cert := &domain.Certificate{
		ID:             audit.NewID(),
		RequestID:      req.ID,
		DomainID:       in.DomainID,
		SerialNumber:   newSerial(),
		FingerprintSHA: fingerprint(req.CSRPEM),
		Subject:        in.CommonName,
		SAN:            in.SAN,
		IssuerCN:       "internal-ca",
		NotBefore:      notBefore,
		NotAfter:       notAfter,
		Status:         domain.CertIssued,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.store.CreateCertificate(ctx, cert); err != nil {
		return nil, err
	}
	_ = s.store.UpdateRequestStatus(ctx, req.ID, domain.RequestIssued, "")
	_ = s.store.AppendEvent(ctx, &domain.LifecycleEvent{
		ID:            audit.NewID(),
		CertificateID: cert.ID,
		FromStatus:    domain.CertIssued,
		ToStatus:      domain.CertIssued,
		EventType:     domain.EventIssued,
		Actor:         operator,
		OccurredAt:    now,
	})
	_ = s.auditor.Record(ctx, "certificate_request", req.ID, "issued", operator, requestID, audit.ToMap(in), audit.ToMap(map[string]string{"certificate_id": cert.ID}))

	// Advance to ACTIVE immediately if already effective.
	return s.advanceToActive(ctx, cert, operator)
}

// ErrInvalidInput marks validation failures (mapped to 400).
var ErrInvalidInput = errors.New("invalid input")
