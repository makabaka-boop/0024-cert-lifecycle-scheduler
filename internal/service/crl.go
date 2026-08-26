package service

import (
	"context"
	"time"

	"certlifecycle/internal/domain"
)

// GetCRL returns a CRL-style export of all revoked certificates.
func (s *Service) GetCRL(ctx context.Context) (*domain.CRL, error) {
	revoked, err := s.store.ListRevokedCertificates(ctx)
	if err != nil {
		return nil, err
	}
	crl := &domain.CRL{
		IssuerCN: "internal-ca",
		ThisDate: time.Now().UTC(),
		Entries:  make([]domain.CRLEntry, 0, len(revoked)),
	}
	for _, c := range revoked {
		reason := domain.RevokeReason(c.RevokeReason)
		revokedAt := time.Now().UTC()
		if c.RevokedAt != nil {
			revokedAt = *c.RevokedAt
		}
		crl.Entries = append(crl.Entries, domain.CRLEntry{
			SerialNumber:   c.SerialNumber,
			RevocationTime: revokedAt,
			ReasonCode:     reason.CRLCode(),
			Reason:         reason,
			CertificateID:  c.ID,
		})
	}
	return crl, nil
}
