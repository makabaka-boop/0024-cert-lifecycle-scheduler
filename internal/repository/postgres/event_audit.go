package postgres

import (
	"context"
	"encoding/json"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// AppendEvent inserts a lifecycle event.
func (r *Repo) AppendEvent(ctx context.Context, e *domain.LifecycleEvent) error {
	var meta any
	if e.Metadata != nil {
		b, _ := json.Marshal(e.Metadata)
		meta = string(b)
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO lifecycle_event (id, certificate_id, from_status, to_status, event_type, reason, actor, occurred_at, metadata)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		e.ID, e.CertificateID, string(e.FromStatus), string(e.ToStatus), string(e.EventType),
		nullableString(e.Reason), nullableString(e.Actor), e.OccurredAt, meta)
	return fmtError("append event", err)
}

// ListEvents returns events for a certificate in chronological order.
func (r *Repo) ListEvents(ctx context.Context, certID string, p repository.Page) ([]*domain.LifecycleEvent, error) {
	if p.PageSize <= 0 {
		p.PageSize = 20
	}
	if p.Page <= 0 {
		p.Page = 1
	}
	offset := (p.Page - 1) * p.PageSize
	rows, err := r.db.QueryContext(ctx,
		`SELECT id,certificate_id,from_status,to_status,event_type,reason,actor,occurred_at,metadata
		 FROM lifecycle_event WHERE certificate_id=$1 ORDER BY occurred_at ASC LIMIT $2 OFFSET $3`,
		certID, p.PageSize, offset)
	if err != nil {
		return nil, fmtError("list events", err)
	}
	defer rows.Close()
	var out []*domain.LifecycleEvent
	for rows.Next() {
		var e domain.LifecycleEvent
		var from, to, etype, reason, actor *string
		var meta *string
		if err := rows.Scan(&e.ID, &e.CertificateID, &from, &to, &etype, &reason, &actor, &e.OccurredAt, &meta); err != nil {
			return nil, err
		}
		e.FromStatus = domain.CertStatus(*from)
		e.ToStatus = domain.CertStatus(*to)
		e.EventType = domain.EventType(*etype)
		if reason != nil {
			e.Reason = *reason
		}
		if actor != nil {
			e.Actor = *actor
		}
		if meta != nil {
			_ = json.Unmarshal([]byte(*meta), &e.Metadata)
		}
		out = append(out, &e)
	}
	return out, rows.Err()
}

// AppendAudit appends an audit log entry.
func (r *Repo) AppendAudit(ctx context.Context, a *domain.AuditLog) error {
	var before, after any
	if a.Before != nil {
		b, _ := json.Marshal(a.Before)
		before = string(b)
	}
	if a.After != nil {
		b, _ := json.Marshal(a.After)
		after = string(b)
	}
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO audit_log (id, entity_type, entity_id, action, operator, before, after, request_id, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`,
		a.ID, a.EntityType, a.EntityID, a.Action, nullableString(a.Operator), before, after, nullableString(a.RequestID), a.CreatedAt)
	return fmtError("append audit", err)
}
