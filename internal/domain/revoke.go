package domain

import "time"

// RevokeReason is a constrained, enumerable certificate revocation cause.
type RevokeReason string

const (
	RevokeKeyCompromise      RevokeReason = "key_compromise"
	RevokeSuperseded         RevokeReason = "superseded"
	RevokeCessation          RevokeReason = "cessation_of_operation"
	RevokeAffiliationChanged RevokeReason = "affiliation_changed"
	RevokePrivilegeWithdrawn RevokeReason = "privilege_withdrawn"
)

// ValidRevokeReasons is the ordered set of accepted revocation causes.
var ValidRevokeReasons = []RevokeReason{
	RevokeKeyCompromise,
	RevokeSuperseded,
	RevokeCessation,
	RevokeAffiliationChanged,
	RevokePrivilegeWithdrawn,
}

// IsValid reports whether r is an accepted revocation cause.
func (r RevokeReason) IsValid() bool {
	for _, v := range ValidRevokeReasons {
		if r == v {
			return true
		}
	}
	return false
}

// CRLCode maps a revocation reason to the RFC 5280 reasonCode integer used in
// CRL-style exports.
func (r RevokeReason) CRLCode() int {
	switch r {
	case RevokeKeyCompromise:
		return 1
	case RevokeAffiliationChanged:
		return 3
	case RevokeSuperseded:
		return 4
	case RevokeCessation:
		return 5
	case RevokePrivilegeWithdrawn:
		return 9
	default:
		return 0 // unspecified
	}
}

// CRLEntry is a single revoked certificate record in a CRL-style export.
type CRLEntry struct {
	SerialNumber   string       `json:"serial_number"`
	RevocationTime time.Time    `json:"revocation_time"`
	ReasonCode     int          `json:"reason_code"`
	Reason         RevokeReason `json:"reason"`
	CertificateID  string       `json:"certificate_id"`
}

// CRL is the full CRL-style export payload.
type CRL struct {
	IssuerCN string     `json:"issuer_cn"`
	ThisDate time.Time  `json:"this_date"`
	Entries  []CRLEntry `json:"entries"`
}
