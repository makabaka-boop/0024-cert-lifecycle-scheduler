package service

import (
	"context"
	"fmt"
	"time"

	"certlifecycle/internal/audit"
	"certlifecycle/internal/domain"
)

// CreateNotification enqueues a webhook reminder for a certificate close to
// expiry. It requires an existing non-terminal certificate.
func (s *Service) CreateNotification(ctx context.Context, certID, recipient string) (*domain.Notification, error) {
	if recipient == "" {
		return nil, ErrInvalidInput
	}
	cert, err := s.store.GetCertificateByID(ctx, certID)
	if err != nil {
		return nil, err
	}
	if cert.Status.Terminal() {
		return nil, ErrInvalidState
	}
	plan, err := s.store.GetRenewalPlanByCertID(ctx, certID)
	if err != nil {
		return nil, ErrInvalidState
	}
	now := time.Now().UTC()
	n := &domain.Notification{
		ID:            audit.NewID(),
		CertificateID: cert.ID,
		PlanID:        plan.ID,
		Channel:       domain.ChannelWebhook,
		Recipient:     recipient,
		Payload:       fmt.Sprintf(`{"subject":"%s","not_after":"%s"}`, cert.Subject, cert.NotAfter.Format(time.RFC3339)),
		Status:        domain.NotificationPending,
		CreatedAt:     now,
		UpdatedAt:     now,
	}
	if err := s.store.CreateNotification(ctx, n); err != nil {
		return nil, err
	}
	_ = s.auditor.Record(ctx, "notification", n.ID, "created", "", "", nil, audit.ToMap(n))
	return n, nil
}

// ListPendingNotifications exposes undelivered notifications for the dispatcher.
func (s *Service) ListPendingNotifications(ctx context.Context, limit int) ([]*domain.Notification, error) {
	return s.store.ListPendingNotifications(ctx, limit)
}
