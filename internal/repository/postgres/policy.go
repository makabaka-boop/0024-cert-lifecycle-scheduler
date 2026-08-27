package postgres

import (
	"context"

	"certlifecycle/internal/domain"
)

// CreatePolicy inserts a renewal policy.
func (r *Repo) CreatePolicy(ctx context.Context, p *domain.RenewalPolicy) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO renewal_policy (id, scope_type, scope_value, lead_days, strategy, rotation_rule, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		p.ID, string(p.ScopeType), p.ScopeValue, p.LeadDays, p.Strategy,
		nullableString(p.RotationRule), p.CreatedAt, p.UpdatedAt)
	return fmtError("create policy", err)
}

// GetPolicy fetches a policy by ID.
func (r *Repo) GetPolicy(ctx context.Context, id string) (*domain.RenewalPolicy, error) {
	row := r.db.QueryRowContext(ctx,
		`SELECT id,scope_type,scope_value,lead_days,strategy,rotation_rule,created_at,updated_at
		 FROM renewal_policy WHERE id=$1`, id)
	return scanPolicy(row)
}

// ListPolicies returns all renewal policies ordered by specificity.
func (r *Repo) ListPolicies(ctx context.Context) ([]*domain.RenewalPolicy, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id,scope_type,scope_value,lead_days,strategy,rotation_rule,created_at,updated_at
		 FROM renewal_policy ORDER BY created_at ASC`)
	if err != nil {
		return nil, fmtError("list policies", err)
	}
	defer rows.Close()
	var out []*domain.RenewalPolicy
	for rows.Next() {
		p, err := scanPolicy(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// UpdatePolicy updates the mutable fields of an existing policy.
func (r *Repo) UpdatePolicy(ctx context.Context, p *domain.RenewalPolicy) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE renewal_policy SET scope_type=$1, scope_value=$2, lead_days=$3, strategy=$4, rotation_rule=$5, updated_at=$6 WHERE id=$7`,
		string(p.ScopeType), p.ScopeValue, p.LeadDays, p.Strategy, nullableString(p.RotationRule), p.UpdatedAt, p.ID)
	if err != nil {
		return fmtError("update policy", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return scanError(errNoRows)
	}
	return nil
}

// DeletePolicy removes a policy by ID.
func (r *Repo) DeletePolicy(ctx context.Context, id string) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM renewal_policy WHERE id=$1`, id)
	if err != nil {
		return fmtError("delete policy", err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return scanError(errNoRows)
	}
	return nil
}

func scanPolicy(row interface{ Scan(...any) error }) (*domain.RenewalPolicy, error) {
	var p domain.RenewalPolicy
	var scopeType string
	var rotation *string
	if err := row.Scan(&p.ID, &scopeType, &p.ScopeValue, &p.LeadDays, &p.Strategy, &rotation, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, scanError(err)
	}
	p.ScopeType = domain.PolicyScope(scopeType)
	if rotation != nil {
		p.RotationRule = *rotation
	}
	return &p, nil
}
