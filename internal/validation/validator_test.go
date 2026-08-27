package validation

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"testing"
)

func testCSR(t *testing.T, cn string) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.CertificateRequest{Subject: pkix.Name{CommonName: cn}}
	der, err := x509.CreateCertificateRequest(rand.Reader, tmpl, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: der}))
}

func TestValidateDomain(t *testing.T) {
	v := New()
	if err := v.ValidateDomain("example.com"); err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if err := v.ValidateDomain("bad name.com"); err == nil {
		t.Error("expected error for invalid domain")
	}
}

func TestValidateValidity(t *testing.T) {
	v := New()
	if err := v.ValidateValidity(1); err != nil {
		t.Errorf("1 day should be valid: %v", err)
	}
	if err := v.ValidateValidity(397); err != nil {
		t.Errorf("397 days should be valid: %v", err)
	}
	if err := v.ValidateValidity(0); err == nil {
		t.Error("0 days should be invalid")
	}
	if err := v.ValidateValidity(398); err == nil {
		t.Error("398 days should be invalid")
	}
}

func TestValidateCSR(t *testing.T) {
	v := New()
	csr := testCSR(t, "example.com")
	if err := v.ValidateCSR(csr, "example.com"); err != nil {
		t.Errorf("valid CSR rejected: %v", err)
	}
	if err := v.ValidateCSR("not a pem", "example.com"); err == nil {
		t.Error("invalid PEM should be rejected")
	}
	if err := v.ValidateCSR(csr, "other.com"); err == nil {
		t.Error("CN mismatch should be rejected")
	}
}
