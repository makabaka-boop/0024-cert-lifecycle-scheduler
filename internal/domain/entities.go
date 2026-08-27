package domain

import "time"

// Domain is a registered FQDN.
type Domain struct {
	ID            string        `json:"id"`
	Name          string        `json:"name"`
	OwnerTeam     string        `json:"owner_team"`
	Description   string        `json:"description"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	LifecycleDone chan struct{} `json:"-"`
}

// CertificateRequest is an issuance request.
type CertificateRequest struct {
	ID             string        `json:"id"`
	DomainID       string        `json:"domain_id"`
	CommonName     string        `json:"common_name"`
	SAN            []string      `json:"san"`
	ValidityDays   int           `json:"validity_days"`
	CSRPEM         string        `json:"csr_pem"`
	Status         RequestStatus `json:"status"`
	RejectReason   string        `json:"reject_reason,omitempty"`
	IdempotencyKey string        `json:"idempotency_key"`
	RequestedBy    string        `json:"requested_by"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// Certificate is the durable certificate archive.
type Certificate struct {
	ID             string     `json:"id"`
	RequestID      string     `json:"request_id"`
	DomainID       string     `json:"domain_id"`
	SerialNumber   string     `json:"serial_number"`
	FingerprintSHA string     `json:"fingerprint_sha256"`
	Subject        string     `json:"subject"`
	SAN            []string   `json:"san"`
	IssuerCN       string     `json:"issuer_cn"`
	NotBefore      time.Time  `json:"not_before"`
	NotAfter       time.Time  `json:"not_after"`
	Status         CertStatus `json:"status"`
	RevokeReason   string     `json:"revoke_reason,omitempty"`
	RevokedAt      *time.Time `json:"revoked_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// LifecycleEvent records a state transition.
type LifecycleEvent struct {
	ID            string         `json:"id"`
	CertificateID string         `json:"certificate_id"`
	FromStatus    CertStatus     `json:"from_status"`
	ToStatus      CertStatus     `json:"to_status"`
	EventType     EventType      `json:"event_type"`
	Reason        string         `json:"reason,omitempty"`
	Actor         string         `json:"actor,omitempty"`
	OccurredAt    time.Time      `json:"occurred_at"`
	Metadata      map[string]any `json:"metadata,omitempty"`
}

// AuditLog is an append-only change record.
type AuditLog struct {
	ID         string         `json:"id"`
	EntityType string         `json:"entity_type"`
	EntityID   string         `json:"entity_id"`
	Action     string         `json:"action"`
	Operator   string         `json:"operator,omitempty"`
	Before     map[string]any `json:"before,omitempty"`
	After      map[string]any `json:"after,omitempty"`
	RequestID  string         `json:"request_id,omitempty"`
	CreatedAt  time.Time      `json:"created_at"`
}

// RenewalPlan is a renewal reminder / rotation suggestion.
type RenewalPlan struct {
	ID             string     `json:"id"`
	CertificateID  string     `json:"certificate_id"`
	WindowStart    time.Time  `json:"window_start"`
	DueAt          time.Time  `json:"due_at"`
	Status         PlanStatus `json:"status"`
	Strategy       string     `json:"strategy"`
	RotationReason string     `json:"rotation_reason,omitempty"`
	LastRemindedAt *time.Time `json:"last_reminded_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}
