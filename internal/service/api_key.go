package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/domain"
)

// ProvisionAPIKey creates an operator API key, returning the stored entity and
// the plaintext key (only shown once). The raw key is hashed for storage.
func (s *Service) ProvisionAPIKey(ctx context.Context, name, operator string) (*domain.APIKey, string, error) {
	if name == "" || operator == "" {
		return nil, "", ErrInvalidInput
	}
	raw := make([]byte, 24)
	if _, err := rand.Read(raw); err != nil {
		return nil, "", err
	}
	rawHex := hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(rawHex))
	now := time.Now().UTC()
	k := &domain.APIKey{
		ID:        audit.NewID(),
		Name:      name,
		KeyHash:   hex.EncodeToString(sum[:]),
		Operator:  operator,
		Enabled:   true,
		CreatedAt: now,
	}
	if err := s.store.CreateAPIKey(ctx, k); err != nil {
		return nil, "", err
	}
	_ = s.auditor.RecordTracked(ctx, "api_key", k.ID, "created", operator, "", nil, audit.ToMap(map[string]string{"name": name, "operator": operator}))
	return k, rawHex, nil
}
