package postgres

import (
	"context"

	"certlifecycle/internal/domain"
)

// CreateNotification inserts a notification record.
func (r *Repo) CreateNotification(ctx context.Context, n *domain.Notification) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO notification (id, certificate_id, plan_id, channel, recipient, payload, status, attempts, last_error, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		n.ID, n.CertificateID, nullableString(n.PlanID), string(n.Channel), n.Recipient,
		n.Payload, string(n.Status), n.Attempts, nullableString(n.LastError), n.CreatedAt, n.UpdatedAt)
	return fmtError("create notification", err)
}

// ListPendingNotifications returns up to limit undelivered notifications
// ordered oldest first.
func (r *Repo) ListPendingNotifications(ctx context.Context, limit int) ([]*domain.Notification, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.db.QueryContext(ctx,
		`SELECT id, certificate_id, plan_id, channel, recipient, payload, status, attempts, last_error, created_at, updated_at
		 FROM notification WHERE status=$1 ORDER BY created_at ASC LIMIT $2`,
		string(domain.NotificationPending), limit)
	if err != nil {
		return nil, fmtError("list pending notifications", err)
	}
	defer rows.Close()
	var out []*domain.Notification
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

// UpdateNotification persists delivery result (status, attempts, last_error).
func (r *Repo) UpdateNotification(ctx context.Context, n *domain.Notification) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE notification SET status=$1, attempts=$2, last_error=$3, updated_at=$4 WHERE id=$5`,
		string(n.Status), n.Attempts, nullableString(n.LastError), n.UpdatedAt, n.ID)
	return fmtError("update notification", err)
}

func scanNotification(row interface{ Scan(...any) error }) (*domain.Notification, error) {
	var n domain.Notification
	var planID, lastErr *string
	var channel, status string
	if err := row.Scan(&n.ID, &n.CertificateID, &planID, &channel, &n.Recipient, &n.Payload, &status, &n.Attempts, &lastErr, &n.CreatedAt, &n.UpdatedAt); err != nil {
		return nil, scanError(err)
	}
	n.Channel = domain.NotificationChannel(channel)
	n.Status = domain.NotificationStatus(status)
	if planID != nil {
		n.PlanID = *planID
	}
	if lastErr != nil {
		n.LastError = *lastErr
	}
	return &n, nil
}
