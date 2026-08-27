package validation

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"
)

func testCertPEM(t *testing.T, cn string, dns []string) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(99),
		Subject:      pkix.Name{CommonName: cn},
		Issuer:       pkix.Name{CommonName: "internal-ca"},
		DNSNames:     dns,
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(30 * 24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}

func TestParseCertificatePEM(t *testing.T) {
	pemStr := testCertPEM(t, "example.com", []string{"www.example.com"})
	p, err := ParseCertificatePEM(pemStr)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if p.Subject != "example.com" {
		t.Errorf("expected subject example.com, got %s", p.Subject)
	}
	if p.IssuerCN != "example.com" {
		t.Errorf("expected issuer example.com, got %s", p.IssuerCN)
	}
	if p.SerialNumber != "99" {
		t.Errorf("expected serial 99, got %s", p.SerialNumber)
	}
	if len(p.SAN) != 1 || p.SAN[0] != "www.example.com" {
		t.Errorf("unexpected SANs: %v", p.SAN)
	}
	if p.FingerprintSHA == "" {
		t.Error("expected non-empty fingerprint")
	}
}

func TestParseCertificatePEMInvalid(t *testing.T) {
	if _, err := ParseCertificatePEM("not a pem"); err == nil {
		t.Error("expected error for invalid PEM")
	}
	if _, err := ParseCertificatePEM("-----BEGIN CERTIFICATE-----\ngarbage\n-----END CERTIFICATE-----"); err == nil {
		t.Error("expected error for malformed certificate")
	}
}
