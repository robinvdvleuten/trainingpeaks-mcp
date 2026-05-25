// Package oauth provides OAuth 2.0 / OpenID Connect server functionality.
package oauth

import (
	"context"
	"crypto/rsa"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/luikyv/go-oidc/pkg/goidc"
	"github.com/luikyv/go-oidc/pkg/provider"
)

const refreshTokenLifetimeSecs = 30 * 24 * 60 * 60

// Provider wraps luikyv/go-oidc provider with token validation support.
type Provider struct {
	*provider.Provider
}

// TokenInfo contains validated token information.
type TokenInfo struct {
	Subject    string
	Expiration time.Time
	Scopes     string
}

// config holds provider configuration.
type config struct {
	clientID          string
	redirectURIs      []string
	scopes            []string
	authnSessionStore goidc.AuthnSessionManager
	grantSessionStore goidc.GrantSessionManager
}

// Option configures the Provider.
type Option func(*config)

// WithStaticClient configures a pre-registered OAuth client.
// The client uses PKCE (no secret required) and is limited to the specified redirect URIs and scopes.
func WithStaticClient(clientID string, redirectURIs []string, scopes []string) Option {
	return func(c *config) {
		c.clientID = clientID
		c.redirectURIs = redirectURIs
		c.scopes = scopes
	}
}

// WithGrantSessionStore configures persistent storage for issued OAuth grant sessions.
func WithGrantSessionStore(store goidc.GrantSessionManager) Option {
	return func(c *config) {
		c.grantSessionStore = store
	}
}

// WithAuthnSessionStore configures persistent storage for OAuth authorization sessions.
func WithAuthnSessionStore(store goidc.AuthnSessionManager) Option {
	return func(c *config) {
		c.authnSessionStore = store
	}
}

// NewProvider creates an OIDC provider with a pre-registered static client.
// DCR is DISABLED - only the pre-registered client can authenticate.
// PKCE provides security - no client secret needed.
func NewProvider(issuer string, privateKey *rsa.PrivateKey, opts ...Option) (*Provider, error) {
	cfg := &config{}
	for _, opt := range opts {
		opt(cfg)
	}

	if cfg.clientID == "" {
		return nil, errors.New("client ID is required: use WithStaticClient option")
	}
	if len(cfg.redirectURIs) == 0 {
		return nil, errors.New("redirect URIs are required: use WithStaticClient option")
	}
	if len(cfg.scopes) == 0 {
		return nil, errors.New("scopes are required: use WithStaticClient option")
	}

	// JWK for signing tokens
	jwkFunc := func(ctx context.Context) (goidc.JSONWebKeySet, error) {
		return goidc.JSONWebKeySet{
			Keys: []goidc.JSONWebKey{{
				Key:       privateKey,
				KeyID:     "mcp-key-1",
				Algorithm: "RS256",
			}},
		}, nil
	}

	// Single-user auto-approve policy
	policy := goidc.NewPolicy(
		"single_user_policy",
		// Setup: always use this policy
		func(r *http.Request, client *goidc.Client, as *goidc.AuthnSession) bool {
			return true
		},
		// Authenticate: auto-approve for single-user mode
		func(w http.ResponseWriter, r *http.Request, as *goidc.AuthnSession) (goidc.Status, error) {
			as.Subject = "owner" // Single user
			as.GrantScopes(as.Scopes)
			return goidc.StatusSuccess, nil
		},
	)

	// Convert scopes to space-separated string for client
	scopeIDs := strings.Join(cfg.scopes, " ")

	// Convert scopes to goidc.Scope for provider
	var providerScopes []goidc.Scope
	for _, s := range cfg.scopes {
		providerScopes = append(providerScopes, goidc.NewScope(s))
	}

	// Pre-registered client (PKCE-only, no secret)
	staticClient := &goidc.Client{
		ID: cfg.clientID,
		ClientMeta: goidc.ClientMeta{
			RedirectURIs:     cfg.redirectURIs,
			GrantTypes:       []goidc.GrantType{goidc.GrantAuthorizationCode, goidc.GrantRefreshToken},
			ResponseTypes:    []goidc.ResponseType{goidc.ResponseTypeCode},
			ScopeIDs:         scopeIDs,
			TokenAuthnMethod: goidc.ClientAuthnNone, // PKCE-only public client
		},
	}

	providerOpts := []provider.Option{
		provider.WithAuthorizationCodeGrant(),
		provider.WithRefreshTokenGrant(shouldIssueRefreshToken, refreshTokenLifetimeSecs),
		provider.WithPKCERequired(goidc.CodeChallengeMethodSHA256),
		provider.WithStaticClient(staticClient),
		provider.WithPolicies(policy),
		provider.WithScopes(providerScopes...),
	}
	if cfg.grantSessionStore != nil {
		providerOpts = append(providerOpts, provider.WithGrantSessionStorage(cfg.grantSessionStore))
	}
	if cfg.authnSessionStore != nil {
		providerOpts = append(providerOpts, provider.WithAuthnSessionStorage(cfg.authnSessionStore))
	}

	p, err := provider.New(
		goidc.ProfileOpenID,
		issuer,
		jwkFunc,
		providerOpts...,
	)
	if err != nil {
		return nil, err
	}

	return &Provider{Provider: p}, nil
}

func shouldIssueRefreshToken(_ context.Context, _ *goidc.Client, grantInfo goidc.GrantInfo) bool {
	return slices.Contains(strings.Fields(grantInfo.GrantedScopes), string(goidc.ScopeOfflineAccess.ID))
}

// ValidateToken validates an access token and returns token info.
// This implements the server.TokenValidator interface.
func (p *Provider) ValidateToken(ctx context.Context, token string) (*TokenInfo, error) {
	info, err := p.TokenInfo(ctx, token)
	if err != nil {
		return nil, err
	}

	if !info.IsActive {
		return nil, goidc.NewError(goidc.ErrorCodeAccessDenied, "token is not active")
	}

	return &TokenInfo{
		Subject:    info.Subject,
		Expiration: time.Unix(int64(info.ExpiresAtTimestamp), 0),
		Scopes:     info.Scopes,
	}, nil
}
