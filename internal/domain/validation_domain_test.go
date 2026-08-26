package domain

import (
	"testing"
	"time"
)

func TestIsValidFQDN(t *testing.T) {
	valid := []string{"example.com", "www.example.com", "a.b.c.example.com", "EXAMPLE.COM."}
	invalid := []string{"", "example", "-bad.com", "bad-.com", "a..com", "a b.com", "*.example.com"}
	for _, s := range valid {
		if !IsValidFQDN(s) {
			t.Errorf("expected valid: %q", s)
		}
	}
	for _, s := range invalid {
		if IsValidFQDN(s) {
			t.Errorf("expected invalid: %q", s)
		}
	}
}

func TestIsValidSAN(t *testing.T) {
	valid := []string{"san.example.com", "192.168.1.1", "2001:db8::1"}
	invalid := []string{"", "*.example.com", "a b.com", "bad host"}
	for _, s := range valid {
		if !IsValidSAN(s) {
			t.Errorf("expected valid SAN: %q", s)
		}
	}
	for _, s := range invalid {
		if IsValidSAN(s) {
			t.Errorf("expected invalid SAN: %q", s)
		}
	}
}

func TestValidityRange(t *testing.T) {
	l := DefaultValidity()
	cases := []struct {
		days int
		want bool
	}{
		{1, true}, {397, true}, {0, false}, {398, false}, {-1, false}, {30, true},
	}
	for _, c := range cases {
		if got := ValidityInRange(c.days, l); got != c.want {
			t.Errorf("ValidityInRange(%d)=%v want %v", c.days, got, c.want)
		}
	}
}

func TestExpiryWindow(t *testing.T) {
	notAfter := time.Date(2024, 3, 2, 0, 0, 0, 0, time.UTC)
	// 30 day lead crosses a month boundary (Feb has 29 days in 2024)
	start := LeadWindowStart(notAfter, 30)
	want := time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC)
	if !start.Equal(want) {
		t.Errorf("LeadWindowStart=%v want %v", start, want)
	}
	// Exactly on due date
	if !notAfter.Equal(ComputeNotAfter(notAfter.AddDate(0, 0, -30), 30)) {
		t.Error("ComputeNotAfter roundtrip failed")
	}
}
