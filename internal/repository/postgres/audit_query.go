package postgres

import (
	"context"
	"encoding/json"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// ListAudit replays audit-log entries with entity, action, time-range and
// pagination filters, always ordered by created_at ascending.
func (r *Repo) ListAudit(ctx context.Context, q repository.AuditQuery) ([]*domain.AuditLog, error) {
	if q.Page.PageSize <= 0 {
		q.Page.PageSize = 20
	}
	if q.Page.Page <= 0 {
		q.Page.Page = 1
	}
	offset := (q.Page.Page - 1) * q.Page.PageSize
	query := `SELECT id,entity_type,entity_id,action,operator,before,after,request_id,created_at FROM audit_log WHERE 1=1`
	var args []any
	argi := 1
	if q.EntityType != "" {
		query += ` AND entity_type = $` + itoa(argi)
		args = append(args, q.EntityType)
		argi++
	}
	if q.EntityID != "" {
		query += ` AND entity_id = $` + itoa(argi)
		args = append(args, q.EntityID)
		argi++
	}
	if q.Action != "" {
		query += ` AND action = $` + itoa(argi)
		args = append(args, q.Action)
		argi++
	}
	if !q.From.IsZero() {
		query += ` AND created_at >= $` + itoa(argi)
		args = append(args, q.From)
		argi++
	}
	if !q.To.IsZero() {
		query += ` AND created_at <= $` + itoa(argi)
		args = append(args, q.To)
		argi++
	}
	query += ` ORDER BY created_at ASC LIMIT $` + itoa(argi) + ` OFFSET $` + itoa(argi+1)
	args = append(args, q.Page.PageSize, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmtError("list audit", err)
	}
	defer rows.Close()
	var out []*domain.AuditLog
	for rows.Next() {
		var a domain.AuditLog
		var beforeRaw, afterRaw *string
		var operator, requestID *string
		if err := rows.Scan(&a.ID, &a.EntityType, &a.EntityID, &a.Action, &operator, &beforeRaw, &afterRaw, &requestID, &a.CreatedAt); err != nil {
			return nil, err
		}
		if operator != nil {
			a.Operator = *operator
		}
		if requestID != nil {
			a.RequestID = *requestID
		}
		if beforeRaw != nil && *beforeRaw != "" {
			_ = json.Unmarshal([]byte(*beforeRaw), &a.Before)
		}
		if afterRaw != nil && *afterRaw != "" {
			_ = json.Unmarshal([]byte(*afterRaw), &a.After)
		}
		out = append(out, &a)
	}
	return out, rows.Err()
}
