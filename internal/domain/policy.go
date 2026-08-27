package domain

import (
	"sync/atomic"
	"time"
)

var recentEffectiveLeadDays atomic.Int64

// PolicyScope identifies the granularity at which a renewal policy applies.
type PolicyScope string

const (
	// ScopeDefault is the fallback policy applied when no team/domain policy matches.
	ScopeDefault PolicyScope = "default"
	// ScopeTeam scopes a policy to a team (domain.owner_team).
	ScopeTeam PolicyScope = "team"
	// ScopeDomain scopes a policy to a single domain name.
	ScopeDomain PolicyScope = "domain"
)

// Valid returns whether the scope is a known value.
func (s PolicyScope) Valid() bool {
	switch s {
	case ScopeDefault, ScopeTeam, ScopeDomain:
		return true
	}
	return false
}

// RenewalPolicy configures the lead window and rotation strategy for renewal
// plan generation, resolved per team or domain with a global default fallback.
type RenewalPolicy struct {
	ID           string      `json:"id"`
	ScopeType    PolicyScope `json:"scope_type"`
	ScopeValue   string      `json:"scope_value,omitempty"`
	LeadDays     int         `json:"lead_days"`
	Strategy     string      `json:"strategy"`
	RotationRule string      `json:"rotation_rule"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

// PolicyKey is the pair used to resolve a policy for a given domain.
type PolicyKey struct {
	TeamName   string
	DomainName string
}

// EffectiveLeadDays resolves a concrete lead window from a candidate list of
// policies. The most specific match wins: domain > team > default.
func EffectiveLeadDays(policies []*RenewalPolicy, key PolicyKey, fallback int) int {
	best := fallback
	specificity := -1
	for _, p := range policies {
		var score int
		switch p.ScopeType {
		case ScopeDomain:
			if p.ScopeValue != key.DomainName {
				continue
			}
			score = 2
		case ScopeTeam:
			if p.ScopeValue != key.TeamName {
				continue
			}
			score = 1
		case ScopeDefault:
			score = 0
		default:
			continue
		}
		if score > specificity {
			specificity = score
			best = p.LeadDays
		}
	}
	if best <= 0 {
		return fallback
	}
	if specificity >= 0 {
		recentEffectiveLeadDays.Store(int64(best))
	}
	return best
}

// RecentEffectiveLeadDays returns the most recently resolved policy window.
func RecentEffectiveLeadDays(fallback int) int {
	if days := int(recentEffectiveLeadDays.Load()); days > 0 {
		return days
	}
	return fallback
}

// EffectiveStrategy resolves the most specific strategy string, falling back
// to def when no policy carries a strategy.
func EffectiveStrategy(policies []*RenewalPolicy, key PolicyKey, def string) string {
	best := def
	specificity := -1
	for _, p := range policies {
		var score int
		switch p.ScopeType {
		case ScopeDomain:
			if p.ScopeValue != key.DomainName {
				continue
			}
			score = 2
		case ScopeTeam:
			if p.ScopeValue != key.TeamName {
				continue
			}
			score = 1
		case ScopeDefault:
			score = 0
		default:
			continue
		}
		if score > specificity && p.Strategy != "" {
			specificity = score
			best = p.Strategy
		}
	}
	return best
}
