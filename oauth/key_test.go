package oauth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"strings"
	"testing"
)

func TestParseRSAPrivateKeyPEM_PKCS1(t *testing.T) {
	key := newTestRSAKey(t)
	keyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})

	got, err := ParseRSAPrivateKeyPEM(keyPEM)
	if err != nil {
		t.Fatalf("ParseRSAPrivateKeyPEM returned error: %v", err)
	}
	if got.N.Cmp(key.N) != 0 {
		t.Error("parsed key modulus does not match input key")
	}
}

func TestParseRSAPrivateKeyPEM_PKCS8(t *testing.T) {
	key := newTestRSAKey(t)
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("MarshalPKCS8PrivateKey returned error: %v", err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: der,
	})

	got, err := ParseRSAPrivateKeyPEM(keyPEM)
	if err != nil {
		t.Fatalf("ParseRSAPrivateKeyPEM returned error: %v", err)
	}
	if got.N.Cmp(key.N) != 0 {
		t.Error("parsed key modulus does not match input key")
	}
}

func TestParseRSAPrivateKeyPEM_InvalidPEM(t *testing.T) {
	_, err := ParseRSAPrivateKeyPEM([]byte("not a pem key"))
	if err == nil {
		t.Fatal("ParseRSAPrivateKeyPEM returned nil error, want invalid PEM error")
	}
	if !strings.Contains(err.Error(), "invalid PEM") {
		t.Errorf("error = %q, want invalid PEM error", err)
	}
}

func TestParseRSAPrivateKeyPEM_PKCS8NonRSA(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("GenerateKey returned error: %v", err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatalf("MarshalPKCS8PrivateKey returned error: %v", err)
	}
	keyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: der,
	})

	_, err = ParseRSAPrivateKeyPEM(keyPEM)
	if err == nil {
		t.Fatal("ParseRSAPrivateKeyPEM returned nil error, want non-RSA error")
	}
	if !strings.Contains(err.Error(), "not RSA") {
		t.Errorf("error = %q, want non-RSA error", err)
	}
}

func TestParseRSAPrivateKeyPEM_UnsupportedType(t *testing.T) {
	key := newTestRSAKey(t)
	keyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	})

	_, err := ParseRSAPrivateKeyPEM(keyPEM)
	if err == nil {
		t.Fatal("ParseRSAPrivateKeyPEM returned nil error, want unsupported type error")
	}
	if !strings.Contains(err.Error(), "unsupported private key PEM type") {
		t.Errorf("error = %q, want unsupported type error", err)
	}
}

func newTestRSAKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()

	key, err := rsa.GenerateKey(rand.Reader, 1024)
	if err != nil {
		t.Fatalf("GenerateKey returned error: %v", err)
	}
	return key
}
