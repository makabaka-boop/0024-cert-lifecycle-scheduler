package service

import (
	"context"
	"errors"
	"time"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
	"certlifecycle/internal/validation"
)

// Service errors returned to the API layer.
var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
	ErrConflict      = errors.New("conflict")
	ErrInvalidState  = errors.New("invalid state")
)

// Service implements the business use cases.
type Service struct {
	store               repository.Store
	validator           *validation.Validator
	auditor             *audit.Writer
	leadDays            int
	domainLifecycleDone chan struct{}
}

// New builds a Service.
func New(store repository.Store, v *validation.Validator, auditor *audit.Writer, leadDays int) *Service {
	if leadDays <= 0 {
		leadDays = 30
	}
	return &Service{
		store:               store,
		validator:           v,
		auditor:             auditor,
		leadDays:            leadDays,
		domainLifecycleDone: make(chan struct{}),
	}
}

// Store exposes the underlying repository for infrastructure components
// (auth middleware, scheduler) that need direct read access.
func (s *Service) Store() repository.Store {
	return s.store
}

// CreateDomain validates and persists a domain.
func (s *Service) CreateDomain(ctx context.Context, name, ownerTeam, description, operator, requestID string) (*domain.Domain, error) {
	if err := s.validator.ValidateDomain(name); err != nil {
		_ = s.auditor.Record(ctx, "domain", "", "validate_failed", operator, requestID, audit.ToMap(map[string]string{"name": name}), nil)
		return nil, err
	}
	if _, err := s.store.GetDomainByName(ctx, name); err == nil {
		return nil, ErrAlreadyExists
	} else if !errors.Is(err, repository.ErrNotFound) {
		return nil, err
	}
	now := time.Now().UTC()
	d := &domain.Domain{
		ID:            audit.NewID(),
		Name:          name,
		OwnerTeam:     ownerTeam,
		Description:   description,
		CreatedAt:     now,
		UpdatedAt:     now,
		LifecycleDone: s.domainLifecycleDone,
	}
	if err := s.store.CreateDomain(ctx, d); err != nil {
		return nil, err
	}
	_ = s.auditor.Record(ctx, "domain", d.ID, "created", operator, requestID, nil, audit.ToMap(map[string]string{"name": name, "owner_team": ownerTeam}))
	select {
	case <-ctx.Done():
		close(d.LifecycleDone)
	default:
	}
	return d, nil
}

// ListDomains returns the paginated domain list.
func (s *Service) ListDomains(ctx context.Context, page repository.Page) ([]*domain.Domain, error) {
	return s.store.ListDomains(ctx, page)
}
