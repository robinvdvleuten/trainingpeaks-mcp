package oauth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/modelcontextprotocol/go-sdk/auth"
)

const oidcHTTPTimeout = 10 * time.Second

// externalAsymmetricAlgs lists standard asymmetric JWS algorithms accepted
// when verifying tokens against an explicit JWKS URL without OIDC discovery.
// Symmetric (HS*) and "none" algorithms are never accepted.
var externalAsymmetricAlgs = []string{
	oidc.RS256, oidc.RS384, oidc.RS512,
	oidc.ES256, oidc.ES384, oidc.ES512,
	oidc.PS256, oidc.PS384, oidc.PS512,
	oidc.EdDSA,
}

// ExternalOption configures an ExternalVerifier.
type ExternalOption func(*ExternalVerifier)

// WithExternalHTTPClient overrides the HTTP client used for OIDC discovery and JWKS fetches.
func WithExternalHTTPClient(client *http.Client) ExternalOption {
	return func(v *ExternalVerifier) {
		if client != nil {
			v.httpClient = client
		}
	}
}

// ExternalVerifier validates Bearer JWTs issued by an external OIDC / OAuth 2.0
// identity provider (Auth0, Cloudflare Access, Okta, Keycloak, Authelia, etc.)
// using github.com/coreos/go-oidc/v3.
type ExternalVerifier struct {
	issuer     string
	jwksURL    string
	audience   string
	httpClient *http.Client
	now        func() time.Time

	mu       sync.Mutex
	verifier *oidc.IDTokenVerifier
}

// NewExternalVerifier creates a verifier for tokens issued by issuer.
// When jwksURL is empty, OIDC discovery ({issuer}/.well-known/openid-configuration)
// is performed lazily on first token verification. When audience is non-empty,
// tokens must carry it in their aud claim.
func NewExternalVerifier(issuer, jwksURL, audience string, opts ...ExternalOption) (*ExternalVerifier, error) {
	issuer = strings.TrimRight(strings.TrimSpace(issuer), "/")
	if issuer == "" {
		return nil, errors.New("external OIDC issuer is required")
	}
	v := &ExternalVerifier{
		issuer:     issuer,
		jwksURL:    strings.TrimSpace(jwksURL),
		audience:   strings.TrimSpace(audience),
		httpClient: &http.Client{Timeout: oidcHTTPTimeout},
		now:        time.Now,
	}
	for _, opt := range opts {
		opt(v)
	}
	return v, nil
}

// AuthorizationServers returns the external issuer for RFC 9728 Protected Resource Metadata.
func (v *ExternalVerifier) AuthorizationServers() []string {
	return []string{v.issuer}
}

// ValidateToken verifies a Bearer JWT using coreos/go-oidc/v3 (signature,
// JWKS rotation, algorithm binding, issuer, expiry, and optional audience).
func (v *ExternalVerifier) ValidateToken(ctx context.Context, rawToken string) (*auth.TokenInfo, error) {
	verifier, err := v.getVerifier(ctx)
	if err != nil {
		return nil, err
	}

	reqCtx := oidc.ClientContext(ctx, v.httpClient)
	tok, err := verifier.Verify(reqCtx, rawToken)
	if err != nil {
		return nil, err
	}

	var extra struct {
		Scope string   `json:"scope"`
		SCP   []string `json:"scp"`
	}
	_ = tok.Claims(&extra)
	scopes := strings.Fields(extra.Scope)
	if len(scopes) == 0 {
		scopes = extra.SCP
	}

	return &auth.TokenInfo{
		UserID:     tok.Subject,
		Expiration: tok.Expiry,
		Scopes:     scopes,
	}, nil
}

func (v *ExternalVerifier) getVerifier(ctx context.Context) (*oidc.IDTokenVerifier, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.verifier != nil {
		return v.verifier, nil
	}

	cfg := &oidc.Config{
		ClientID:          v.audience,
		SkipClientIDCheck: v.audience == "",
		Now:               v.now,
	}

	// Long-lived context for RemoteKeySet's background JWKS cache refreshes.
	keySetCtx := oidc.ClientContext(context.Background(), v.httpClient)

	if v.jwksURL != "" {
		cfg.SupportedSigningAlgs = externalAsymmetricAlgs
		keySet := oidc.NewRemoteKeySet(keySetCtx, v.jwksURL)
		v.verifier = oidc.NewVerifier(v.issuer, keySet, cfg)
		return v.verifier, nil
	}

	discoverCtx := oidc.ClientContext(ctx, v.httpClient)
	provider, err := oidc.NewProvider(discoverCtx, v.issuer)
	if err != nil {
		return nil, fmt.Errorf("discover OIDC provider %s: %w", v.issuer, err)
	}
	v.verifier = provider.Verifier(cfg)
	return v.verifier, nil
}
