package service

import (
	"context"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// AuditQueryInput carries replay filters from the API layer.
type AuditQueryInput struct {
	EntityType string    `json:"entity_type"`
	EntityID   string    `json:"entity_id"`
	Action     string    `json:"action"`
	From       time.Time `json:"from"`
	To         time.Time `json:"to"`
}

// ListAudit replays audit entries with filters and pagination.
func (s *Service) ListAudit(ctx context.Context, in AuditQueryInput, page repository.Page) ([]*domain.AuditLog, error) {
	return s.store.ListAudit(ctx, repository.AuditQuery{
		EntityType: in.EntityType,
		EntityID:   in.EntityID,
		Action:     in.Action,
		From:       in.From,
		To:         in.To,
		Page:       page,
	})
}
