package service

import (
	"context"
	"testing"
)

func TestSubmitRequestIdempotencyConflict(t *testing.T) {
	svc, _ := testService(t)

	in := SubmitRequestInput{
		DomainID:       "d1",
		CommonName:     "example.com",
		SAN:            []string{"www.example.com"},
		ValidityDays:   30,
		CSRPEM:         "dummy-csr",
		IdempotencyKey: "idem-1",
		RequestedBy:    "admin",
	}

	if _, err := svc.SubmitRequest(context.Background(), in, "admin", "rid"); err != nil {
		t.Fatalf("first submit failed: %v", err)
	}
	// Same idempotency key -> conflict.
	if _, err := svc.SubmitRequest(context.Background(), in, "admin", "rid"); err != ErrConflict {
		t.Errorf("expected ErrConflict on duplicate idempotency key, got %v", err)
	}
}

func TestSubmitRequestInvalidDomain(t *testing.T) {
	svc, m := testService(t)

	in := SubmitRequestInput{
		DomainID:     "d1",
		CommonName:   "bad name",
		SAN:          []string{"www.example.com"},
		ValidityDays: 30,
		CSRPEM:       "dummy",
	}

	if _, err := svc.SubmitRequest(context.Background(), in, "admin", "rid"); err == nil {
		t.Error("expected validation error for invalid common_name")
	}
	// Validation failure should write an audit log entry.
	if len(m.audits) == 0 {
		t.Error("expected audit log entry for validation failure")
	}
}

func TestSubmitRequestValidityOutOfRange(t *testing.T) {
	svc, _ := testService(t)

	in := SubmitRequestInput{
		DomainID:     "d1",
		CommonName:   "example.com",
		SAN:          []string{"www.example.com"},
		ValidityDays: 500,
		CSRPEM:       "dummy",
	}

	if _, err := svc.SubmitRequest(context.Background(), in, "admin", "rid"); err == nil {
		t.Error("expected validation error for validity out of range")
	}
}
