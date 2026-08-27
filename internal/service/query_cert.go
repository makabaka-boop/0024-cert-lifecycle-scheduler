package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/big"
	"time"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

func newSerial() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1<<62))
	if err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return n.String()
}

func fingerprint(csrPEM string) string {
	h := sha256.Sum256([]byte(csrPEM))
	return hex.EncodeToString(h[:])
}

// advanceToActive moves an ISSUED certificate to ACTIVE when now >= not_before.
func (s *Service) advanceToActive(ctx context.Context, cert *domain.Certificate, operator string) (*domain.Certificate, error) {
	now := time.Now().UTC()
	if cert.Status != domain.CertIssued || now.Before(cert.NotBefore) {
		return cert, nil
	}
	if err := s.store.UpdateCertificateStatus(ctx, cert.ID, domain.CertIssued, domain.CertActive); err != nil {
		return nil, err
	}
	_ = s.store.AppendEvent(ctx, &domain.LifecycleEvent{
		ID:            audit.NewID(),
		CertificateID: cert.ID,
		FromStatus:    domain.CertIssued,
		ToStatus:      domain.CertActive,
		EventType:     domain.EventActivated,
		Actor:         operator,
		OccurredAt:    now,
	})
	cert.Status = domain.CertActive
	return cert, nil
}

// ListCertificates returns certificates filtered by status/domain with pagination.
func (s *Service) ListCertificates(ctx context.Context, status domain.CertStatus, domainID string, page repository.Page) ([]*domain.Certificate, error) {
	return s.store.ListCertificates(ctx, status, domainID, page)
}

// GetCertificate returns a single certificate by ID.
func (s *Service) GetCertificate(ctx context.Context, id string) (*domain.Certificate, error) {
	return s.store.GetCertificateByID(ctx, id)
}

// ListExpiring returns certificates whose not_after falls within the lead window.
func (s *Service) ListExpiring(ctx context.Context, days int) ([]*domain.Certificate, error) {
	if days <= 0 {
		days = s.leadDays
	}
	now := time.Now().UTC()
	before := now.AddDate(0, 0, days)
	statuses := []domain.CertStatus{domain.CertIssued, domain.CertActive, domain.CertExpiring}
	return s.store.ListExpiring(ctx, before, statuses)
}

// ListEvents returns lifecycle events in chronological order.
func (s *Service) ListEvents(ctx context.Context, certID string, page repository.Page) ([]*domain.LifecycleEvent, error) {
	if _, err := s.store.GetCertificateByID(ctx, certID); err != nil {
		return nil, err
	}
	return s.store.ListEvents(ctx, certID, page)
}
