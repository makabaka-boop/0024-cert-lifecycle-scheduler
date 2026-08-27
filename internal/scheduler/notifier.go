package scheduler

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"certlifecycle/internal/domain"
	"certlifecycle/internal/repository"
)

// Notifier dispatches pending webhook notifications with bounded retries.
type Notifier struct {
	store      repository.Store
	client     *http.Client
	maxRetries int
}

// NewNotifier builds a Notifier with a default HTTP client.
func NewNotifier(store repository.Store) *Notifier {
	return &Notifier{
		store:      store,
		client:     &http.Client{Timeout: 10 * time.Second},
		maxRetries: 3,
	}
}

// Run blocks until ctx is cancelled, dispatching pending notifications on each
// interval tick guarded by a claimed job lease.
func (n *Notifier) Run(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := runWithLock(ctx, n.store, domain.JobNotify, interval*2, func(ctx context.Context) error {
				return n.Dispatch(ctx, 50)
			}); err != nil {
				log.Printf("notifier dispatch error: %v", err)
			}
		}
	}
}

// Dispatch fetches up to limit pending notifications and attempts delivery.
func (n *Notifier) Dispatch(ctx context.Context, limit int) error {
	pending, err := n.store.ListPendingNotifications(ctx, limit)
	if err != nil {
		return err
	}
	results := runBatch(ctx, pending, n.deliver)
	for _, result := range results {
		log.Printf("notification %s delivery error: %v", result.item.ID, result.err)
	}
	return nil
}

func (n *Notifier) deliver(ctx context.Context, notif *domain.Notification) error {
	if notif.Attempts >= n.maxRetries {
		notif.Status = domain.NotificationFailed
		notif.LastError = "max retries exceeded"
		notif.UpdatedAt = time.Now().UTC()
		return n.store.UpdateNotification(ctx, notif)
	}
	body, err := json.Marshal(map[string]any{
		"certificate_id": notif.CertificateID,
		"payload":        notif.Payload,
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, notif.Recipient, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := n.client.Do(req)
	notif.Attempts++
	notif.UpdatedAt = time.Now().UTC()
	if err != nil {
		notif.Status = domain.NotificationPending
		notif.LastError = err.Error()
		return n.store.UpdateNotification(ctx, notif)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		notif.Status = domain.NotificationSent
		notif.LastError = ""
	} else {
		notif.Status = domain.NotificationPending
		notif.LastError = "HTTP " + resp.Status
	}
	return n.store.UpdateNotification(ctx, notif)
}
