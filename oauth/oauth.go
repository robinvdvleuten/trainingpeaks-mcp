// Package oauth is the OAuth 2.0 / OpenID Connect authorization server that
// guards the /sse MCP endpoint: one pre-registered public client (PKCE, no
// secret), auto-approved for the single TrainingPeaks account this server runs
// as.
package oauth

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/luikyv/go-oidc/pkg/goidc"
	"github.com/luikyv/go-oidc/pkg/provider"
	"github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/oauthex"
)

const (
	refreshTokenLifetimeSecs = 180 * 24 * 60 * 60

	authorizeEndpoint = "/authorize"
	tokenEndpoint     = "/token"
	jwksEndpoint      = "/.well-known/jwks.json"
	// metadataEndpoint serves RFC 8414 metadata, which go-oidc does not; MCP
	// clients look here before /.well-known/openid-configuration.
	metadataEndpoint = "/.well-known/oauth-authorization-server"
)

// Scopes are the scopes the client may request; offline_access yields a
// refresh token.
var Scopes = []string{"openid", "offline_access"}

// redirectURIs are the OAuth callbacks of the MCP clients allowed to connect.
var redirectURIs = []string{
	"https://chatgpt.com/connector/oauth/krtOw8i2YDmG",
	"https://claude.ai/api/mcp/auth_callback",
}

// Provider is the authorization server. It serves the OIDC endpoints and
// validates the access tokens it issued.
type Provider struct {
	oidc    *provider.Provider
	handler http.Handler
}

// NewProvider creates the authorization server for issuer, signing with
// privateKey and persisting sessions to storePath. Dynamic client registration
// is disabled: only clientID can authenticate.
func NewProvider(issuer string, privateKey *rsa.PrivateKey, clientID, storePath string) (*Provider, error) {
	if clientID == "" {
		return nil, errors.New("client ID is required")
	}
	store, err := openFileStore(storePath)
	if err != nil {
		return nil, err
	}

	jwks := func(ctx context.Context) (goidc.JSONWebKeySet, error) {
		return goidc.JSONWebKeySet{
			Keys: []goidc.JSONWebKey{{
				Key:       privateKey,
				KeyID:     "mcp-key-1",
				Algorithm: "RS256",
			}},
		}, nil
	}

	autoApprove := goidc.NewPolicy(
		"single_user_policy",
		func(r *http.Request, client *goidc.Client, as *goidc.AuthnSession) bool {
			return true
		},
		func(w http.ResponseWriter, r *http.Request, as *goidc.AuthnSession) (goidc.Status, error) {
			as.Subject = "owner"
			as.GrantScopes(as.Scopes)
			return goidc.StatusSuccess, nil
		},
	)

	var scopes []goidc.Scope
	for _, s := range Scopes {
		scopes = append(scopes, goidc.NewScope(s))
	}

	client := &goidc.Client{
		ID: clientID,
		ClientMeta: goidc.ClientMeta{
			RedirectURIs:     redirectURIs,
			GrantTypes:       []goidc.GrantType{goidc.GrantAuthorizationCode, goidc.GrantRefreshToken},
			ResponseTypes:    []goidc.ResponseType{goidc.ResponseTypeCode},
			ScopeIDs:         strings.Join(Scopes, " "),
			TokenAuthnMethod: goidc.ClientAuthnNone,
		},
	}

	p, err := provider.New(goidc.ProfileOpenID, issuer, jwks,
		provider.WithAuthorizeEndpoint(authorizeEndpoint),
		provider.WithTokenEndpoint(tokenEndpoint),
		provider.WithJWKSEndpoint(jwksEndpoint),
		provider.WithAuthorizationCodeGrant(),
		provider.WithRefreshTokenGrant(shouldIssueRefreshToken, refreshTokenLifetimeSecs),
		provider.WithPKCERequired(goidc.CodeChallengeMethodSHA256),
		provider.WithStaticClient(client),
		provider.WithPolicies(autoApprove),
		provider.WithScopes(scopes...),
		provider.WithAuthnSessionStorage(authnStore{store}),
		provider.WithGrantSessionStorage(grantStore{store}),
	)
	if err != nil {
		return nil, err
	}

	mux := http.NewServeMux()
	mux.Handle(metadataEndpoint, metadataHandler(issuer))
	mux.Handle("/", p.Handler())
	return &Provider{oidc: p, handler: mux}, nil
}

// ServeHTTP serves the OIDC endpoints and the RFC 8414 metadata.
func (p *Provider) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	p.handler.ServeHTTP(w, r)
}

// metadataHandler describes this server in RFC 8414 form, matching the
// provider configuration above.
func metadataHandler(issuer string) http.Handler {
	metadata := &oauthex.AuthServerMeta{
		Issuer:                            issuer,
		AuthorizationEndpoint:             issuer + authorizeEndpoint,
		TokenEndpoint:                     issuer + tokenEndpoint,
		JWKSURI:                           issuer + jwksEndpoint,
		ResponseTypesSupported:            []string{"code"},
		GrantTypesSupported:               []string{"authorization_code", "refresh_token"},
		TokenEndpointAuthMethodsSupported: []string{"none"},
		CodeChallengeMethodsSupported:     []string{"S256"},
		ScopesSupported:                   Scopes,
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(metadata); err != nil {
			http.Error(w, "failed to encode metadata", http.StatusInternalServerError)
		}
	})
}

func shouldIssueRefreshToken(_ context.Context, _ *goidc.Client, grantInfo goidc.GrantInfo) bool {
	return slices.Contains(strings.Fields(grantInfo.GrantedScopes), string(goidc.ScopeOfflineAccess.ID))
}

// ValidateToken validates an access token issued by this provider.
func (p *Provider) ValidateToken(ctx context.Context, token string) (*auth.TokenInfo, error) {
	info, err := p.oidc.TokenInfo(ctx, token)
	if err != nil {
		return nil, err
	}

	if !info.IsActive {
		return nil, goidc.NewError(goidc.ErrorCodeAccessDenied, "token is not active")
	}

	return &auth.TokenInfo{
		UserID:     info.Subject,
		Expiration: time.Unix(int64(info.ExpiresAtTimestamp), 0),
		Scopes:     strings.Fields(info.Scopes),
	}, nil
}
