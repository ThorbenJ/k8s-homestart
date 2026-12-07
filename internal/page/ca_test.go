package page

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"testing"
	"time"
)

func testCertPEM(t *testing.T) []byte {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test-ca"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

func TestParseCA(t *testing.T) {
	pemBytes := testCertPEM(t)
	ca, err := parseCA(map[string][]byte{"ca.crt": pemBytes})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(ca.PEM, []byte("BEGIN CERTIFICATE")) {
		t.Fatal("expected PEM")
	}
	if len(ca.DER) == 0 {
		t.Fatal("expected DER")
	}
	mc := mobileconfig(ca.DER)
	if !bytes.Contains(mc, []byte("com.apple.security.root")) {
		t.Fatalf("mobileconfig: %s", mc)
	}
}

func TestParseCAFallbackTLS(t *testing.T) {
	pemBytes := testCertPEM(t)
	ca, err := parseCA(map[string][]byte{"tls.crt": pemBytes})
	if err != nil {
		t.Fatal(err)
	}
	if len(ca.DER) == 0 {
		t.Fatal("expected DER from tls.crt")
	}
}
