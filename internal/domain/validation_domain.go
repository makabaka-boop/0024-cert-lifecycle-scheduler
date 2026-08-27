package domain

import (
	"net"
	"strings"
	"time"
)

// DefaultValidityLimits is the configured validity range (days, inclusive).
type ValidityLimits struct {
	MinDays int
	MaxDays int
}

// DefaultValidity returns the default validity limits for the initial core version.
func DefaultValidity() ValidityLimits {
	return ValidityLimits{MinDays: 1, MaxDays: 397}
}

// IsValidFQDN validates an FQDN string.
func IsValidFQDN(name string) bool {
	name = strings.TrimSuffix(name, ".")
	if len(name) == 0 || len(name) > 253 {
		return false
	}
	labels := strings.Split(name, ".")
	if len(labels) < 2 {
		return false
	}
	for _, l := range labels {
		if len(l) == 0 || len(l) > 63 {
			return false
		}
		if l[0] == '-' || l[len(l)-1] == '-' {
			return false
		}
		for _, c := range l {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

// IsValidSAN validates a SAN entry: legal domain or IP, no wildcards, no spaces.
func IsValidSAN(s string) bool {
	if s == "" || strings.ContainsAny(s, " *") {
		return false
	}
	if strings.HasPrefix(s, "*.") {
		return false
	}
	if ip := net.ParseIP(s); ip != nil {
		return true
	}
	return IsValidFQDN(s)
}

// ValidityInRange checks the validity days against the limits.
func ValidityInRange(days int, l ValidityLimits) bool {
	return days >= l.MinDays && days <= l.MaxDays
}

// ComputeNotAfter computes not_after from not_before + validity days.
func ComputeNotAfter(notBefore time.Time, days int) time.Time {
	return notBefore.AddDate(0, 0, days)
}

// LeadWindowStart computes the start of the expiry window (not_after - leadDays).
func LeadWindowStart(notAfter time.Time, leadDays int) time.Time {
	return notAfter.AddDate(0, 0, -leadDays)
}
