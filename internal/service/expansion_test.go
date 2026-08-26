package service

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"

	"certlifecycle/internal/domain"
)

func TestCreateNotification(t *testing.T) {
	svc, m := testService(t)
	// Active cert within window, with an existing plan.
	c := seedCert(t, m, "cert1", domain.CertActive, time.Now().Add(5*24*time.Hour))
	_ = c
	_, err := svc.GetRenewalPlan(context.Background(), "cert1")
	if err != nil {
		t.Fatalf("seed plan failed: %v", err)
	}

	n, err := svc.CreateNotification(context.Background(), "cert1", "https://hooks.example.com/renew")
	if err != nil {
		t.Fatalf("create notification failed: %v", err)
	}
	if n.Status != domain.NotificationPending {
		t.Errorf("expected pending, got %s", n.Status)
	}
	if n.Recipient != "https://hooks.example.com/renew" {
		t.Errorf("unexpected recipient: %s", n.Recipient)
	}
}

func TestCreateNotificationMissingPlan(t *testing.T) {
	svc, m := testService(t)
	seedCert(t, m, "cert1", domain.CertActive, time.Now().Add(5*24*time.Hour))

	if _, err := svc.CreateNotification(context.Background(), "cert1", "https://hooks.example.com"); err == nil {
		t.Error("expected error when no renewal plan exists")
	}
}

func TestImportCertificate(t *testing.T) {
	svc, m := testService(t)
	// domain d1 already seeded as example.com.
	pemStr := validCertPEM(t, "example.com")
	cert, err := svc.ImportCertificate(context.Background(), ImportInput{DomainID: "d1", CertPEM: pemStr}, "op", "rid")
	if err != nil {
		t.Fatalf("import failed: %v", err)
	}
	if cert.Subject != "example.com" {
		t.Errorf("expected subject example.com, got %s", cert.Subject)
	}
	if cert.Status != domain.CertActive {
		t.Errorf("expected ACTIVE, got %s", cert.Status)
	}
	// Request relation must exist.
	if _, err := m.GetRequestByID(context.Background(), cert.RequestID); err != nil {
		t.Errorf("expected synthetic request to exist: %v", err)
	}
}

func TestImportCertificateMissingDomain(t *testing.T) {
	svc, _ := testService(t)
	pemStr := validCertPEM(t, "example.com")
	if _, err := svc.ImportCertificate(context.Background(), ImportInput{DomainID: "missing", CertPEM: pemStr}, "op", "rid"); err == nil {
		t.Error("expected not found for missing domain")
	}
}

func TestGetStats(t *testing.T) {
	svc, m := testService(t)
	seedCert(t, m, "cert1", domain.CertActive, time.Now().Add(5*24*time.Hour))
	m.certs["cert1"].DomainID = "d1"
	stats, err := svc.GetStats(context.Background())
	if err != nil {
		t.Fatalf("get stats failed: %v", err)
	}
	if stats.ByTeam == nil || stats.ByStatus == nil || stats.ByWindow == nil {
		t.Error("expected all three stat slices non-nil")
	}
}

func validCertPEM(t *testing.T, cn string) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: cn},
		Issuer:       pkix.Name{CommonName: "internal-ca"},
		DNSNames:     []string{"www." + cn},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(30 * 24 * time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
}
