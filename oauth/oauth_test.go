package oauth

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"github.com/luikyv/go-oidc/pkg/goidc"
)

func TestNewProvider_DiscoveryAdvertisesOfflineAccessAndRefreshToken(t *testing.T) {
	t.Parallel()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey returned error: %v", err)
	}

	provider, err := NewProvider("https://api.example.com", privateKey,
		WithStaticClient(
			"test-client",
			[]string{"https://chatgpt.com/connector_platform_oauth_redirect"},
			[]string{"openid", "offline_access"},
		),
	)
	if err != nil {
		t.Fatalf("NewProvider returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/.well-known/openid-configuration", nil)
	rec := httptest.NewRecorder()

	provider.Handler().ServeHTTP(rec, req)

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

func TestNewProvider_WithGrantSessionStore(t *testing.T) {
	t.Parallel()

	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("rsa.GenerateKey returned error: %v", err)
	}

	store, err := NewFileOAuthStore(t.TempDir() + "/oauth.json")
	if err != nil {
		t.Fatalf("NewFileOAuthStore returned error: %v", err)
	}

	provider, err := NewProvider("https://api.example.com", privateKey,
		WithStaticClient(
			"test-client",
			[]string{"https://chatgpt.com/connector_platform_oauth_redirect"},
			[]string{"openid", "offline_access"},
		),
		WithAuthnSessionStore(store.AuthnSessionStore()),
		WithGrantSessionStore(store.GrantSessionStore()),
	)
	if err != nil {
		t.Fatalf("NewProvider returned error: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/.well-known/openid-configuration", nil)
	rec := httptest.NewRecorder()

	provider.Handler().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status code = %d, want %d", rec.Code, http.StatusOK)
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
