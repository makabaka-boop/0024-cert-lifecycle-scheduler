package validation

import (
	"crypto/x509"
	"encoding/pem"
	"errors"
	"strings"

	"certlifecycle/internal/domain"
)

// Errors reported by the validation package.
var (
	ErrDomainInvalid      = errors.New("domain name is not a valid FQDN")
	ErrSANInvalid         = errors.New("SAN contains an invalid entry")
	ErrValidityOutOfRange = errors.New("validity_days out of allowed range")
	ErrCSRInvalid         = errors.New("csr_pem is not a valid PEM-encoded certificate request")
	ErrCommonNameMismatch = errors.New("common_name does not match csr subject")
)

// Validator validates domain, SAN, validity and CSR inputs.
type Validator struct {
	Limits domain.ValidityLimits
}

// New returns a Validator with default validity limits.
func New() *Validator {
	return &Validator{Limits: domain.DefaultValidity()}
}

// ValidateDomain checks a domain name.
func (v *Validator) ValidateDomain(name string) error {
	if !domain.IsValidFQDN(name) {
		return ErrDomainInvalid
	}
	return nil
}

// ValidateSAN checks each SAN entry.
func (v *Validator) ValidateSAN(san []string) error {
	for _, s := range san {
		if !domain.IsValidSAN(s) {
			return ErrSANInvalid
		}
	}
	return nil
}

// ValidateValidity checks the validity days against limits.
func (v *Validator) ValidateValidity(days int) error {
	if !domain.ValidityInRange(days, v.Limits) {
		return ErrValidityOutOfRange
	}
	return nil
}

// ValidateCSR parses csr_pem and checks the subject CN matches common_name.
func (v *Validator) ValidateCSR(csrPEM, commonName string) error {
	block, _ := pem.Decode([]byte(csrPEM))
	if block == nil {
		return ErrCSRInvalid
	}
	csr, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		return ErrCSRInvalid
	}
	if err := csr.CheckSignature(); err != nil {
		return ErrCSRInvalid
	}
	if csr.Subject.CommonName != "" && !strings.EqualFold(csr.Subject.CommonName, commonName) {
		return ErrCommonNameMismatch
	}
	return nil
}
