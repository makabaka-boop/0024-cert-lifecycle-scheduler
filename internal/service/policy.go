package service

import (
	"context"
	"time"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/domain"
)

// PolicyInput is the payload for creating or updating a renewal policy.
type PolicyInput struct {
	ScopeType    string `json:"scope_type"`
	ScopeValue   string `json:"scope_value"`
	LeadDays     int    `json:"lead_days"`
	Strategy     string `json:"strategy"`
	RotationRule string `json:"rotation_rule"`
}

func validatePolicyInput(in PolicyInput) error {
	scope := domain.PolicyScope(in.ScopeType)
	if !scope.Valid() {
		return ErrInvalidInput
	}
	if scope != domain.ScopeDefault && in.ScopeValue == "" {
		return ErrInvalidInput
	}
	if in.LeadDays <= 0 || in.LeadDays > 397 {
		return ErrInvalidInput
	}
	if in.Strategy == "" {
		return ErrInvalidInput
	}
	return nil
}

// CreatePolicy persists a renewal policy after validation.
func (s *Service) CreatePolicy(ctx context.Context, in PolicyInput, operator, requestID string) (*domain.RenewalPolicy, error) {
	if err := validatePolicyInput(in); err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	p := &domain.RenewalPolicy{
		ID:           audit.NewID(),
		ScopeType:    domain.PolicyScope(in.ScopeType),
		ScopeValue:   in.ScopeValue,
		LeadDays:     in.LeadDays,
		Strategy:     in.Strategy,
		RotationRule: in.RotationRule,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if err := s.store.CreatePolicy(ctx, p); err != nil {
		return nil, err
	}
	_ = s.auditor.Record(ctx, "renewal_policy", p.ID, "created", operator, requestID, nil, audit.ToMap(p))
	return p, nil
}

// ListPolicies returns all renewal policies.
func (s *Service) ListPolicies(ctx context.Context) ([]*domain.RenewalPolicy, error) {
	return s.store.ListPolicies(ctx)
}

// UpdatePolicy applies validated changes to an existing policy.
func (s *Service) UpdatePolicy(ctx context.Context, id string, in PolicyInput, operator, requestID string) (*domain.RenewalPolicy, error) {
	if err := validatePolicyInput(in); err != nil {
		return nil, err
	}
	before, err := s.store.GetPolicy(ctx, id)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	before.ScopeType = domain.PolicyScope(in.ScopeType)
	before.ScopeValue = in.ScopeValue
	before.LeadDays = in.LeadDays
	before.Strategy = in.Strategy
	before.RotationRule = in.RotationRule
	before.UpdatedAt = now
	if err := s.store.UpdatePolicy(ctx, before); err != nil {
		return nil, err
	}
	_ = s.auditor.Record(ctx, "renewal_policy", id, "updated", operator, requestID, audit.ToMap(map[string]any{"lead_days": before.LeadDays}), audit.ToMap(before))
	return before, nil
}

// DeletePolicy removes a policy by ID.
func (s *Service) DeletePolicy(ctx context.Context, id string, operator, requestID string) error {
	if _, err := s.store.GetPolicy(ctx, id); err != nil {
		return err
	}
	if err := s.store.DeletePolicy(ctx, id); err != nil {
		return err
	}
	_ = s.auditor.Record(ctx, "renewal_policy", id, "deleted", operator, requestID, nil, nil)
	return nil
}

// resolvePolicy returns policies relevant to a domain's team and name.
func (s *Service) resolvePolicy(ctx context.Context, domainID string) ([]*domain.RenewalPolicy, *domain.Domain, error) {
	d, err := s.store.GetDomainByID(ctx, domainID)
	if err != nil {
		return nil, nil, err
	}
	policies, err := s.store.ListPolicies(ctx)
	if err != nil {
		return nil, nil, err
	}
	return policies, d, nil
}
