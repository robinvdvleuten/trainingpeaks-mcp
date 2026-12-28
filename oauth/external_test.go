package oauth

import (
	"context"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-jose/go-jose/v4"
	"github.com/go-jose/go-jose/v4/jwt"
)

func signWithJOSE(t *testing.T, alg jose.SignatureAlgorithm, key any, kid string, claims any) string {
	t.Helper()
	signer, err := jose.NewSigner(
		jose.SigningKey{Algorithm: alg, Key: key},
		(&jose.SignerOptions{}).WithType("JWT").WithHeader(jose.HeaderKey("kid"), kid),
	)
	if err != nil {
		t.Fatalf("jose.NewSigner(%s): %v", alg, err)
	}
	tok, err := jwt.Signed(signer).Claims(claims).Serialize()
	if err != nil {
		t.Fatalf("jwt.Signed: %v", err)
	}
	return tok
}

func TestExternalVerifier_DiscoveryMultiAlgAndRotation(t *testing.T) {
	t.Parallel()

	rsaKey1 := testRSAKey(t)
	rsaKey2 := testRSAKey(t)
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate EC key: %v", err)
	}
	edPub, edPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("generate Ed25519 key: %v", err)
	}

	var rotated atomic.Bool
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer":                                srv.URL,
				"jwks_uri":                              srv.URL + "/keys",
				"authorization_endpoint":                srv.URL + "/authorize",
				"token_endpoint":                        srv.URL + "/token",
				"id_token_signing_alg_values_supported": []string{"RS256", "ES256", "EdDSA"},
			})
		case "/keys":
			jwks := jose.JSONWebKeySet{
				Keys: []jose.JSONWebKey{
					{Key: &rsaKey1.PublicKey, KeyID: "rsa-1", Algorithm: string(jose.RS256), Use: "sig"},
					{Key: &ecKey.PublicKey, KeyID: "ec-1", Algorithm: string(jose.ES256), Use: "sig"},
					{Key: edPub, KeyID: "ed-1", Algorithm: string(jose.EdDSA), Use: "sig"},
				},
			}
			if rotated.Load() {
				jwks.Keys = append(jwks.Keys, jose.JSONWebKey{
					Key: &rsaKey2.PublicKey, KeyID: "rsa-2", Algorithm: string(jose.RS256), Use: "sig",
				})
			}
			_ = json.NewEncoder(w).Encode(jwks)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	now := time.Now()
	aud := "https://mcp.example.com/mcp"
	verifier, err := NewExternalVerifier(srv.URL, "", aud)
	if err != nil {
		t.Fatalf("NewExternalVerifier: %v", err)
	}
	verifier.now = func() time.Time { return now }

	// 1. Valid RS256 token passes via OIDC discovery.
	rsaTok := signWithJOSE(t, jose.RS256, rsaKey1, "rsa-1", map[string]any{
		"iss":   srv.URL,
		"sub":   "user-123",
		"aud":   aud,
		"exp":   now.Add(time.Hour).Unix(),
		"scope": "openid profile",
	})
	info, err := verifier.ValidateToken(context.Background(), rsaTok)
	if err != nil {
		t.Fatalf("ValidateToken RS256: %v", err)
	}
	if info.UserID != "user-123" || len(info.Scopes) != 2 {
		t.Fatalf("unexpected TokenInfo: %+v", info)
	}

	// 2. Valid ES256 token passes.
	ecTok := signWithJOSE(t, jose.ES256, ecKey, "ec-1", map[string]any{
		"iss": srv.URL,
		"sub": "ec-user",
		"aud": []string{"other", aud},
		"exp": now.Add(time.Hour).Unix(),
	})
	info, err = verifier.ValidateToken(context.Background(), ecTok)
	if err != nil || info.UserID != "ec-user" {
		t.Fatalf("ValidateToken ES256: info=%+v err=%v", info, err)
	}

	// 3. Valid EdDSA (Ed25519) token passes — something hand-rolled RSA/EC missed!
	edTok := signWithJOSE(t, jose.EdDSA, edPriv, "ed-1", map[string]any{
		"iss": srv.URL,
		"sub": "ed-user",
		"aud": aud,
		"exp": now.Add(time.Hour).Unix(),
	})
	info, err = verifier.ValidateToken(context.Background(), edTok)
	if err != nil || info.UserID != "ed-user" {
		t.Fatalf("ValidateToken EdDSA: info=%+v err=%v", info, err)
	}

	// 4. Wrong audience is rejected.
	wrongAud := signWithJOSE(t, jose.RS256, rsaKey1, "rsa-1", map[string]any{
		"iss": srv.URL,
		"sub": "user-123",
		"aud": "https://wrong.example.com",
		"exp": now.Add(time.Hour).Unix(),
	})
	if _, err := verifier.ValidateToken(context.Background(), wrongAud); err == nil {
		t.Fatal("expected wrong audience to fail")
	}

	// 5. Key rotation: unknown kid triggers automatic JWKS refresh via coreos/go-oidc.
	rotated.Store(true)
	rotatedTok := signWithJOSE(t, jose.RS256, rsaKey2, "rsa-2", map[string]any{
		"iss": srv.URL,
		"sub": "rotated-user",
		"aud": aud,
		"exp": now.Add(time.Hour).Unix(),
	})
	info, err = verifier.ValidateToken(context.Background(), rotatedTok)
	if err != nil || info.UserID != "rotated-user" {
		t.Fatalf("ValidateToken after rotation: info=%+v err=%v", info, err)
	}
}

func TestExternalVerifier_ExplicitJWKSURL(t *testing.T) {
	t.Parallel()

	rsaKey := testRSAKey(t)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(jose.JSONWebKeySet{
			Keys: []jose.JSONWebKey{{Key: &rsaKey.PublicKey, KeyID: "k1", Algorithm: string(jose.RS256), Use: "sig"}},
		})
	}))
	defer srv.Close()

	verifier, err := NewExternalVerifier("https://custom-idp.example", srv.URL, "")
	if err != nil {
		t.Fatalf("NewExternalVerifier: %v", err)
	}

	tok := signWithJOSE(t, jose.RS256, rsaKey, "k1", map[string]any{
		"iss": "https://custom-idp.example",
		"sub": "explicit-user",
		"exp": time.Now().Add(time.Hour).Unix(),
	})
	info, err := verifier.ValidateToken(context.Background(), tok)
	if err != nil || info.UserID != "explicit-user" {
		t.Fatalf("ValidateToken explicit JWKS: info=%+v err=%v", info, err)
	}
}
