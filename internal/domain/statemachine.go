package domain

import (
	"errors"
	"time"
)

// Request state machine transitions.
var requestTransitions = map[RequestStatus][]RequestStatus{
	RequestPending:   {RequestValidated, RequestRejected},
	RequestValidated: {RequestIssued},
}

// CanTransitionRequest reports whether a request may move from -> to.
func CanTransitionRequest(from, to RequestStatus) bool {
	for _, t := range requestTransitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

// Cert state machine transitions.
var certTransitions = map[CertStatus][]CertStatus{
	CertIssued:   {CertActive},
	CertActive:   {CertExpiring, CertRevoked, CertExpired},
	CertExpiring: {CertRevoked, CertExpired},
}

// CanTransitionCert reports whether a certificate may move from -> to.
func CanTransitionCert(from, to CertStatus) bool {
	for _, t := range certTransitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

// ErrInvalidTransition is returned on a forbidden state move.
var ErrInvalidTransition = errors.New("invalid status transition")

// NextCertStatusFromTime computes the target status for a certificate at the
// given "now", based on notBefore/notAfter and the expiry lead window.
// Returns the new status and whether a transition is required.
func NextCertStatusFromTime(cur CertStatus, notBefore, notAfter, now, leadStart time.Time) (CertStatus, bool) {
	switch cur {
	case CertIssued:
		if !now.Before(notBefore) {
			return CertActive, true
		}
	case CertActive:
		if now.After(notAfter) {
			return CertExpired, true
		}
		if !now.Before(leadStart) {
			return CertExpiring, true
		}
	case CertExpiring:
		if now.After(notAfter) {
			return CertExpired, true
		}
	}
	return cur, false
}
