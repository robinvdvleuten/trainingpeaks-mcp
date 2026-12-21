package oauth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/luikyv/go-oidc/pkg/goidc"
)

func TestNewProvider_DiscoveryAdvertisesOfflineAccessAndRefreshToken(t *testing.T) {
	t.Parallel()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey returned error: %v", err)
	}

	provider, err := NewProvider("https://api.example.com", privateKey, "test-client", []string{"https://client.example.com/callback"}, "owner-secret", t.TempDir()+"/oauth.json")
	if err != nil {
		t.Fatalf("NewProvider returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/.well-known/openid-configuration", nil)
	rec := httptest.NewRecorder()

	provider.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", rec.Code, http.StatusOK)
	}

	var metadata struct {
		GrantTypesSupported []string `json:"grant_types_supported"`
		ScopesSupported     []string `json:"scopes_supported"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&metadata); err != nil {
		t.Fatalf("failed to decode discovery metadata: %v", err)
	}

	if !slices.Contains(metadata.GrantTypesSupported, string(goidc.GrantRefreshToken)) {
		t.Errorf("grant_types_supported = %v, want to contain %q", metadata.GrantTypesSupported, goidc.GrantRefreshToken)
	}
	if !slices.Contains(metadata.ScopesSupported, goidc.ScopeOfflineAccess.ID) {
		t.Errorf("scopes_supported = %v, want to contain %q", metadata.ScopesSupported, goidc.ScopeOfflineAccess.ID)
	}
}

func TestShouldIssueRefreshToken(t *testing.T) {
	t.Parallel()

	client := &goidc.Client{
		ClientMeta: goidc.ClientMeta{
			GrantTypes: []goidc.GrantType{goidc.GrantAuthorizationCode, goidc.GrantRefreshToken},
		},
	}

	if !shouldIssueRefreshToken(t.Context(), client, goidc.GrantInfo{
		GrantType:     goidc.GrantAuthorizationCode,
		GrantedScopes: "openid offline_access",
	}) {
		t.Fatal("shouldIssueRefreshToken returned false for offline_access")
	}

	if shouldIssueRefreshToken(t.Context(), client, goidc.GrantInfo{
		GrantType:     goidc.GrantAuthorizationCode,
		GrantedScopes: "openid",
	}) {
		t.Fatal("shouldIssueRefreshToken returned true without offline_access")
	}
}

// The RFC 8414 document is hand-written, so it must agree with what the
// provider actually serves and advertises in its OIDC discovery document.
func TestProvider_AuthorizationServerMetadataMatchesProvider(t *testing.T) {
	t.Parallel()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey returned error: %v", err)
	}
	issuer := "https://api.example.com"
	provider, err := NewProvider(issuer, privateKey, "test-client", []string{"https://client.example.com/callback"}, "owner-secret", t.TempDir()+"/oauth.json")
	if err != nil {
		t.Fatalf("NewProvider returned error: %v", err)
	}

	get := func(path string, v any) {
		t.Helper()
		rec := httptest.NewRecorder()
		provider.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200", path, rec.Code)
		}
		if v != nil {
			if err := json.NewDecoder(rec.Body).Decode(v); err != nil {
				t.Fatalf("GET %s: decode: %v", path, err)
			}
		}
	}

	var meta, discovery struct {
		AuthorizationEndpoint string   `json:"authorization_endpoint"`
		TokenEndpoint         string   `json:"token_endpoint"`
		JWKSURI               string   `json:"jwks_uri"`
		ScopesSupported       []string `json:"scopes_supported"`
	}
	get("/.well-known/oauth-authorization-server", &meta)
	get("/.well-known/openid-configuration", &discovery)

	if meta.AuthorizationEndpoint != discovery.AuthorizationEndpoint ||
		meta.TokenEndpoint != discovery.TokenEndpoint ||
		meta.JWKSURI != discovery.JWKSURI {
		t.Errorf("RFC 8414 metadata %+v disagrees with OIDC discovery %+v", meta, discovery)
	}
	if !slices.Contains(meta.ScopesSupported, "offline_access") {
		t.Errorf("scopes_supported = %v, want offline_access", meta.ScopesSupported)
	}
	get(strings.TrimPrefix(meta.JWKSURI, issuer), nil)
}
