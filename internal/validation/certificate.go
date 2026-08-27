package validation

import (
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
)

// ErrCertInvalid is returned when a PEM block is not a valid X.509 certificate.
var ErrCertInvalid = errors.New("cert_pem is not a valid X.509 certificate")

// ParsedCertificate is the extracted identity of an imported certificate.
type ParsedCertificate struct {
	SerialNumber   string
	FingerprintSHA string
	Subject        string
	SAN            []string
	IssuerCN       string
	NotBefore      int64
	NotAfter       int64
}

// ParseCertificatePEM decodes a PEM certificate and extracts serial, SHA-256
// fingerprint, subject, SANs, issuer CN and validity window.
func ParseCertificatePEM(certPEM string) (*ParsedCertificate, error) {
	block, _ := pem.Decode([]byte(certPEM))
	if block == nil || block.Type != "CERTIFICATE" {
		return nil, ErrCertInvalid
	}
	cert, err := x509.ParseCertificate(block.Bytes)
	if err != nil {
		return nil, ErrCertInvalid
	}
	sum := sha256.Sum256(block.Bytes)
	out := &ParsedCertificate{
		SerialNumber:   cert.SerialNumber.String(),
		FingerprintSHA: hex.EncodeToString(sum[:]),
		Subject:        cert.Subject.CommonName,
		SAN:            cert.DNSNames,
		IssuerCN:       cert.Issuer.CommonName,
		NotBefore:      cert.NotBefore.Unix(),
		NotAfter:       cert.NotAfter.Unix(),
	}
	for _, ip := range cert.IPAddresses {
		out.SAN = append(out.SAN, ip.String())
	}
	return out, nil
}
