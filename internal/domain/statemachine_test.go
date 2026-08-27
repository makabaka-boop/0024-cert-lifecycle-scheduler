package domain

import (
	"testing"
	"time"
)

func TestRequestTransitions(t *testing.T) {
	cases := []struct {
		from, to RequestStatus
		want     bool
	}{
		{RequestPending, RequestValidated, true},
		{RequestPending, RequestRejected, true},
		{RequestPending, RequestIssued, false},
		{RequestValidated, RequestIssued, true},
		{RequestValidated, RequestRejected, false},
		{RequestIssued, RequestValidated, false},
		{RequestRejected, RequestValidated, false},
	}
	for _, c := range cases {
		if got := CanTransitionRequest(c.from, c.to); got != c.want {
			t.Errorf("CanTransitionRequest(%s,%s)=%v want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestCertTransitions(t *testing.T) {
	cases := []struct {
		from, to CertStatus
		want     bool
	}{
		{CertIssued, CertActive, true},
		{CertActive, CertExpiring, true},
		{CertActive, CertRevoked, true},
		{CertActive, CertExpired, true},
		{CertExpiring, CertRevoked, true},
		{CertExpiring, CertExpired, true},
		{CertRevoked, CertActive, false},
		{CertExpired, CertActive, false},
		{CertIssued, CertRevoked, false},
	}
	for _, c := range cases {
		if got := CanTransitionCert(c.from, c.to); got != c.want {
			t.Errorf("CanTransitionCert(%s,%s)=%v want %v", c.from, c.to, got, c.want)
		}
	}
}

func TestTerminal(t *testing.T) {
	if !CertRevoked.Terminal() || !CertExpired.Terminal() {
		t.Fatal("REVOKED/EXPIRED should be terminal")
	}
	if CertActive.Terminal() || CertIssued.Terminal() || CertExpiring.Terminal() {
		t.Fatal("non-terminal status reported terminal")
	}
}

func TestNextCertStatusFromTime(t *testing.T) {
	base := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	notBefore := base.Add(24 * time.Hour)
	notAfter := base.Add(30 * 24 * time.Hour)
	lead := notAfter.Add(-30 * 24 * time.Hour) // = notBefore in this case

	// ISSUED before not_before -> no change
	if _, changed := NextCertStatusFromTime(CertIssued, notBefore, notAfter, base, lead); changed {
		t.Error("ISSUED before not_before should not change")
	}
	// ISSUED at/after not_before -> ACTIVE
	if s, changed := NextCertStatusFromTime(CertIssued, notBefore, notAfter, notBefore.Add(time.Hour), lead); !changed || s != CertActive {
		t.Errorf("expected ACTIVE transition, got %s changed=%v", s, changed)
	}
	// ACTIVE within window -> EXPIRING
	if s, changed := NextCertStatusFromTime(CertActive, notBefore, notAfter, notAfter.Add(-time.Hour), lead); !changed || s != CertExpiring {
		t.Errorf("expected EXPIRING, got %s changed=%v", s, changed)
	}
	// ACTIVE past not_after -> EXPIRED
	if s, changed := NextCertStatusFromTime(CertActive, notBefore, notAfter, notAfter.Add(time.Hour), lead); !changed || s != CertExpired {
		t.Errorf("expected EXPIRED, got %s changed=%v", s, changed)
	}
	// EXPIRING past not_after -> EXPIRED
	if s, changed := NextCertStatusFromTime(CertExpiring, notBefore, notAfter, notAfter.Add(time.Hour), lead); !changed || s != CertExpired {
		t.Errorf("expected EXPIRED, got %s changed=%v", s, changed)
	}
}
