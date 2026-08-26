package postgres

import (
	"context"
	"database/sql"
	"time"

	"certlifecycle/internal/domain"
)

// CreateRenewalPlan inserts a renewal plan.
func (r *Repo) CreateRenewalPlan(ctx context.Context, rp *domain.RenewalPlan) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO renewal_plan (id, certificate_id, window_start, due_at, status, strategy, rotation_reason, last_reminded_at, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		rp.ID, rp.CertificateID, rp.WindowStart, rp.DueAt, string(rp.Status), rp.Strategy,
		nullableString(rp.RotationReason), nullTime(rp.LastRemindedAt), rp.CreatedAt, rp.UpdatedAt)
	return fmtError("create renewal plan", err)
}

// ListPendingPlans returns renewal plans still awaiting rotation, for the
// notification dispatcher.
func (r *Repo) ListPendingPlans(ctx context.Context) ([]*domain.RenewalPlan, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id,certificate_id,window_start,due_at,status,strategy,rotation_reason,last_reminded_at,created_at,updated_at
		 FROM renewal_plan WHERE status IN ('pending','reminded') ORDER BY due_at ASC`)
	if err != nil {
		return nil, fmtError("list pending plans", err)
	}
	defer rows.Close()
	var out []*domain.RenewalPlan
	for rows.Next() {
		rp, err := scanPlan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, rp)
	}
	return out, rows.Err()
}

// UpdatePlanStatus persists a plan status transition and last_reminded_at.
func (r *Repo) UpdatePlanStatus(ctx context.Context, planID string, status domain.PlanStatus, remindedAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE renewal_plan SET status=$1, last_reminded_at=$2, updated_at=now() WHERE id=$3`,
		string(status), nullTime(&remindedAt), planID)
	return fmtError("update plan status", err)
}

// GetRenewalPlanByCertID fetches the latest renewal plan for a certificate.
func (r *Repo) GetRenewalPlanByCertID(ctx context.Context, certID string) (*domain.RenewalPlan, error) {
	rows, err := r.db.QueryContext(ctx,
		`SELECT id,certificate_id,window_start,due_at,status,strategy,rotation_reason,last_reminded_at,created_at,updated_at
		 FROM renewal_plan WHERE certificate_id=$1 ORDER BY created_at DESC LIMIT 1`, certID)
	if err != nil {
		return nil, fmtError("get renewal plan", err)
	}
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return nil, scanError(sql.ErrNoRows)
	}
	return scanPlan(rows)
}

func scanPlan(row interface{ Scan(...any) error }) (*domain.RenewalPlan, error) {
	var rp domain.RenewalPlan
	var statusStr string
	var rotationReason, strategy *string
	var lastReminded *time.Time
	err := row.Scan(&rp.ID, &rp.CertificateID, &rp.WindowStart, &rp.DueAt, &statusStr, &strategy, &rotationReason, &lastReminded, &rp.CreatedAt, &rp.UpdatedAt)
	if err != nil {
		return nil, scanError(err)
	}
	rp.Status = domain.PlanStatus(statusStr)
	if strategy != nil {
		rp.Strategy = *strategy
	}
	if rotationReason != nil {
		rp.RotationReason = *rotationReason
	}
	rp.LastRemindedAt = lastReminded
	return &rp, nil
}
