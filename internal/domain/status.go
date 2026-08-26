// Package domain defines entities, status machines and domain constants.
package domain

// RequestStatus is the status of a certificate issuance request.
type RequestStatus string

const (
	RequestPending   RequestStatus = "PENDING"
	RequestValidated RequestStatus = "VALIDATED"
	RequestIssued    RequestStatus = "ISSUED"
	RequestRejected  RequestStatus = "REJECTED"
)

// CertStatus is the lifecycle status of a certificate.
type CertStatus string

const (
	CertIssued   CertStatus = "ISSUED"
	CertActive   CertStatus = "ACTIVE"
	CertExpiring CertStatus = "EXPIRING"
	CertRevoked  CertStatus = "REVOKED"
	CertExpired  CertStatus = "EXPIRED"
)

// PlanStatus is the status of a renewal plan.
type PlanStatus string

const (
	PlanPending   PlanStatus = "pending"
	PlanReminded  PlanStatus = "reminded"
	PlanRotated   PlanStatus = "rotated"
	PlanDismissed PlanStatus = "dismissed"
)

// EventType identifies the kind of a lifecycle event.
type EventType string

const (
	EventRequestValidated EventType = "request_validated"
	EventIssued           EventType = "issued"
	EventActivated        EventType = "activated"
	EventExpiring         EventType = "expiring"
	EventRevoked          EventType = "revoked"
	EventExpired          EventType = "expired"
)

// Terminal reports whether a certificate status is terminal.
func (s CertStatus) Terminal() bool {
	return s == CertRevoked || s == CertExpired
}
