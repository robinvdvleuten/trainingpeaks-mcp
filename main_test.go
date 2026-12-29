package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robinvdvleuten/trainingpeaks-mcp/session"
	"golang.org/x/oauth2"
)

func generateTestRSAPEM(t *testing.T) string {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	return string(pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(key),
	}))
}

func resetHTTPCLI(t *testing.T) {
	t.Helper()
	orig := cli.HTTP
	t.Cleanup(func() { cli.HTTP = orig })
	cli.HTTP = struct {
		Host   string `default:"localhost" env:"HOST" help:"Host to bind the server to." short:"H"`
		Port   int    `default:"8080" env:"PORT" help:"Port to bind the server to." short:"p"`
		AppURL string `env:"APP_URL" help:"Public URL of the server (for OAuth metadata). Defaults to http://HOST:PORT" short:"a"`

		OAuthFile         string   `name:"oauth-file" default:".oauth.json" env:"OAUTH_FILE" help:"Path to the OAuth refresh-grant cache file."`
		OAuthClientID     string   `name:"oauth-client-id" env:"OAUTH_CLIENT_ID" help:"Pre-registered OAuth client ID for built-in OAuth."`
		OAuthPrivateKey   string   `name:"oauth-private-key" env:"OAUTH_PRIVATE_KEY" help:"PEM-encoded RSA private key for built-in OAuth JWT signing."`
		OAuthPassword     string   `name:"oauth-password" env:"OAUTH_PASSWORD" help:"Dedicated approval password for the /authorize consent page."`
		OAuthRedirectURIs []string `name:"oauth-redirect-uri" default:"https://claude.ai/api/mcp/auth_callback" env:"OAUTH_REDIRECT_URIS" help:"Allowed OAuth callback URLs (comma-separated)."`

		OIDCIssuer   string `name:"oidc-issuer" env:"OIDC_ISSUER" help:"External OIDC issuer URL. When set, delegates auth to this IdP instead of running the built-in OAuth server."`
		OIDCJWKSURL  string `name:"oidc-jwks-url" env:"OIDC_JWKS_URL" help:"Explicit JWKS URL for the external IdP (auto-discovered from issuer when omitted)."`
		OIDCAudience string `name:"oidc-audience" env:"OIDC_AUDIENCE" help:"Expected JWT audience (aud) when using an external OIDC provider."`
	}{}
}

func TestBuildHTTPAuth_ExternalOIDC(t *testing.T) {
	resetHTTPCLI(t)
	cli.HTTP.OIDCIssuer = "https://idp.example.com"
	cli.HTTP.OIDCAudience = "https://mcp.example.com/mcp"

	v, mode, err := buildHTTPAuth("https://mcp.example.com")
	if err != nil {
		t.Fatalf("buildHTTPAuth: %v", err)
	}
	if mode != "external-oidc" {
		t.Fatalf("mode = %q, want external-oidc", mode)
	}
	if got := v.AuthorizationServers(); len(got) != 1 || got[0] != "https://idp.example.com" {
		t.Fatalf("AuthorizationServers = %v, want [https://idp.example.com]", got)
	}
}

func TestBuildHTTPAuth_BuiltInOAuthValidationAndSuccess(t *testing.T) {
	resetHTTPCLI(t)
	keyPEM := generateTestRSAPEM(t)

	if _, _, err := buildHTTPAuth("https://mcp.example.com"); err == nil || !strings.Contains(err.Error(), "OAUTH_CLIENT_ID") {
		t.Fatalf("expected missing client ID error, got %v", err)
	}

	cli.HTTP.OAuthClientID = "client-1"
	if _, _, err := buildHTTPAuth("https://mcp.example.com"); err == nil || !strings.Contains(err.Error(), "OAUTH_PRIVATE_KEY") {
		t.Fatalf("expected missing private key error, got %v", err)
	}

	cli.HTTP.OAuthPrivateKey = keyPEM
	if _, _, err := buildHTTPAuth("https://mcp.example.com"); err == nil || !strings.Contains(err.Error(), "OAUTH_PASSWORD") {
		t.Fatalf("expected missing password error, got %v", err)
	}

	cli.HTTP.OAuthPassword = "strong-approval-password"
	cli.HTTP.OAuthRedirectURIs = []string{"https://claude.ai/api/mcp/auth_callback"}
	cli.HTTP.OAuthFile = filepath.Join(t.TempDir(), "oauth.json")

	v, mode, err := buildHTTPAuth("https://mcp.example.com")
	if err != nil {
		t.Fatalf("buildHTTPAuth valid built-in OAuth: %v", err)
	}
	if mode != "builtin-oauth" {
		t.Fatalf("mode = %q, want builtin-oauth", mode)
	}
	if got := v.AuthorizationServers(); len(got) != 1 || got[0] != "https://mcp.example.com" {
		t.Fatalf("AuthorizationServers = %v, want [https://mcp.example.com]", got)
	}
}

type errTokenSource struct {
	err   error
	calls int
}

func (e *errTokenSource) Token() (*oauth2.Token, error) {
	e.calls++
	return nil, e.err
}

func TestWarmup_StopsImmediatelyOnAuthErrors(t *testing.T) {
	t.Parallel()
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	for _, sentinel := range []error{session.ErrNotAuthenticated, session.ErrSessionExpired} {
		ts := &errTokenSource{err: sentinel}
		warmup(ts, logger)
		if ts.calls != 1 {
			t.Errorf("warmup(%v) called Token() %d times, want 1", sentinel, ts.calls)
		}
	}
}
