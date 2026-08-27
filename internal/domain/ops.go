package domain

import "time"

// JobKind enumerates the background jobs tracked for idempotent scheduling.
type JobKind string

const (
	JobExpiryScan JobKind = "expiry_scan"
	JobNotify     JobKind = "notification_dispatch"
)

// JobStatus is the lifecycle status of a scheduled job run.
type JobStatus string

const (
	JobRunning JobStatus = "running"
	JobDone    JobStatus = "done"
	JobFailed  JobStatus = "failed"
)

// Job records a single scheduled task execution so concurrent instances do not
// duplicate work (idempotent expiry scanning and notification dispatch).
type Job struct {
	ID        string    `json:"id"`
	Kind      JobKind   `json:"kind"`
	Status    JobStatus `json:"status"`
	ClaimedBy string    `json:"claimed_by"`
	LockUntil time.Time `json:"lock_until"`
	LastRunAt time.Time `json:"last_run_at,omitempty"`
	LastError string    `json:"last_error,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NotificationChannel identifies the delivery mechanism of a notification.
type NotificationChannel string

const (
	ChannelWebhook NotificationChannel = "webhook"
)

// NotificationStatus is the delivery lifecycle of a notification record.
type NotificationStatus string

const (
	NotificationPending NotificationStatus = "pending"
	NotificationSent    NotificationStatus = "sent"
	NotificationFailed  NotificationStatus = "failed"
)

// Notification is a persisted reminder about an upcoming certificate renewal.
type Notification struct {
	ID            string              `json:"id"`
	CertificateID string              `json:"certificate_id"`
	PlanID        string              `json:"plan_id,omitempty"`
	Channel       NotificationChannel `json:"channel"`
	Recipient     string              `json:"recipient"`
	Payload       string              `json:"payload"`
	Status        NotificationStatus  `json:"status"`
	Attempts      int                 `json:"attempts"`
	LastError     string              `json:"last_error,omitempty"`
	CreatedAt     time.Time           `json:"created_at"`
	UpdatedAt     time.Time           `json:"updated_at"`
}

// APIKey is an operator credential used for authenticated mutations.
type APIKey struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	KeyHash   string    `json:"-"` // never serialized to clients
	Operator  string    `json:"operator"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
}
